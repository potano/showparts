// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package coders
        
import (
	"io"
	"fmt"
        "encoding/binary"
	"unicode/utf8"
	"unicode/utf16"
)               


//go:generate go run mk_typetable.go


type Partition struct {
	Index int
	TypeCode uint16		// GPT: 16-bit gptfdisk code; MBR: 8-bit type code
	TypeGUID BinaryGUID	// GPT: type GUID; MBR: all zero
	PartUUID string		// GPT: partition GUID; MBR: string in form "iiiiiiii-pp"
	StartLBA uint64
	EndLBA uint64
	SizeSectors uint
	SizeBytes uint
	Attributes uint64
	Name string
}
type Partitions []Partition

// Note the special formatting of the GUID fields when referring to an MBR partition table:
// The type GUID is a string of the form "xx" where 'xx' is the two-hex-digit type code
// The unique GUID is a string of the form "xxxxxxxx-dd" where 'xxxxxxxx' is the MBR disk
// signature and 'dd' is the decimal index of the partition in the partition table



const UnknownTypeCode = 0xFFFF



/*
 * Generate Partition entries for an MBR partition table.  All the needed information is
 * already contained in the Sector0 object; only the sector size must be passed as an
 * additional argument.
 */
func (mbr Sector0) DecodePartitionTable(sectorSize int) Partitions {
	var partitions []Partition
	for _, mpart := range mbr.Partitions {
		partitions = append(partitions, Partition{
			Index: mpart.Index,
			TypeCode: uint16(mpart.Type),
			PartUUID: fmt.Sprintf("%08x-%02d", mbr.Signature, mpart.Index),
			StartLBA: uint64(mpart.Start_LBA),
			EndLBA: uint64(mpart.Start_LBA) + uint64(mpart.NumSectors) - 1,
			SizeSectors: uint(mpart.NumSectors),
			SizeBytes: uint(mpart.NumSectors) * uint(sectorSize),
		})
	}
	return partitions
}


/*
 * Generate Partition entry for logical partition specified in an extended MBR record.
 * Returns only the payload; does not return an entry for a pointer to another EMBR record.
 * Requires an index value, an LBA offset, and an MBR signature as well as a sector size.
 */
func (s0 Sector0) DecodeExtendedPartitionTable(sectorSize, index int, lbaOffset uint64,
		signature uint32) Partitions {
	var partitions []Partition
	for partX, mpart := range s0.Partitions {
		if partX > 1 {	// Only the first two entries are defined for EMBR records
			break
		}
		if !IsExtendedPartitionType(uint16(mpart.Type)) {
			startLBA := uint64(mpart.Start_LBA) + lbaOffset
			partitions = append(partitions, Partition{
				Index: index,
				TypeCode: uint16(mpart.Type),
				PartUUID: fmt.Sprintf("%08x-%02d", signature, index),
				StartLBA: startLBA,
				EndLBA: startLBA + uint64(mpart.NumSectors) - 1,
				SizeSectors: uint(mpart.NumSectors),
				SizeBytes: uint(mpart.NumSectors) * uint(sectorSize),
			})
			index++
		}
	}
	return partitions
}





const gptPartitionNamelenMax = 36


type XGPTPartition struct {
	TypeGUID BinaryGUID
	PartGUID BinaryGUID
	StartLBA uint64
	EndLBA uint64
	Attributes uint64
	Name [gptPartitionNamelenMax]uint16
}


/**
 * Generate Partition entries for a GPT partition table.  The caller must fetch the sectors
 * of the partition table as specified in the GPT header
 */
func (gpth GPT_Header) DecodePartitionTable(buf []byte) (Partitions, error) {
	var partitions []Partition
	var part Partition
	var raw XGPTPartition
	for i := 0; i < gpth.PartitionTableCapacity; i++ {
		offset := gpth.PartitionTableEntrySize * i
		_, err := binary.Decode(buf[offset:], binary.LittleEndian, &raw)
		if err != nil {
			return partitions, decoderError("GPT partition table", err)
		}
		if raw.TypeGUID.IsZero() {
			continue
		}
		var typeCode uint16
		if i, exists := partNameMap[raw.TypeGUID]; exists {
			typeCode = partdefs[i].gdiskType
		} else {
			typeCode = UnknownTypeCode
		}
		part.Index = i + 1
		part.TypeCode = typeCode
		part.TypeGUID = raw.TypeGUID
		part.PartUUID = raw.PartGUID.Decode()
		part.StartLBA = raw.StartLBA
		part.EndLBA = raw.EndLBA
		var numSectors uint
		if part.EndLBA >= part.StartLBA {
			numSectors = uint(1 + part.EndLBA - part.StartLBA)
		}
		part.SizeSectors = numSectors
		part.SizeBytes = numSectors * uint(gpth.SectorSize)
		part.Attributes = raw.Attributes
		name := make([]byte, 80)
		runes := utf16.Decode(raw.Name[:])
		pos := 0
		for _, r := range runes {
			if r == 0 {
				break
			}
			n := utf8.EncodeRune(name[pos:], r)
			pos += n
		}
		part.Name = string(name[:pos])
		partitions = append(partitions, part)
	}
	return partitions, nil
}




