package dataplane

import "testing"

func TestSealOpen(t *testing.T) {
	psk := make([]byte, 32)
	for i := range psk {
		psk[i] = byte(i)
	}
	c, err := NewCipherState(psk)
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	plain := []byte{1, 2, 3, 4, 5}
	frame, err := c.Seal(42, plain)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	counter, got, err := c.Open(frame)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if counter != 42 {
		t.Fatalf("counter mismatch: got %d", counter)
	}
	if string(got) != string(plain) {
		t.Fatalf("payload mismatch")
	}
}
