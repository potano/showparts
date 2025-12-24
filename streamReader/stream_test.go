// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package streamReader

import (
	"fmt"
	"io"
	"os"
	"testing"
	"crypto/md5"
)


// Before testing the module under test, test the test helpers

func Test_synthesized_at_once(t *testing.T) {
	buf := make([]byte, 4096)
	reader := newSynthesizedFileReader(4096)
	n, err := reader.Read(buf)
	if err != nil {
		t.Errorf("got error %s", err)
		t.Fail()
	}
	if n != len(buf) {
		t.Errorf("read %d bytes; expected %d", n, len(buf))
		t.Fail()
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
		t.Fail()
	}
}


func Test_synthesized_multiple_reads(t *testing.T) {
	var sector, numSectors int
	sizes := []int{1, 5, 3, 2}
	for _, sz := range sizes {
		numSectors += sz
	}
	reader := newSynthesizedFileReader(numSectors * 512)
	for i, sz := range sizes {
		buf := make([]byte, sz * 512)
		n, err := reader.Read(buf)
		if err != nil {
			t.Errorf("got error %s reading chunk %d", err, i)
			t.Fail()
		}
		if n != len(buf) {
			t.Errorf("read %d bytes; expected %d in chunk %d", n, len(buf), i)
			t.Fail()
		}
		if !gotExpectedSectors(sector, buf) {
			t.Error("failed sector match")
			t.Fail()
		}
		sector += sz
	}
}


func Test_synthesized_temp_file(t *testing.T) {
	tmpfileName := "tempfile"
	testSize := 8192
	fh, err := os.Create(tmpfileName)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer func () {
		fh.Close()
		os.Remove(tmpfileName)
	}()
	reader := newSynthesizedFileReader(testSize)
	n, err := io.Copy(fh, reader)
	if err != nil {
		t.Errorf("%s copying to %s", err, tmpfileName)
	}
	if n != int64(testSize) {
		t.Errorf("expected to copy %d bytes; copied %d", testSize, n)
	}
	buf := make([]byte, testSize)
	fh.Seek(0, os.SEEK_SET)
	n2, err := fh.Read(buf)
	if err != nil {
		t.Errorf("%s reading from %s", err, tmpfileName)
	}
	if n2 != testSize {
		t.Errorf("expected to read %d bytes; read %d", testSize, n2)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
		t.Fail()
	}
}


func Test_synthesized_temp_file_type(t *testing.T) {
	tmpfileName := "tempfile"
	testSize := 8192
	fh, err := createSynthesizedTempFile(tmpfileName, testSize)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	buf := make([]byte, testSize)
	n2, err := fh.Read(buf)
	if err != nil {
		t.Errorf("%s reading from %s", err, tmpfileName)
	}
	if n2 != testSize {
		t.Errorf("expected to read %d bytes; read %d", testSize, n2)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
		t.Fail()
	}
}


const (
	testCompressedFile1Size = 8192
	testCompressedFile1GzipSize = 100
	testCompressedFile1GzipMD5 = "92abfcc4da04e884c2d66840cf8b2f77"
)

func Test_compressed_synthesized_at_once(t *testing.T) {
	buf := make([]byte, testCompressedFile1Size)
	reader := newCompressedSynthesizedFileReader(testCompressedFile1Size, Compression_gzip)
	n, err := reader.Read(buf)
	if err != nil && err != io.EOF {
		t.Errorf("got error %s", err)
		t.Fail()
	}
	if n != testCompressedFile1GzipSize {
		t.Errorf("read %d bytes; expected %d", n, testCompressedFile1GzipSize)
		t.Fail()
	}
	hash := fmt.Sprintf("%x", md5.Sum(buf[:n]))
	if hash != testCompressedFile1GzipMD5 {
		t.Errorf("wanted MD5 %s; got %s", testCompressedFile1GzipMD5, hash)
		t.Fail()
	}
}


func Test_compressed_synthesized_temp_file(t *testing.T) {
	tmpfileName := "tempfile.gz"
	testSize := 8192
	fh, err := createCompressedSynthesizedTempFile(tmpfileName, testSize, Compression_gzip)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	md := md5.New()
	_, err = io.Copy(md, fh)
	if err != nil {
		t.Errorf("%s computing MD5 sum of %s", err, tmpfileName)
	}
	hash := fmt.Sprintf("%x", md.Sum(nil))
	if hash != testCompressedFile1GzipMD5 {
		t.Errorf("wanted MD5 %s; got %s", testCompressedFile1GzipMD5, hash)
		t.Fail()
	}
}



