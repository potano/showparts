// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package streamReader

import (
	"io"
	"os"
	"fmt"
	"bytes"
	"compress/gzip"
)


const (
	workSectorSize = 512
	marklen = 16
	marksPerSector = workSectorSize / marklen
)


/*
 * These helpers generate streams and files that are useful for testing.
 * Each sector of the generated streams and files are filled with indications of the sector
 * number to allow for verification that the correct sectors were fetched.
 *
 * These are the available generators:
 *
 * The newSynthesizedFileReader(size int) function returns an io.ReadCloser that reads from the
 * generator.  It returns sectors up to the specified size, at which point it returns an io.EOF
 * error object.  All the other generators are based on this.
 *
 * The newSynthesizedReaderFileStream(size int) function returns an *os.File object that
 * produces an uncompressed stream.
 *
 * The createSynthesizedTempFile(filename string, size int) function generates a temporary
 * file of the specified size and having the specified name.  The function returns an
 * io.ReadSeekCloser object with the file pointer reset to offset zero.  The Close()
 * method also removes the temporary file.
 *
 * newCompressedSynthesizedFileReader(size int, method int) function returns an io.ReadCloser
 * that reads from a compressed version of the generator.  The method argument is one of
 * the Compression_* constants.  The compressed-stream generators are based on this.
 *
 * The newCompressedSynthesizedReaderFileStream(filename string, size, method int) function
 * is like createSynthesizedTempFile() except that it produces a compressed stream.
 *
 * The createCompressedSynthesizedTempFile(filename string, size, method int) function
 * generates a compressed temporary file in a way similar to createSynthesizedTempFile().
 *
 * In addition, the gotExpectedSectors() function checks that the sectors fetched into a
 * buffer are the ones that were supposed to be fetched.
 */



type synthesizedFileReader struct {
	numSectors, sectorNumber, nextpos int
	buf []byte
}


func newSynthesizedFileReader(size int) *synthesizedFileReader {
	if len(makeSectorMark(0)) != marklen {
		panic("unexpected mark length")
	}
	numSectors := size / workSectorSize
	return &synthesizedFileReader{numSectors, 0, -1, make([]byte, workSectorSize)}
}


func (sr *synthesizedFileReader) Read(buf []byte) (int, error) {
	outpos := 0
	for outpos < len(buf) {
		if sr.nextpos < 0 || sr.nextpos >= len(sr.buf) {
			mark := makeSectorMark(sr.sectorNumber)
			sr.sectorNumber++
			if sr.sectorNumber > sr.numSectors {
				return outpos, io.EOF
			}
			for o := 0; o < workSectorSize; o += marklen {
				copy(sr.buf[o:], mark)
			}
			sr.nextpos = 0
		}
		copylen := len(buf) - outpos
		if copylen > len(sr.buf) - sr.nextpos {
			copylen = len(sr.buf) - sr.nextpos
		}
		copy(buf[outpos:], sr.buf[sr.nextpos:sr.nextpos+copylen])
		outpos += copylen
		sr.nextpos += copylen
	}
	return outpos, nil
}


func (sr *synthesizedFileReader) Seek(int64, int) (int64, error) {return 0, nil}
func (sr *synthesizedFileReader) Close() error {return nil}


func makeSectorMark(sector int) []byte {
	return []byte(fmt.Sprintf("[sector %7d]", sector))
}


func gotExpectedSectors(sectorNumber int, buf []byte) bool {
	bufpos := 0
	for bufpos < len(buf) - (workSectorSize - 1) {
		mark := makeSectorMark(sectorNumber)
		if !bytes.Equal(buf[bufpos:bufpos+marklen], mark) {
			return false
		}
		bufpos7 := bufpos + (marksPerSector - 1) * marklen
		if !bytes.Equal(buf[bufpos7:bufpos7+marklen], mark) {
			return false
		}
		bufpos += workSectorSize
		sectorNumber++
	}
	return bufpos == len(buf)	// need a whole number of sectors
}




