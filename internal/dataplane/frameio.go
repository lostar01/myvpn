package dataplane

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	maxFrameSize = headerSize + maxPayload + tagSize
)

func ReadFrame(r io.Reader) ([]byte, error) {
	hdr := make([]byte, headerSize)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	encLen := int(binary.BigEndian.Uint16(hdr[9:11]))
	if encLen < tagSize || encLen > maxPayload+tagSize {
		return nil, errors.New("invalid encrypted payload length")
	}
	frame := make([]byte, headerSize+encLen)
	copy(frame, hdr)
	if _, err := io.ReadFull(r, frame[headerSize:]); err != nil {
		return nil, err
	}
	return frame, nil
}

func WriteFrame(w io.Writer, frame []byte) error {
	if len(frame) < headerSize+tagSize || len(frame) > maxFrameSize {
		return errors.New("invalid frame size")
	}
	_, err := w.Write(frame)
	return err
}
