package tunnel

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"

	"myvpn/internal/config"
	"myvpn/internal/dataplane"
	"myvpn/internal/protocol"
)

type Client struct {
	cfg       config.Config
	cipher    *dataplane.CipherState
	psk       []byte
	tun       *Device
	writeLock sync.Mutex
}

func NewClient(cfg config.Config) (*Client, error) {
	psk, err := hex.DecodeString(cfg.Security.PSKHex)
	if err != nil {
		return nil, err
	}
	cipherState, err := dataplane.NewCipherState(psk)
	if err != nil {
		return nil, err
	}
	tunDev, err := Open(cfg.Tunnel.DeviceName, cfg.Tunnel.MTU)
	if err != nil {
		return nil, err
	}
	return &Client{cfg: cfg, cipher: cipherState, psk: psk, tun: tunDev}, nil
}

func (c *Client) Close() error {
	if c.tun != nil {
		return c.tun.Close()
	}
	return nil
}

func (c *Client) Run(ctx context.Context) error {
	conn, err := net.Dial("tcp", c.cfg.Client.ServerAddress)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := c.authenticate(conn); err != nil {
		return err
	}

	var txCounter uint64
	replay := dataplane.NewReplayWindow(4096)
	errCh := make(chan error, 2)

	go c.streamToTun(ctx, conn, replay, errCh)
	go c.tunToStream(ctx, conn, &txCounter, errCh)

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
}

func (c *Client) authenticate(conn net.Conn) error {
	hello := make([]byte, 0, len(protocol.HandshakeMagic)+len(c.psk))
	hello = append(hello, []byte(protocol.HandshakeMagic)...)
	hello = append(hello, c.psk...)
	_, err := conn.Write(hello)
	return err
}

func (c *Client) streamToTun(ctx context.Context, conn net.Conn, replay *dataplane.ReplayWindow, errCh chan<- error) {
	for {
		select {
		case <-ctx.Done():
			errCh <- nil
			return
		default:
		}
		frame, err := dataplane.ReadFrame(conn)
		if err != nil {
			errCh <- err
			return
		}
		counter, packet, err := c.cipher.Open(frame)
		if err != nil {
			errCh <- err
			return
		}
		if !replay.Accept(counter) {
			errCh <- errors.New("replay window reject")
			return
		}
		if _, err := c.tun.Write(packet); err != nil {
			errCh <- err
			return
		}
	}
}

func (c *Client) tunToStream(ctx context.Context, conn net.Conn, txCounter *uint64, errCh chan<- error) {
	buf := make([]byte, c.cfg.Tunnel.MTU+256)
	for {
		select {
		case <-ctx.Done():
			errCh <- nil
			return
		default:
		}
		n, err := c.tun.Read(buf)
		if err != nil {
			errCh <- err
			return
		}
		counter := atomic.AddUint64(txCounter, 1)
		frame, err := c.cipher.Seal(counter, buf[:n])
		if err != nil {
			errCh <- err
			return
		}
		c.writeLock.Lock()
		err = dataplane.WriteFrame(conn, frame)
		c.writeLock.Unlock()
		if err != nil {
			errCh <- err
			return
		}
	}
}

func ConstantTimeEqual(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}
