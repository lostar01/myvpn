package proxy

import (
	"fmt"
	"net"
)

type TrustedNetworks struct {
	nets []*net.IPNet
}

func NewTrustedNetworks(cidrs []string) (TrustedNetworks, error) {
	n := TrustedNetworks{nets: make([]*net.IPNet, 0, len(cidrs))}
	for _, c := range cidrs {
		_, ipnet, err := net.ParseCIDR(c)
		if err != nil {
			return TrustedNetworks{}, fmt.Errorf("parse cidr %q: %w", c, err)
		}
		n.nets = append(n.nets, ipnet)
	}
	return n, nil
}

func (t TrustedNetworks) Contains(ip net.IP) bool {
	for _, n := range t.nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