type partdefType struct {
	guid BinaryGUID
	modifier uint16
	gdiskType uint16
	name string
}

const (
	PTMod_normal = iota
	PTMod_MBR	// type code is a 8-bit MBR type code; no GUID defined
	PTMod_synth	// gptfdisk type code was synthesized
)






func (partitions Partitions) SummaryTable(outfh io.Writer, leftpad string) {
	fmt.Fprintf(outfh, "%sNumber  Start (sector)    End (sector)  Size       (Code) Name\n",
		leftpad)
	for _, part := range partitions {
		typestring, _ := part.typecodeString()
		fmt.Fprintf(outfh, "%s %3d     %11d     %11d    %-10s  %s\n", leftpad, part.Index,
			part.StartLBA, part.EndLBA, humanizeDriveBytes(part.SizeBytes), typestring)
	}
}


func (partitions Partitions) DetailedListing(outfh io.Writer, leftpad string) {
	for _, part := range partitions {
		DetailedPartitionInfo(part, outfh, leftpad)
	}
}

func DetailedPartitionInfo(part Partition, outfh io.Writer, leftpad string) {
	typestring, isGPT := part.typecodeString()
	var attDisplay string
	for _, pair := range attributeDescs {
		if (part.Attributes & pair.bit) > 0 {
			attDisplay += ", " + pair.desc
		}
	}
	if len(attDisplay) > 0 {
		attDisplay = ":" + attDisplay[1:]
	}
	fmt.Fprintf(outfh, "%sPartition %d\n", leftpad, part.Index)
	fmt.Fprintf(outfh, "%s   Type: %s\n", leftpad, typestring)
	if isGPT {
		fmt.Fprintf(outfh, "%s   PARTTYPE: %s\n", leftpad, part.TypeGUID.Decode())
	}
	fmt.Fprintf(outfh, "%s   PARTUUID: %s\n", leftpad, part.PartUUID)
	fmt.Fprintf(outfh, "%s   Start LBA: %d (0x%X)\n", leftpad, part.StartLBA, part.StartLBA)
	fmt.Fprintf(outfh, "%s   End LBA: %d (0x%X)\n", leftpad, part.EndLBA, part.EndLBA)
	fmt.Fprintf(outfh, "%s   Size: %d (0x%X) sectors; %s\n", leftpad, part.SizeSectors,
		part.SizeSectors, humanizeDriveBytes(part.SizeBytes))
	fmt.Fprintf(outfh, "%s   Attribute mask: 0x%X%s\n", leftpad, part.Attributes, attDisplay)
	fmt.Fprintf(outfh, "%s   Name: %s\n", leftpad, part.Name)
}



func (part Partition) typecodeString() (string, bool) {
	typeCode := part.TypeCode
	isGPT := typeCode > 255
	if i, exists := partCodeMap[typeCode]; exists {
		entry := partdefs[i]
		var width int
		if isGPT {
			width = 4
		} else {
			width = 2
		}
		if entry.modifier == PTMod_synth {
			return fmt.Sprintf("(%*x*) %s", width, typeCode, entry.name), isGPT
		} else {
			return fmt.Sprintf("(%*x) %s", width, typeCode, entry.name), isGPT
		}
	} else if part.TypeGUID.IsZero() {
		return fmt.Sprintf("(%02x) [unknown MBR type code]", typeCode), false
	}
	return "[unknown GPT partition type]", isGPT
}


var attributeDescs []struct{bit uint64; desc string} = []struct{bit uint64; desc string} {
	{1 << 0,  "Requred"},
	{1 << 1,  "Non-menu"},
	{1 << 2,  "Boot"},
	{1 << 60, "MS:Read-only"},
	{1 << 61, "MS:Shadow"},
	{1 << 62, "MS:Hidden"},
	{1 << 63, "MS:Don't mount"},
}




var partNameMap map[BinaryGUID]int
var partCodeMap map[uint16]int


func init() {
	partNameMap = make(map[BinaryGUID]int, len(partdefs))
	partCodeMap = make(map[uint16]int, len(partdefs))
	for i, entry := range partdefs {
		partNameMap[entry.guid] = i
		partCodeMap[entry.gdiskType] = i
	}
}

