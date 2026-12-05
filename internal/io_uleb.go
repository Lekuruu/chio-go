package internal

import (
	"errors"
	"io"
)

func readUleb128(r io.Reader) (uint64, error) {
	var result uint64
	var b [1]byte

	// we can't read more than 10 bytes
	// it would otherwise overflow uint64

	for i := range 10 {
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, err
		}

		if i == 9 {
			if b[0] > 1 {
				return 0, errors.New("uleb128 value overflows uint64")
			}
			return result | uint64(b[0])<<63, nil
		}

		result |= uint64(b[0]&0x7f) << (7 * i)
		if b[0]&0x80 == 0 {
			return result, nil
		}
	}

	return 0, errors.New("uleb128 value overflows uint64")
}

func writeUleb128(w io.Writer, v uint64) error {
	var buf [10]byte
	i := 0
	for {
		b := byte(v & 0x7f)
		v >>= 7
		if v != 0 {
			b |= 0x80
		}
		buf[i] = b
		i++
		if v == 0 {
			break
		}
	}
	_, err := w.Write(buf[:i])
	return err
}
