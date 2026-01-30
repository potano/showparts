// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker
        
import (
	"fmt"
	"errors"
	"hash/crc32"
	"unicode/utf16"
	"encoding/binary"
)


const (
	mbrPartitionTableOffset = 0x1B8
	mbrBootSig = 0xAA55
)


type mbrData struct {
	partitions partitionVector
}

type embrData struct {
	dataPartition *Partition
	extendedPartition *allocatorType
	nextEmbrLBA, nextEmbrSize int
}

type gptData struct {
	partitions partitionVector
	numSectors int
	partitionTableImage []byte
}

type partitionVector []*Partition




func newMbr() *mbrData {
	return &mbrData{make([]*Partition, maxMbrPhysicalPartition)}
}

func (m *mbrData) sectorsRequired() int {
	return 1
}

func (m *mbrData) write(dr Drive, seg segment, writer driveWriter) error {
	sector := newMbrBinarySector()
	sector.Signature = dr.MbrSignature
	if dr.MbrCopyProtected {
		sector.Cpflag = 0x5A5A
	}
	for partX, part := range m.partitions {
		if part != nil {
			sector.partition(dr, partX, part.Type, part.Attributes & Patt_boot > 0,
				part.Start, 1 + part.End - part.Start)
		}
	}
	return sector.write(writer)
}

func (m *mbrData) addPartition(part *Partition) error {
	if part.MbrNumber <= maxMbrPhysicalPartition {
		return m.partitions.addPartition(part.MbrNumber, part, "MBR")
	}
	return nil
}

func (pv partitionVector) addPartition(number int, part *Partition, table string) error {
	if number < 1 || number > len(pv) {
		return fmt.Errorf("invalid %s partition number %d", table, number)
	}
	if pv[number - 1] != nil {
		return fmt.Errorf("reuse of %s partition number %d", table, number)
	}
	pv[number - 1] = part
	return nil
}



func (e *embrData) sectorsRequired() int {
	return 1
}

func (m *embrData) write(dr Drive, seg segment, writer driveWriter) error {
	extendedPart := m.extendedPartition
	if extendedPart == nil {
		return errors.New("EMBR record declared without an extended partition")
	}
	if m.dataPartition == nil {
		return writer.writeSectors(nil, 1)
	}
	extendedAreaLBA := extendedPart.segments[0].startLBA
	sector := newMbrBinarySector()
	part := m.dataPartition
	sector.partition(dr, 0, part.Type, part.Attributes & Patt_boot > 0,
		part.Start - seg.startLBA, 1 + part.End - part.Start)
	if m.nextEmbrSize > 0 {
		sector.partition(dr, 1, extendedPart.partType, false,
			m.nextEmbrLBA - extendedAreaLBA, m.nextEmbrSize)
	}
	return sector.write(writer)
}


func newGpt(dr Drive) (*gptData, error) {
	if dr.NumPartTableEntries < 2 {
		return nil, fmt.Errorf("uselessly small number (%d) of GPT partitions specified",
			dr.NumPartTableEntries)
	}
	if dr.PartTableEntrySize < gptPartitionEncodingSize {
		return nil, fmt.Errorf("specified GPT partition-table-entry size (%d) too small",
			dr.PartTableEntrySize)
	}
	ptableSpace := dr.NumPartTableEntries * dr.PartTableEntrySize
	ptableSectors := (int(ptableSpace) + dr.SectorSize - 1) / dr.SectorSize
	numEntries := ptableSectors * dr.SectorSize / int(dr.PartTableEntrySize)
	return &gptData{make([]*Partition, numEntries), ptableSectors + 1, nil}, nil
}

func (g *gptData) sectorsRequired() int {
	return g.numSectors
}

func (g *gptData) addPartition(part *Partition) error {
	return g.partitions.addPartition(part.GptNumber, part, "GPT")
}

func (m *gptData) write(dr Drive, seg segment, writer driveWriter) error {
	if m.partitionTableImage == nil {
		entrySize := dr.PartTableEntrySize
		numEntries := len(m.partitions)
		ptbl := make([]byte, numEntries * int(entrySize))
		var entry XGPT_PartitionTableEntryBinarySector
		for partX, part := range m.partitions {
			if part == nil {
				continue
			}
			err := encodeGUID(entry.TypeGUID[:], partitionTypeData[part.Type].gptType)
			if err != nil {
				return err
			}
			err = encodeGUID(entry.UUID[:], part.UUID)
			if err != nil {
				return err
			}
			entry.StartLBA = uint64(part.Start)
			entry.EndLBA = uint64(part.End)
			entry.Attributes = uint64(part.Attributes)
			n16 := utf16.Encode([]rune(part.MenuName))
			for i := range entry.Name {
				if i < len(n16) {
					entry.Name[i] = n16[i]
				} else {
					entry.Name[i] = 0
				}
			}
			offset := partX * int(entrySize)
			_, err = binary.Encode(ptbl[offset:offset + int(entrySize)],
				binary.LittleEndian, entry)
			if err != nil {
				return fmt.Errorf("%s generating GPT partition table", err)
			}
		}
		m.partitionTableImage = ptbl
	}

	var partTblLBA int
	headerLBA := 1
	backupLBA := dr.NumSectors - 1
	if seg.startLBA == 1 {
		partTblLBA = 2
	} else {
		partTblLBA = dr.NumSectors - m.numSectors
		headerLBA, backupLBA = backupLBA, headerLBA
	}
	var data XGPT_HeaderBinarySector
	copy(data.Signature[:], []byte("EFI PART"))
	var whole, frac int
	for _, c := range dr.GptRevision {
		if c >= '0' && c <= '9' {
			frac = frac * 10 + int(c) - '0'
		} else if c == '.' {
			whole = frac
			frac = 0
		}
	}
	data.RevisionFrac = uint16(frac)
	data.RevisionWhole = uint16(whole)
	data.HeaderSize = uint32(dr.GptHeaderSize)
	data.HeaderLBA = uint64(headerLBA)
	data.BackupLBA = uint64(backupLBA)
	data.StartLBA = uint64(dr.DataStartLBA)
	data.EndLBA = uint64(dr.DataEndLBA)
	err := encodeGUID(data.GUID[:], dr.DiskGUID)
	if err != nil {
		return err
	}
	data.PartTblLBA = uint64(partTblLBA)
	data.NumPartTblEntries = uint32(dr.NumPartTableEntries)
	data.PartTblEntrySize = uint32(dr.PartTableEntrySize)
	data.PartTblCRC32 = crc32.ChecksumIEEE(m.partitionTableImage)
	header := make([]byte, dr.GptHeaderSize)
	_, err = binary.Encode(header, binary.LittleEndian, data)
	if err != nil {
		return fmt.Errorf("%s generating GPT header", err)
	}
	data.HeaderCRC32 = crc32.ChecksumIEEE(header)
	_, err = binary.Encode(header, binary.LittleEndian, data)
	if err != nil {
		return fmt.Errorf("%s generating GPT header", err)
	}
	if seg.startLBA == 1 {
		err := writer.writeSectors(header, 1)
		if err != nil {
			return fmt.Errorf("%s in writing GPT header", err)
		}
	}
	err = writer.write(m.partitionTableImage)
	if err != nil {
		return fmt.Errorf("%s in writing GPT table", err)
	}
	if seg.startLBA > 1 {
		err := writer.writeSectors(header, 1)
		if err != nil {
			return fmt.Errorf("%s in writing backup GPT header", err)
		}
	}
	return nil
}










