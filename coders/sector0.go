// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package coders

import (
	"fmt"
	"io"
	"encoding/binary"
)


const (
	MBRAtt_protective = 1 << iota
	MBRAtt_ESP
	MBRAtt_bootable
	MBRAtt_extended
	MBRAtt_copy_protected
)


type Sector0 struct {
	AttMask int
	Signature uint32
	PartitionTableCapacity int
	Partitions []MBR_entry
}


type MBR_entry struct {
	Index int
	Type byte
	Boot bool
	Start_CHS MBR_CHS
	End_CHS MBR_CHS
	Start_LBA uint32
	NumSectors uint32
}


type MBR_CHS struct {
	Cylinder uint16
	Head, Sector byte
}



const partitionTableSize = 4
const disksigOffset = 0x1B8
const ptableStart = 0x1BE
const bootsigOffset = 0x1FE
const copyProtectIndicatorValue = 0x5A5A
const protectivePartitionType = 0xEE
const efiSystemPartitionType = 0xEF
const extendedPartitionType = 5
const w95ExtendedPartitionType = 15
const expectedSignature = 0xAA55


type XS0_grossLayout struct {
	_ [disksigOffset]byte
	DiskSig uint32
	CPFlag uint16
	PartTable [partitionTableSize]XMBR_entry
	Signature uint16
}

type XMBR_entry struct {
	Status byte
	StartCHS [3]byte
	Type byte
	EndCHS [3]byte
	LBA uint32
	NumSectors uint32
}


func DecodeSector0(buf []byte) (Sector0, error) {
	var sec0 Sector0
	if len(buf) < minimumSectorSize {
		return sec0, tooShortError("sector0", minimumSectorSize) 
	}

	var mbr XS0_grossLayout
	_, err := binary.Decode(buf, binary.LittleEndian, &mbr)
	if err != nil {
		return sec0, decoderError("sector0", err)
	}
	if mbr.Signature != expectedSignature {
		return sec0, notBootSectorError()
	}
	sec0.Signature = mbr.DiskSig
	if mbr.CPFlag == copyProtectIndicatorValue {
		sec0.AttMask |= MBRAtt_copy_protected
	}
	sec0.PartitionTableCapacity = partitionTableSize
	var partitions []MBR_entry
	for pX := 0; pX < partitionTableSize; pX++ {
		tp := mbr.PartTable[pX].Type
		if tp == 0 {
			continue
		}
		var entry MBR_entry
		entry.Index = pX + 1
		entry.Type = tp
		entry.Boot = mbr.PartTable[pX].Status == 0x80
		decodeCHS(& entry.Start_CHS, mbr.PartTable[pX].StartCHS)
		decodeCHS(& entry.End_CHS, mbr.PartTable[pX].EndCHS)
		entry.Start_LBA = mbr.PartTable[pX].LBA
		entry.NumSectors = mbr.PartTable[pX].NumSectors
		partitions = append(partitions, entry)
		switch tp {
		case protectivePartitionType:
			sec0.AttMask |= MBRAtt_protective
		case efiSystemPartitionType:
			sec0.AttMask |= MBRAtt_ESP
		case extendedPartitionType, w95ExtendedPartitionType:
			sec0.AttMask |= MBRAtt_extended
		}
		if entry.Boot {
			sec0.AttMask |= MBRAtt_bootable
		}
	}
	sec0.Partitions = partitions
	return sec0, nil
}


func decodeCHS(targ *MBR_CHS, src [3]byte) {
	targ.Head = src[0]
	targ.Sector = src[1] & 0x3F
	targ.Cylinder = (uint16(src[1] & 0xC0) << 2) + uint16(src[2])
}




func IsExtendedPartitionType(tp uint16) bool {
	return tp == extendedPartitionType || tp == w95ExtendedPartitionType
}


func (s Sector0) ExtendedEntry() *MBR_entry {
	for _, p := range s.Partitions {
		if IsExtendedPartitionType(uint16(p.Type)) {
			return &p
		}
	}
	return nil
}




func (s Sector0) IsProtectiveMBR() bool {
	return s.AttMask & MBRAtt_protective > 0
}

func (s Sector0) HasESP() bool {
	return s.AttMask & MBRAtt_ESP > 0
}

func (s Sector0) IsBootable() bool {
	return s.AttMask & MBRAtt_bootable > 0
}

func (s Sector0) HasExtendedPartition() bool {
	return s.AttMask & MBRAtt_extended > 0
}

func (s Sector0) IsCopyProtected() bool {
	return s.AttMask & MBRAtt_copy_protected > 0
}




func DumpSector0Info(s0 Sector0, outfh io.Writer, leftpad string) {
	fmt.Fprintf(outfh, "%sIs protective MBR: %t\n", leftpad, s0.IsProtectiveMBR())
	fmt.Fprintf(outfh, "%sHas EFI System Partition: %t\n", leftpad, s0.HasESP())
	fmt.Fprintf(outfh, "%sIs bootable: %t\n", leftpad, s0.IsBootable())
	fmt.Fprintf(outfh, "%sHas extended partition: %t\n", leftpad, s0.HasExtendedPartition())
	fmt.Fprintf(outfh, "%sIs copy protected: %t\n", leftpad, s0.IsCopyProtected())
	fmt.Fprintf(outfh, "%sDisk signature: %08X\n", leftpad, s0.Signature)
	fmt.Fprintf(outfh, "%sPartition-table capacity: %d\n", leftpad, s0.PartitionTableCapacity)
	fmt.Fprintf(outfh, "%sPartitions:\n", leftpad)
	for _, p := range s0.Partitions {
		if p.Type == 0 {
			continue
		}
		fmt.Fprintf(outfh, "%s  %d:  Type: %02X\n", leftpad, p.Index, p.Type)
		fmt.Fprintf(outfh, "%s       Bootable: %t\n", leftpad, p.Boot)
		fmt.Fprintf(outfh, "%s       CHS: Start (%d, %d, %d), End (%d, %d, %d)\n", leftpad,
			p.Start_CHS.Cylinder, p.Start_CHS.Head, p.Start_CHS.Sector,
			p.End_CHS.Cylinder, p.End_CHS.Head, p.End_CHS.Sector)
		fmt.Fprintf(outfh, "%s       Starting LBA: %d (0x%X)\n", leftpad,
			p.Start_LBA, p.Start_LBA)
		fmt.Fprintf(outfh, "%s       Number of sectors: %d\n", leftpad, p.NumSectors)
	}
}