// Additional helpers

func testSfileObject (t *testing.T, got, want *Sfile) {
	t.Helper()
	if got.filename != want.filename {
		t.Errorf("wanted filename %s; got %s", want.filename, got.filename)
	}
	if got.fh == nil || got.reader == nil {
		if got.fh == nil {
			t.Error("no os.File object set")
		}
		if got.reader == nil {
			t.Error("no os.reader object set")
		}
	} else if want.reader == want.fh {
		if got.reader != got.fh {
			t.Error("expected fh and reader to be the same, but they differ")
		}
	} else if got.reader == got.fh {
		t.Error("expected fh and reader to be different, but they are the same")
	}
	if got.startPos != 0 {
		t.Errorf("expected startPos to be 0, but it is %d", got.startPos)
	}
	if got.readPos != 0 {
		t.Errorf("expected readPos to be 0, but it is %d", got.readPos)
	}
	if len(got.stored) != MaxReadLen {
		t.Errorf("expected stored buffer to hold %d bytes, not %d",
			MaxReadLen, len(got.stored))
	}
	if got.seekable != want.seekable {
		t.Errorf("wanted seekable=%t; got %t", want.seekable, got.seekable)
	}
}

var (	// Used only to populate the Sfile entries for use with testSfileObject()
	dummyFile1 = os.Stdout
	dummyFile2 = os.Stderr
)


func programmed_test_regular_file(t *testing.T, tmpfileName string, testSize, sectorSize int,
		program []struct{sector, sectorCount int}) {
	t.Helper()
	fh, err := createSynthesizedTempFile(tmpfileName, testSize)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	workProgram(t, reader, testSize, sectorSize, program)
}


