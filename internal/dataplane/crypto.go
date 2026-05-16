package dataplane

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

const (
	frameTypeData byte = 0x01
	headerSize         = 11
	tagSize            = 16
	maxPayload         = 65535
)

type CipherState struct {
	aead cipher.AEAD
}

func NewCipherState(psk []byte) (*CipherState, error) {
	if len(psk) != 32 {
		return nil, errors.New("psk must be 32 bytes")
	}
	h := sha256.Sum256(psk)
	block, err := aes.NewCipher(h[:])
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &CipherState{aead: a}, nil
}

func (c *CipherState) Seal(counter uint64, payload []byte) ([]byte, error) {
	if len(payload) > maxPayload {
		return nil, errors.New("payload too large")
	}
	out := make([]byte, headerSize, headerSize+len(payload)+tagSize)
	out[0] = frameTypeData
	binary.BigEndian.PutUint64(out[1:9], counter)
	binary.BigEndian.PutUint16(out[9:11], uint16(len(payload)+tagSize))
	nonce := nonceFromCounter(counter)
	ciphertext := c.aead.Seal(nil, nonce, payload, out[:9])
	out = append(out, ciphertext...)
	return out, nil
}

func (c *CipherState) Open(frame []byte) (uint64, []byte, error) {
	if len(frame) < headerSize+tagSize {
		return 0, nil, errors.New("frame too short")
	}
	if frame[0] != frameTypeData {
		return 0, nil, errors.New("unsupported frame type")
	}
	counter := binary.BigEndian.Uint64(frame[1:9])
	encLen := int(binary.BigEndian.Uint16(frame[9:11]))
	if encLen < tagSize || encLen > maxPayload+tagSize {
		return 0, nil, errors.New("invalid encrypted payload length")
	}
	if len(frame) != headerSize+encLen {
		return 0, nil, errors.New("frame length mismatch")
	}
	nonce := nonceFromCounter(counter)
	plain, err := c.aead.Open(nil, nonce, frame[headerSize:], frame[:9])
	if err != nil {
		return 0, nil, err
	}
	return counter, plain, nil
}

func nonceFromCounter(counter uint64) []byte {
	nonce := make([]byte, 12)
	binary.BigEndian.PutUint64(nonce[4:], counter)
	return nonce
}
