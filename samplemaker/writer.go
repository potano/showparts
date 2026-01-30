// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker

import (
	"io"
	"fmt"
)


const sectorStride = 50


type driveWriter struct {
	writer io.Writer
	sectorSize int
	zeroBuffer []byte
}


func newDriveWriter(writer io.Writer, sectorSize int) driveWriter {
	return driveWriter{
		writer: writer,
		sectorSize: sectorSize,
		zeroBuffer: make([]byte, sectorSize * sectorStride),
	}
}


func (dw driveWriter) writeSectors(buf []byte, sectors int) error {
	numBytes := sectors * dw.sectorSize
	if len(buf) > numBytes {
		return fmt.Errorf("attempt to write %d bytes into space of %d %d-byte sectors",
			len(buf), sectors, dw.sectorSize)
	}
	if len(buf) > 0 {
		n, err := dw.writer.Write(buf)
		if err != nil {
			return err
		}
		if n != len(buf) {
			return fmt.Errorf("short write of %d bytes--expected to write %d",
				n, len(buf))
		}
		numBytes -= n
	}
	for numBytes > 0 {
		chunk := numBytes
		if numBytes > len(dw.zeroBuffer) {
			chunk = len(dw.zeroBuffer)
		}
		n, err := dw.writer.Write(dw.zeroBuffer[:chunk])
		if err != nil {
			return err
		}
		if n != chunk {
			return fmt.Errorf("short write of %d bytes--expected to write %d",
				n, chunk)
		}
		numBytes -= chunk
	}
	return nil
}


type sectorStamper func (int, []byte)
func (dw driveWriter) writeStampedSectors(stamper sectorStamper, sectors int) error {
	stride := sectors
	if stride > sectorStride {
		stride = sectorStride
	}
	buf := make([]byte, stride * dw.sectorSize)
	var offset int
	for sect := 0; sect < sectors; sect++ {
		stamper(sect, buf[offset:offset+dw.sectorSize])
		offset += dw.sectorSize
		if offset >= len(buf) {
			n, err := dw.writer.Write(buf)
			if err != nil {
				return err
			}
			if n != len(buf) {
				return fmt.Errorf("expected to write %d bytes; wrote %d",
					len(buf), n)
			}
			offset = 0
		}
	}
	if offset > 0 {
		n, err := dw.writer.Write(buf[:offset])
		if err != nil {
			return err
		}
		if n != offset {
			return fmt.Errorf("expected to write %d bytes; wrote %d",
				len(buf), n)
		}
	}
	return nil
}



func (dw driveWriter) write(buf []byte) error {
	n, err := dw.writer.Write(buf)
	if err != nil {
		return err
	}
	if n != len(buf) {
		return fmt.Errorf("short write of %d bytes--expected to write %d", n, len(buf))
	}
	return nil
}

