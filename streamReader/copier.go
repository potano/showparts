// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package streamReader


import (
	"io"
	"fmt"
	"compress/gzip"
)


type CpWriter struct {
	filename string
	fh io.WriteCloser
	reader *Sfile
	writer io.WriteCloser
}


func (reader *Sfile) NewCopyWriter(filename string, fh io.WriteCloser, cmode int,
		) (*CpWriter, error) {
	cw := &CpWriter{filename: filename, fh: fh, reader: reader}
	cmode = compressionModeFromFilename(filename, cmode)
	switch cmode {
	case Compression_none:
		cw.writer = fh
	case Compression_gzip:
		w := gzip.NewWriter(fh)
		cw.writer = w
	default:
		return nil, fmt.Errorf("cannot determine compression mode for %s", filename)
	}
	return cw, nil
}


func (cw *CpWriter) CopyOutRange(offset, numBytes int) error {
	buf := make([]byte, MaxReadLen)
	for numBytes > 0 {
		tfLen := len(buf)
		if numBytes < tfLen {
			tfLen = numBytes
		}
		err := cw.reader.ReadAt(buf[:tfLen], offset)
		if err != nil {
			return err
		}
		n, err := cw.Write(buf[:tfLen])
		if err != nil {
			return err
		}
		if n < tfLen {
			return fmt.Errorf("short write to %s: wanted %d bytes, read %d",
				cw.filename, tfLen, n)
		}
		offset += tfLen
		numBytes -= tfLen
	}
	return nil
}


func (cw *CpWriter) Write(buf []byte) (int, error) {
	n, err := cw.writer.Write(buf)
	if err != nil {
		return n, fmt.Errorf("%s writing %s", err, cw.filename)
	}
	return n, nil
}


func (cw *CpWriter) Close() {
	cw.writer.Close()
	cw.fh.Close()
}
