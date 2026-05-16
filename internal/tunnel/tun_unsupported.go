//go:build !linux

package tunnel

import (
	"fmt"
	"runtime"
)

type Device struct{}

func Open(name string, _ int) (*Device, error) {
	return nil, fmt.Errorf("TUN backend currently supports linux only (current GOOS=%s, device=%s). Run myvpn-server on Linux with /dev/net/tun, or add platform-specific TUN support", runtime.GOOS, name)
}

func (d *Device) Name() string                { return "" }
func (d *Device) Read(_ []byte) (int, error)  { return 0, fmt.Errorf("unsupported") }
func (d *Device) Write(_ []byte) (int, error) { return 0, fmt.Errorf("unsupported") }
func (d *Device) Close() error                { return nil }
