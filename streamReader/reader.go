// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package streamReader
        
import (
	"io"
        "os"
	"fmt"
	"io/fs"
	"compress/gzip"
)


type Sfile struct {
	filename string
	fh *os.File
	reader io.ReadCloser
	startPos, readPos int
	stored []byte
	seekable bool
}


const MaxReadLen = 16384


func NewReader(filename string, fh *os.File, cmode int) (*Sfile, error) {
	sf := &Sfile{filename: filename, fh: fh, stored: make([]byte, MaxReadLen)}
	cmode = compressionModeFromFilename(filename, cmode)
	switch cmode {
	case Compression_none:
		fileinfo, err := fh.Stat()
		if err != nil {
			return nil, err
		}
		sf.reader = fh
		mode := fileinfo.Mode()
		sf.seekable = mode & fs.ModeType == 0	// regular file
	case Compression_gzip:
		r, err := gzip.NewReader(fh)
		if err != nil {
			return nil, err
		}
		sf.reader = r
	default:
		return nil, sf.Errorf("cannot determine compression mode")
	}
	return sf, nil
}


func (sf *Sfile) ReadAt(buf []byte, offset int) error {
	if offset < sf.startPos {
		return sf.Errorf("read offset %d comes before start offset %d", offset, sf.startPos)
	}
	if len(buf) > MaxReadLen {
		return sf.Errorf("ReadAt: passed buffer is too large (%d bytes)", len(buf))
	}
	toSkip := offset - sf.readPos
	if toSkip < 0 {
		copy(sf.stored, sf.stored[offset - sf.startPos : sf.readPos - sf.startPos])
	} else if toSkip > 0 {
		err := sf.seek(offset)
		if err != nil {
			return err
		}
	}
	sf.startPos = offset

	// loop because streams (including decompressors) at EOF may be slow to finish
	for sf.readPos - offset < len(buf) {
		n, err := sf.reader.Read(sf.stored[sf.readPos - offset : len(buf)])
		atEOF := err == io.EOF
		if (err != nil && !atEOF) || (n == 0 && atEOF) {
			return sf.Errorf("%s while reading at offset %d", err, sf.readPos)
		}
		sf.readPos += n
	}
	copy(buf, sf.stored[:len(buf)])
	return nil
}


func (sf *Sfile) Close() {
	if sf.reader != sf.fh {
		sf.reader.Close()
	}
	sf.fh.Close()
}


// Note: "seeking" in this context always means to seek ahead of the current file position.
// This always implies that any stored data in the buffer would be flushed by establishing a
// new file position.  For this reason we can use the whole buffer for seeking ahead in a stream.
func (sf *Sfile) seek(pos int) error {
	if pos < sf.readPos {
		return sf.Errorf("attempt to seek back to %d", pos)
	}
	if sf.seekable {
		newpos, err := sf.fh.Seek(int64(pos), os.SEEK_SET)
		if err != nil {
			return sf.Errorf("%s seeking", err)
		}
		if newpos != int64(pos) {
			return sf.Errorf("EOF seeking to %d", pos)
		}
		sf.readPos = pos
	} else {
		// When the span to skip is larger than the buffer, we loop until we reach the
		// needed position.  We adjust the read length to prefer reading whole sectors.
		for sf.readPos < pos {
			chunkSize := pos - sf.readPos
			if chunkSize > MaxReadLen {
				chunkSize = MaxReadLen - (pos % MaxReadLen)	// align to sector
			}
			n, err := sf.reader.Read(sf.stored[:chunkSize])
			if err != nil {
				return sf.Errorf("%s seeking ahead", err)
			}
			if n != chunkSize {
				return sf.Errorf("EOF seeking ahead to %d", pos)
			}
			sf.readPos += chunkSize
		}
	}
	return nil
}


func (sf *Sfile) Errorf(msg string, parms...any) error {
	return fmt.Errorf("%s: %s", sf.filename, fmt.Sprintf(msg, parms...))
}

