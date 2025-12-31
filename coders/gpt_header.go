// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package coders

import (
	"bytes"
        "fmt"
        "io"
        "encoding/binary"
)


type GPT_Header struct {
	SectorSize int
	RevisionNumber string
	BackupHeaderLBA uint64
	FirstUsableLBA uint64
	LastUsableLBA uint64
	DiskGUID string
	PartitionTableLBA uint64
	PartitionTableCapacity int
	PartitionTableEntrySize int
	PartitionTableCRC uint32
	PartitionTableSizeBytes int
	PartitionTableSizeSectors int
}


var GPT_header_signature []byte = []byte("EFI PART")
const GPT_header_LBA = 1
const minGPT_header_size = 92


type XGPTHeader struct {
	Signature [8]byte
	RevisionFrac uint16
	RevisionWhole uint16
	HeaderSize uint32
	HeaderCRC32 uint32
	_ [4]byte
	HeaderLBA uint64
	BackupLBA uint64
	FirstUsableLBA uint64
	LastUsableLBA uint64
	DiskGUID BinaryGUID
	PartTableLBA uint64
	NumberPartTableEntries uint32
	PartTableEntrySize uint32
	PartTableCRC uint32
}


/**
 * buf: first 8192 bytes of the image
 */

func DecodeGPT_Header(buf []byte, assertedSectorSize int) (GPT_Header, error) {
	var gpth GPT_Header
	var raw XGPTHeader
	var testableSectorSizes []int
	if assertedSectorSize > 0 {
		testableSectorSizes = []int{assertedSectorSize}
	} else {
		testableSectorSizes = []int{NormalSectorSize, LargeSectorSize}
	}
	var sectorSize, sizesFound int
	for _, testSize := range testableSectorSizes {
		if len(buf) < testSize * 2 {
			return gpth, tooShortError("GPT header", testSize * 2)
		}
		_, err := binary.Decode(buf[testSize:], binary.LittleEndian, &raw)
		if err != nil {
			return gpth, decoderError("GPT header", err)
		}
		if bytes.Compare(raw.Signature[:], GPT_header_signature) == 0 &&
			raw.HeaderLBA == GPT_header_LBA &&
			raw.HeaderSize >= minGPT_header_size {
				sizesFound++
				sectorSize = testSize
		}
	}
	if sizesFound == 0 {
		return gpth, ErrNotGPT
	}
	if sizesFound > 1 {
		return gpth, ErrMultipleGPTs
	}
	if len(testableSectorSizes) > 1 {
		binary.Decode(buf[sectorSize:], binary.LittleEndian, &raw)
	}
	gpth.SectorSize = sectorSize
	gpth.RevisionNumber = fmt.Sprintf("%d.%d", raw.RevisionWhole, raw.RevisionFrac)
	gpth.BackupHeaderLBA = raw.BackupLBA
	gpth.FirstUsableLBA = raw.FirstUsableLBA
	gpth.LastUsableLBA = raw.LastUsableLBA
	gpth.DiskGUID = raw.DiskGUID.Decode()
	gpth.PartitionTableLBA = raw.PartTableLBA
	gpth.PartitionTableCapacity = int(raw.NumberPartTableEntries)
	gpth.PartitionTableEntrySize = int(raw.PartTableEntrySize)
	gpth.PartitionTableCRC = raw.PartTableCRC
	numBytes := gpth.PartitionTableCapacity * int(gpth.PartitionTableEntrySize)
	numSectors := (numBytes + gpth.SectorSize - 1) / gpth.SectorSize
	gpth.PartitionTableSizeBytes = numSectors * gpth.SectorSize
	gpth.PartitionTableSizeSectors = numSectors
	return gpth, nil
}


func DumpGPTHeaderInfo(gpth GPT_Header, outfh io.Writer, leftpad string) {
	fmt.Fprintf(outfh, "%sDisk sector size: %d bytes\n", leftpad, gpth.SectorSize)
	fmt.Fprintf(outfh, "%sGPT revision number: %s\n", leftpad, gpth.RevisionNumber)
	fmt.Fprintf(outfh, "%sBackup-GPT-header LBA: %d\n", leftpad, gpth.BackupHeaderLBA)
	fmt.Fprintf(outfh, "%sFirst usable LBA: %d (0x%X)\n", leftpad, gpth.FirstUsableLBA,
		gpth.FirstUsableLBA)
	fmt.Fprintf(outfh, "%sLast usable LBA: %d (0x%X)\n", leftpad, gpth.LastUsableLBA,
		gpth.LastUsableLBA)
	fmt.Fprintf(outfh, "%sDisk GUID: %s\n", leftpad, gpth.DiskGUID)
	fmt.Fprintf(outfh, "%sPartition-table LBA: %d (0x%X)\n", leftpad, gpth.PartitionTableLBA,
		gpth.PartitionTableLBA)
	fmt.Fprintf(outfh, "%sPartition-table capacity: %d entries\n", leftpad,
		gpth.PartitionTableCapacity)
	fmt.Fprintf(outfh, "%sPartition-table entry size: %d bytes\n", leftpad,
		gpth.PartitionTableEntrySize)
	fmt.Fprintf(outfh, "%sPartition-table size: %d bytes; %d sectors\n", leftpad,
		gpth.PartitionTableSizeBytes, gpth.PartitionTableSizeSectors)
	fmt.Fprintf(outfh, "%sPartition-table CRC: %08X\n", leftpad, gpth.PartitionTableCRC)
}

