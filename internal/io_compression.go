package internal

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"sync"
)

var gzipWriterPool = sync.Pool{
	New: func() any {
		return gzip.NewWriter(io.Discard)
	},
}

var gzipReaderPool = sync.Pool{
	New: func() any {
		return new(gzip.Reader)
	},
}

func CompressData(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return []byte{}, nil
	}
	var dst bytes.Buffer

	zw := gzipWriterPool.Get().(*gzip.Writer)
	zw.Reset(&dst)
	defer func() {
		zw.Reset(io.Discard)
		gzipWriterPool.Put(zw)
	}()

	written, err := zw.Write(data)
	if err == nil && written != len(data) {
		err = io.ErrShortWrite
	}
	if closeErr := zw.Close(); err == nil {
		err = closeErr
	}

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

	br := bytes.NewReader(data)
	zr := gzipReaderPool.Get().(*gzip.Reader)
	defer func() {
		br.Reset(nil)
		gzipReaderPool.Put(zr)
	}()

	if err := zr.Reset(br); err != nil {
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
