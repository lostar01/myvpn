package proxy

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"

	"myvpn/internal/config"
	"myvpn/internal/dataplane"
	"myvpn/internal/session"
	"myvpn/internal/tunnel"
)

type Ingress struct {
	cfg       config.Config
	trusted   TrustedNetworks
	store     *session.Store
	cipher    *dataplane.CipherState
	psk       []byte
	tun       *tunnel.Device
	writeLock sync.Mutex
}

func NewIngress(cfg config.Config, trusted TrustedNetworks, store *session.Store) (*Ingress, error) {
	psk, err := hex.DecodeString(cfg.Security.PSKHex)
	if err != nil {
		return nil, err
	}
	cipherState, err := dataplane.NewCipherState(psk)
	if err != nil {
		return nil, err
	}
	tunDev, err := tunnel.Open(cfg.Tunnel.DeviceName, cfg.Tunnel.MTU)
	if err != nil {
		return nil, err
	}

	return &Ingress{
		cfg:     cfg,
		trusted: trusted,
		store:   store,
		cipher:  cipherState,
		psk:     psk,
		tun:     tunDev,
	}, nil
}

func (i *Ingress) Close() error {
	if i.tun != nil {
		return i.tun.Close()
	}
	return nil
}

func (i *Ingress) Serve(ctx context.Context, ln net.Listener) error {
	defer ln.Close()
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	var wg sync.WaitGroup
	defer wg.Wait()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return nil
			}
			log.Printf("accept error: %v", err)
			continue
		}

		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			i.handleConn(ctx, c)
		}(conn)
	}
}

func (i *Ingress) handleConn(ctx context.Context, conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		log.Printf("invalid remote address: %s", remoteAddr)
		return
	}
	ip := net.ParseIP(host)
	if ip == nil || !i.trusted.Contains(ip) {
		log.Printf("rejected untrusted proxy source: %s", remoteAddr)
		return
	}

	if !i.authenticate(conn) {
		log.Printf("authentication failed: %s", remoteAddr)
		return
	}

	sessionID := randomID()
	i.store.Upsert(sessionID, remoteAddr, 0, 0)
	defer i.store.Delete(sessionID)

	var txCounter uint64
	replay := dataplane.NewReplayWindow(4096)

	errCh := make(chan error, 2)
	go i.streamToTun(ctx, conn, sessionID, remoteAddr, replay, errCh)
	go i.tunToStream(ctx, conn, sessionID, remoteAddr, &txCounter, errCh)

	select {
	case <-ctx.Done():
	case <-errCh:
	}
}

func (i *Ingress) authenticate(conn net.Conn) bool {
	buf := make([]byte, len(HandshakeMagic)+32)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return false
	}
	if subtle.ConstantTimeCompare(buf[:len(HandshakeMagic)], []byte(HandshakeMagic)) != 1 {
		return false
	}
	return subtle.ConstantTimeCompare(buf[len(HandshakeMagic):], i.psk) == 1
}

func (i *Ingress) streamToTun(ctx context.Context, conn net.Conn, sessionID, remote string, replay *dataplane.ReplayWindow, errCh chan<- error) {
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
		counter, packet, err := i.cipher.Open(frame)
		if err != nil {
			errCh <- err
			return
		}
		if !replay.Accept(counter) {
			errCh <- errors.New("replay window reject")
			return
		}
		n, err := i.tun.Write(packet)
		if err != nil {
			errCh <- err
			return
		}
		i.store.Upsert(sessionID, remote, uint64(len(frame)), uint64(n))
	}
}

func (i *Ingress) tunToStream(ctx context.Context, conn net.Conn, sessionID, remote string, txCounter *uint64, errCh chan<- error) {
	buf := make([]byte, i.cfg.Tunnel.MTU+256)
	for {
		select {
		case <-ctx.Done():
			errCh <- nil
			return
		default:
		}

		n, err := i.tun.Read(buf)
		if err != nil {
			errCh <- err
			return
		}
		counter := atomic.AddUint64(txCounter, 1)
		frame, err := i.cipher.Seal(counter, buf[:n])
		if err != nil {
			errCh <- err
			return
		}

		i.writeLock.Lock()
		err = dataplane.WriteFrame(conn, frame)
		i.writeLock.Unlock()
		if err != nil {
			errCh <- err
			return
		}
		i.store.Upsert(sessionID, remote, uint64(n), uint64(len(frame)))
	}
}
