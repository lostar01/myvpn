//go:build linux

package tunnel

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	ifnamsiz  = 16
	iFF_TUN   = 0x0001
	iFF_NO_PI = 0x1000
	tunSetIFF = 0x400454ca
)

type Device struct {
	file *os.File
	name string
}

type ifreq struct {
	Name  [ifnamsiz]byte
	Flags uint16
	_     [24 - ifnamsiz - 2]byte
}

func Open(name string, _ int) (*Device, error) {
	f, err := os.OpenFile("/dev/net/tun", os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open /dev/net/tun: %w", err)
	}

	var req ifreq
	copy(req.Name[:], name)
	req.Flags = iFF_TUN | iFF_NO_PI

	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(tunSetIFF), uintptr(unsafe.Pointer(&req)))
	if errno != 0 {
		_ = f.Close()
		return nil, fmt.Errorf("ioctl TUNSETIFF: %v", errno)
	}

	actualName := cString(req.Name[:])
	return &Device{file: f, name: actualName}, nil
}

func (d *Device) Name() string { return d.name }

func (d *Device) Read(p []byte) (int, error)  { return d.file.Read(p) }
func (d *Device) Write(p []byte) (int, error) { return d.file.Write(p) }
func (d *Device) Close() error                { return d.file.Close() }

func cString(b []byte) string {
	i := 0
	for ; i < len(b); i++ {
		if b[i] == 0 {
			break
		}
	}
	return string(b[:i])
}