func programmed_test_streamed_regular_file(t *testing.T, tmpfileName string,
		testSize, sectorSize int, program []struct{sector, sectorCount int}) {
	t.Helper()
	fh, err := newSynthesizedReaderFileStream(testSize)
	if err != nil {
		t.Errorf("%s creating temporary file stream %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	workProgram(t, reader, testSize, sectorSize, program)
}


func programmed_test_regular_gzip_file(t *testing.T, tmpfileName string, testSize, sectorSize int,
		program []struct{sector, sectorCount int}) {
	t.Helper()
	compression := Compression_gzip
	fh, err := createCompressedSynthesizedTempFile(tmpfileName, testSize, compression)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, compression)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	workProgram(t, reader, testSize, sectorSize, program)
}


func programmed_test_streamed_gzip_file(t *testing.T, tmpfileName string,
		testSize, sectorSize int, program []struct{sector, sectorCount int}) {
	t.Helper()
	compression := Compression_gzip
	fh, err := newCompressedSynthesizedReaderFileStream(testSize, compression)
	if err != nil {
		t.Errorf("%s creating temporary file stream %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh, compression)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	workProgram(t, reader, testSize, sectorSize, program)
}


func workProgram(t *testing.T, reader *Sfile, testSize, sectorSize int,
		program []struct{sector, sectorCount int}) {
	t.Helper()
	workbuf := make([]byte, testSize)
	for step, info := range program {
		sector := info.sector
		count := info.sectorCount
		pos := sector * sectorSize
		size := count * sectorSize
		buf := workbuf[:size]
		err := reader.ReadAt(buf, pos)
		if err != nil {
			t.Errorf("%s reading from step %d (sector %d)", err, step, sector)
		}
		if !gotExpectedSectors(sector * sectorSize / 512, buf) {
			t.Errorf("program step %d: failed sector match", step)
		}
	}
}


func copyout_framework(t *testing.T, tmpfileName string, testSize, sectorSize int,
		programs []func (copyoutFrameworkContext) error) {
	t.Helper()
	fh, err := createSynthesizedTempFile(tmpfileName, testSize)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	ctx := copyoutFrameworkContext{reader, sectorSize}
	for progX, prog := range programs {
		err = prog(ctx)
		if err != nil {
			t.Errorf("%s at program step %d", err, progX)
		}
	}
}


type copyoutFrameworkContext struct {
	reader *Sfile
	sectorSize int
}

type copyoutTestProgram func (copyoutFrameworkContext) error


func makeCopyoutWriterStep(filename string,
		setupFn func (ctx copyoutFrameworkContext, writer *CpWriter) error,
		program []struct{seekSector, wantSector, sectorCount int}) copyoutTestProgram {
	return func (ctx copyoutFrameworkContext) error {
		fh, err := createSynthesizedTempFile(filename, 0)
		if err != nil {
			return fmt.Errorf("%s creating temporary file %s", err, filename)
		}
		writer, err := ctx.reader.NewCopyWriter(filename, fh, Compression_none)
		if err != nil {
			return fmt.Errorf("%s creating writer", err)
		}
		defer writer.Close()
		err = setupFn(ctx, writer)
		if err != nil {
			return err
		}
		maxSectors := 0
		for _, step := range program {
			if step.sectorCount > maxSectors {
				maxSectors = step.sectorCount
			}
		}
		workbuf := make([]byte, maxSectors * ctx.sectorSize)
		for stepX, step := range program {
			seekSector := step.seekSector
			count := step.sectorCount
			pos := seekSector * ctx.sectorSize
			size := count * ctx.sectorSize
			buf := workbuf[:size]
			_, err = fh.Seek(int64(pos), os.SEEK_SET)
			if err != nil {
				return err
			}
			_, err := fh.Read(buf)
			if err != nil {
				return err
			}
			if !gotExpectedSectors(step.wantSector * ctx.sectorSize / 512, buf) {
				return fmt.Errorf("program step %d: failed sector match", stepX)
			}
		}
		return nil
	}
}



// Now the tests of the package

// Group 1: regular file, uncompressed

func Test_regular_reader_half_file(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	fh, err := createSynthesizedTempFile(tmpfileName, testSize)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	testSfileObject(t, reader, &Sfile{tmpfileName, dummyFile1, dummyFile1, 0, 0, nil, true})
	buf := make([]byte, testSize / 2)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_regular_reader_whole_file(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	fh, err := createSynthesizedTempFile(tmpfileName, testSize)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	buf := make([]byte, testSize)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Errorf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_regular_reader_sequential_reads(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {2, 2} }
	sectorSize := 512
	programmed_test_regular_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_regular_reader_backtracking_reads(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {1, 3} }
	sectorSize := 512
	programmed_test_regular_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_regular_reader_skip_ahead(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {4, 4} }
	sectorSize := 512
	programmed_test_regular_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_regular_reader_4096(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 36864
	program := []struct{sector, sectorCount int} { {0, 2}, {1, 3}, {6, 3} }
	sectorSize := 4096
	programmed_test_regular_file(t, tmpfileName, testSize, sectorSize, program)
}




// Group 2: uncompressed stream

func Test_stream_reader_half_file(t *testing.T) {
	tmpfileName := "stdin"
	testSize := 8192
	fh, err := newSynthesizedReaderFileStream(testSize)
	if err != nil {
		t.Errorf("%s creating temporary file stream %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	testSfileObject(t, reader, &Sfile{tmpfileName, dummyFile1, dummyFile1, 0, 0, nil, false})
	buf := make([]byte, testSize / 2)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_stream_reader_whole_file(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	fh, err := newSynthesizedReaderFileStream(testSize)
	if err != nil {
		t.Errorf("%s creating temporary file stream %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh, Compression_none)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	buf := make([]byte, testSize)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Errorf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_stream_reader_sequential_reads(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {2, 2} }
	sectorSize := 512
	programmed_test_streamed_regular_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_stream_reader_backtracking_reads(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {1, 3} }
	sectorSize := 512
	programmed_test_streamed_regular_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_stream_reader_skip_ahead(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {4, 4} }
	sectorSize := 512
	programmed_test_streamed_regular_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_stream_reader_4096(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 36864
	program := []struct{sector, sectorCount int} { {0, 2}, {1, 3}, {6, 3} }
	sectorSize := 4096
	programmed_test_streamed_regular_file(t, tmpfileName, testSize, sectorSize, program)
}




// Group 3: regular file holding gzip-compressed image

func Test_regular_gzip_reader_half_file(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 8192
	compression := Compression_gzip
	fh, err := createCompressedSynthesizedTempFile(tmpfileName, testSize, compression)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, compression)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	testSfileObject(t, reader, &Sfile{tmpfileName, dummyFile1, dummyFile2, 0, 0, nil, false})
	buf := make([]byte, testSize / 2)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_regular_gzip_reader_whole_file(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 8192
	compression := Compression_gzip
	fh, err := createCompressedSynthesizedTempFile(tmpfileName, testSize, compression)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, compression)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	buf := make([]byte, testSize)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Errorf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_regular_gzip_reader_sequential_reads(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {2, 2} }
	sectorSize := 512
	programmed_test_regular_gzip_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_regular_gzip_reader_backtracking_reads(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {1, 3} }
	sectorSize := 512
	programmed_test_regular_gzip_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_regular_gzip_reader_skip_ahead(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 8192
	program := []struct{sector, sectorCount int} { {0, 2}, {4, 4} }
	sectorSize := 512
	programmed_test_regular_gzip_file(t, tmpfileName, testSize, sectorSize, program)
}


func Test_regular_gzip_reader_4096(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 36864
	program := []struct{sector, sectorCount int} { {0, 2}, {1, 3}, {6, 3} }
	sectorSize := 4096
	programmed_test_regular_gzip_file(t, tmpfileName, testSize, sectorSize, program)
}




// Group 4: gzip-compressed streams

func Test_stream_gzip_reader_half_file(t *testing.T) {
	tmpfileName := "stdin"
	testSize := 8192
	compressor := Compression_gzip
	fh, err := newCompressedSynthesizedReaderFileStream(testSize, compressor)
	if err != nil {
		t.Errorf("%s creating temporary file stream %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh, compressor)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	testSfileObject(t, reader, &Sfile{tmpfileName, dummyFile1, dummyFile2, 0, 0, nil, false})
	buf := make([]byte, testSize / 2)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_stream_gzip_reader_whole_file(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	compression := Compression_gzip
	fh, err := newCompressedSynthesizedReaderFileStream(testSize, compression)
	if err != nil {
		t.Errorf("%s creating temporary file stream %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh, compression)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	buf := make([]byte, testSize)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Errorf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}




// Group 5: tests of detection of filename extension

func Test_regular_reader_guess_uncompressed(t *testing.T) {
	tmpfileName := "tempfile.img"
	testSize := 8192
	fh, err := createSynthesizedTempFile(tmpfileName, testSize)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, Compression_guess)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	testSfileObject(t, reader, &Sfile{tmpfileName, dummyFile1, dummyFile1, 0, 0, nil, true})
	buf := make([]byte, testSize / 2)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}


func Test_regular_reader_guess_gzip(t *testing.T) {
	tmpfileName := "tempfile.img.gz"
	testSize := 8192
	fh, err := createCompressedSynthesizedTempFile(tmpfileName, testSize, Compression_gzip)
	if err != nil {
		t.Errorf("%s creating temporary file %s", err, tmpfileName)
	}
	defer fh.Close()
	reader, err := NewReader(tmpfileName, fh.fh, Compression_guess)
	if err != nil {
		t.Fatalf("NewReader error %s", err)
	}
	testSfileObject(t, reader, &Sfile{tmpfileName, dummyFile1, dummyFile2, 0, 0, nil, false})
	buf := make([]byte, testSize / 2)
	err = reader.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("%s reading from start of %s", err, tmpfileName)
	}
	if !gotExpectedSectors(0, buf) {
		t.Error("failed sector match")
	}
}




// Group 6: copy-out function

func Test_copy_out_one_from_uncompressed_no_overlap(t *testing.T) {
	inputTempFileName := "temp_in.img"
	sectorSize := 512
	inputSectors := 20
	outputTempFileName := "temp_out.img"
	copyStartSector := 10
	copyNumSectors := 5
	fileStart := make([]byte, sectorSize * 4)
	programs := []func (ctx copyoutFrameworkContext) error {
		func (ctx copyoutFrameworkContext) error {
			return ctx.reader.ReadAt(fileStart, 0)
		},
		makeCopyoutWriterStep(outputTempFileName,
			func (ctx copyoutFrameworkContext, writer *CpWriter) error {
				return writer.CopyOutRange(copyStartSector * ctx.sectorSize,
					copyNumSectors * ctx.sectorSize)
			},
			[]struct{seekSector, wantSector, sectorCount int} {
				{0, copyStartSector, copyNumSectors},
			},
		),
	}
	copyout_framework(t, inputTempFileName, inputSectors * sectorSize, sectorSize, programs)
}


func Test_copy_out_one_from_uncompressed_write_preread(t *testing.T) {
	inputTempFileName := "temp_in.img"
	sectorSize := 512
	inputSectors := 20
	outputTempFileName := "temp_out.img"
	copyStartSector := 10
	copyNumSectors := 5
	fileStart := make([]byte, sectorSize * 4)
	programs := []func (ctx copyoutFrameworkContext) error {
		func (ctx copyoutFrameworkContext) error {
			return ctx.reader.ReadAt(fileStart, 0)
		},
		makeCopyoutWriterStep(outputTempFileName,
			func (ctx copyoutFrameworkContext, writer *CpWriter) error {
				_, err := writer.Write(fileStart[:512])
				if err != nil {
					return err
				}
				return writer.CopyOutRange(copyStartSector * ctx.sectorSize,
					copyNumSectors * ctx.sectorSize)
			},
			[]struct{seekSector, wantSector, sectorCount int} {
				{0, 0, 1},
				{1, copyStartSector, copyNumSectors},
			},
		),
	}
	copyout_framework(t, inputTempFileName, inputSectors * sectorSize, sectorSize, programs)
}


func Test_copy_two_from_uncompressed_no_overlap(t *testing.T) {
	inputTempFileName := "temp_in.img"
	sectorSize := 512
	inputSectors := 20
	outputTempFileName1 := "temp_out1.img"
	copyStartSector1 := 3
	copyNumSectors1 := 4
	outputTempFileName2 := "temp_out2.img"
	copyStartSector2 := 10
	copyNumSectors2 := 5
	programs := []func (ctx copyoutFrameworkContext) error {
		makeCopyoutWriterStep(outputTempFileName1,
			func (ctx copyoutFrameworkContext, writer *CpWriter) error {
				return writer.CopyOutRange(copyStartSector1 * ctx.sectorSize,
					copyNumSectors1 * ctx.sectorSize)
			},
			[]struct{seekSector, wantSector, sectorCount int} {
				{0, copyStartSector1, copyNumSectors1},
			},
		),
		makeCopyoutWriterStep(outputTempFileName2,
			func (ctx copyoutFrameworkContext, writer *CpWriter) error {
				return writer.CopyOutRange(copyStartSector2 * ctx.sectorSize,
					copyNumSectors2 * ctx.sectorSize)
			},
			[]struct{seekSector, wantSector, sectorCount int} {
				{0, copyStartSector2, copyNumSectors2},
			},
		),
	}
	copyout_framework(t, inputTempFileName, inputSectors * sectorSize, sectorSize, programs)
}


func Test_copy_two_from_uncompressed_small_overlap(t *testing.T) {
	inputTempFileName := "temp_in.img"
	sectorSize := 512
	inputSectors := 20
	outputTempFileName1 := "temp_out1.img"
	copyStartSector1 := 3
	copyNumSectors1 := 4
	outputTempFileName2 := "temp_out2.img"
	copyStartSector2 := 6
	copyNumSectors2 := 5
	programs := []func (ctx copyoutFrameworkContext) error {
		makeCopyoutWriterStep(outputTempFileName1,
			func (ctx copyoutFrameworkContext, writer *CpWriter) error {
				return writer.CopyOutRange(copyStartSector1 * ctx.sectorSize,
					copyNumSectors1 * ctx.sectorSize)
			},
			[]struct{seekSector, wantSector, sectorCount int} {
				{0, copyStartSector1, copyNumSectors1},
			},
		),
		makeCopyoutWriterStep(outputTempFileName2,
			func (ctx copyoutFrameworkContext, writer *CpWriter) error {
				return writer.CopyOutRange(copyStartSector2 * ctx.sectorSize,
					copyNumSectors2 * ctx.sectorSize)
			},
			[]struct{seekSector, wantSector, sectorCount int} {
				{0, copyStartSector2, copyNumSectors2},
			},
		),
	}
	copyout_framework(t, inputTempFileName, inputSectors * sectorSize, sectorSize, programs)
}


