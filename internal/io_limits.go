package internal

import (
	"errors"
	"fmt"
	"io"
)

const MaxPacketSize = 10 * 1024 * 1024

type HasLength interface {
	Len() int
}

func ValidateReadLength(r io.Reader, length, minEncodedSize uint64) (int, error) {
	if minEncodedSize == 0 {
		return 0, errors.New("size must be positive")
	}
	if length > uint64(MaxPacketSize)/minEncodedSize {
		return 0, fmt.Errorf("declared length %d exceeds packet size limit", length)
	}

	lengthReader, ok := r.(HasLength)
	if !ok {
		return int(length), nil
	}

	required := length * minEncodedSize
	remaining := lengthReader.Len()

	if remaining < 0 || required > uint64(remaining) {
		return 0, fmt.Errorf(
			"declared length %d requires at least %d bytes, only %d remain: %w",
			length, required, max(remaining, 0), io.ErrUnexpectedEOF,
		)
	}
	return int(length), nil
}
