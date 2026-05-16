package proxy

import (
	"net"
	"testing"
)

func TestTrustedNetworksContains(t *testing.T) {
	tn, err := NewTrustedNetworks([]string{"127.0.0.1/32", "10.0.0.0/8"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !tn.Contains(net.ParseIP("127.0.0.1")) {
		t.Fatal("expected localhost to be trusted")
	}
	if !tn.Contains(net.ParseIP("10.2.3.4")) {
		t.Fatal("expected private address to be trusted")
	}
	if tn.Contains(net.ParseIP("192.168.1.2")) {
		t.Fatal("expected address to be untrusted")
	}
}
