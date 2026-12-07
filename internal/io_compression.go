package internal

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

// TODO: Reuse gzip readers & writers

func CompressData(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return []byte{}, nil
	}
	var dst bytes.Buffer

	zw := gzip.NewWriter(&dst)
	written, err := zw.Write(data)
	if err == nil && written != len(data) {
		err = io.ErrShortWrite
	}
	zw.Close()

	if err != nil {
		return nil, err
	}
	return dst.Bytes(), nil
}

func DecompressData(data []byte, maxSize int64) ([]byte, error) {
	if maxSize < 0 {
		return nil, fmt.Errorf("invalid decompressed data limit: %d", maxSize)
	}
	if len(data) == 0 {
		return []byte{}, nil
	}

	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	dst, err := io.ReadAll(io.LimitReader(zr, maxSize+1))
	if err != nil {
		zr.Close()
		return nil, err
	}
	if err := zr.Close(); err != nil {
		return nil, err
	}
	if int64(len(dst)) > maxSize {
		return nil, fmt.Errorf("decompressed data exceeds %d-byte limit", maxSize)
	}
	return dst, nil
}