type XMBR_BinarySector struct {
	_ [mbrPartitionTableOffset] byte
	Signature uint32
	Cpflag uint16
	PartTable [maxMbrPhysicalPartition] XMBR_PartitionEntry
	MBRSig uint16
}

type XMBR_PartitionEntry struct {
	Status byte
	StartCHS [3]byte
	Type byte
	EndCHS [3]byte
	LBA uint32
	NumSectors uint32
}

func newMbrBinarySector() *XMBR_BinarySector {
	return &XMBR_BinarySector{MBRSig: mbrBootSig}
}

func (mbs *XMBR_BinarySector) partition(dr Drive, partX int, pType PartitionType, boot bool,
		start, size int) {
	part := &mbs.PartTable[partX]
	if boot {
		part.Status = 0x80
	}
	chs := dr.lbaToCHS(start)
	part.StartCHS[0], part.StartCHS[1], part.StartCHS[0] = chs[0], chs[1], chs[2]
	part.Type = partitionTypeData[pType].mbrType
	chs = dr.lbaToCHS(start + size - 1)
	part.EndCHS[0], part.EndCHS[1], part.EndCHS[0] = chs[0], chs[1], chs[2]
	if start > maxMbrLBA {
		start = maxMbrLBA
	}
	part.LBA = uint32(start)
	if size > maxMbrLBA {
		size = maxMbrLBA
	}
	part.NumSectors = uint32(size)
}

func (mbs *XMBR_BinarySector) write(writer driveWriter) error {
	buffer := make([]byte, defaultSectorSize)
	n, err := binary.Encode(buffer, binary.LittleEndian, mbs)
	if err != nil {
		return fmt.Errorf("%s in generating MBR", err)
	}
	if n != defaultSectorSize {
		return fmt.Errorf("expected to generate %d MBR bytes; wrote %d",
			defaultSectorSize, n)
	}
	return writer.writeSectors(buffer, 1)
}






type XGPT_HeaderBinarySector struct {
	Signature [8]byte
	RevisionFrac uint16
	RevisionWhole uint16
	HeaderSize uint32
	HeaderCRC32 uint32
	_ [4]byte
	HeaderLBA uint64
	BackupLBA uint64
	StartLBA uint64
	EndLBA uint64
	GUID [16]byte
	PartTblLBA uint64
	NumPartTblEntries uint32
	PartTblEntrySize uint32
	PartTblCRC32 uint32
}


type XGPT_PartitionTableEntryBinarySector struct {
	TypeGUID [16]byte
	UUID [16]byte
	StartLBA uint64
	EndLBA uint64
	Attributes uint64
	Name [36]uint16
}








const GUIDLength = 36

func encodeGUID(binary []byte, value string) error {
	pos := 0
	if len(value) != GUIDLength {
		goto err
	}
	for _, target := range []int{
		3, 2, 1, 0, -1,
		5, 4, -1,
		7, 6, -1,
		8, 9, -1,
		10, 11, 12, 13, 14, 15,
	} {
		c := value[pos]
		pos++
		if target < 0 {
			if c != '-' {
				goto err
			}
		} else {
			var v byte
			if c < '0' {
				goto err
			}
			if c > '9' {
				c &= 0xFF & ^('A' ^ 'a')
				if c > 'F' || c < 'A' {
					goto err
				}
				c -= ('A' - '0') - 10
			}
			v = (c - '0') << 4
			if pos >= len(value) {
				goto err
			}
			c := value[pos]
			pos++
			if c < '0' {
				goto err
			}
			if c > '9' {
				c &= 0xFF & ^('A' ^ 'a')
				if c > 'F' || c < 'A' {
					goto err
				}
				c -= ('A' - '0') - 10
			}
			binary[target] = v | (c - '0')
		}
	}
	return nil

	err:
	return fmt.Errorf("%s: bad GUID format", value)
}