func newSynthesizedReaderFileStream(size int) (*os.File, error) {
	reader := newSynthesizedFileReader(size)
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	go func () {
		io.Copy(writePipe, reader)
		writePipe.Close()
	}()
	return readPipe, nil
}




type synthesizedTempFile struct {
	filename string
	fh *os.File
}


func createSynthesizedTempFile(filename string, size int) (*synthesizedTempFile, error) {
	fh, err := os.Create(filename)
	if err != nil {
		return nil, err
	}
	reader := newSynthesizedFileReader(size)
	n, err := io.Copy(fh, reader)
	if err != nil {
		return nil, err
	}
	if n != int64(size) {
		return nil, fmt.Errorf("expected to copy %d bytes %s; copied %d", size, filename, n)
	}
	fh.Seek(0, os.SEEK_SET)
	return &synthesizedTempFile{filename, fh}, nil
}


func (st *synthesizedTempFile) Seek(offset int64, whence int) (int64, error) {
	return st.fh.Seek(offset, whence)
}


func (st *synthesizedTempFile) Read(buf []byte) (int, error) {
	return st.fh.Read(buf)
}


func (st *synthesizedTempFile) Write(buf []byte) (int, error) {
	return st.fh.Write(buf)
}


func (st *synthesizedTempFile) Close() error {
	st.fh.Close()
	os.Remove(st.filename)
	return nil
}






type compressedSynthesizedFileReader struct {
	lumpyReader io.Reader
}


func newCompressedSynthesizedFileReader(size int, method int) *compressedSynthesizedFileReader {
	readEnd, writeEnd := io.Pipe()
	var compressor io.WriteCloser
	switch method {
	case Compression_gzip:
		compressor = gzip.NewWriter(writeEnd)
	default:
		panic(fmt.Sprintf("unsupported compression method %d", method))
	}
	reader := newSynthesizedFileReader(size)
	go func () {
		buf := make([]byte, 8192)
		for {
			n, err := reader.Read(buf)
			if n > 0 {
				compressor.Write(buf[:n])
			}
			if err != nil {
				compressor.Close()
				writeEnd.Close()
				break
			}
		}
	} ()
	return &compressedSynthesizedFileReader{readEnd}
}


func (csr *compressedSynthesizedFileReader) Read(buf []byte) (int, error) {
	pos := 0
	for pos < len(buf) {
		n, err := csr.lumpyReader.Read(buf[pos:])
		pos += n
		if err != nil {
			return pos, err
		}
	}
	return pos, nil
}


func (sr *compressedSynthesizedFileReader) Seek(int64, int) (int64, error) {return 0, nil}
func (sr *compressedSynthesizedFileReader) Close() error {return nil}





func newCompressedSynthesizedReaderFileStream(size, method int) (*os.File, error) {
	reader := newCompressedSynthesizedFileReader(size, method)
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	go func () {
		io.Copy(writePipe, reader)
		writePipe.Close()
	}()
	return readPipe, nil
}



type compressedSynthesizedTempFile struct {
	filename string
	fh *os.File
}


func createCompressedSynthesizedTempFile(filename string, size, method int,
		) (*compressedSynthesizedTempFile, error) {
	fh, err := os.Create(filename)
	if err != nil {
		return nil, err
	}
	reader := newCompressedSynthesizedFileReader(size, method)
	_, err = io.Copy(fh, reader)
	if err != nil {
		return nil, err
	}
	fh.Seek(0, os.SEEK_SET)
	return &compressedSynthesizedTempFile{filename, fh}, nil
}


func (st *compressedSynthesizedTempFile) Seek(offset int64, whence int) (int64, error) {
	return st.fh.Seek(offset, whence)
}


func (st *compressedSynthesizedTempFile) Read(buf []byte) (int, error) {
	return st.fh.Read(buf)
}


func (st *compressedSynthesizedTempFile) Close() {
	st.fh.Close()
	os.Remove(st.filename)
}

