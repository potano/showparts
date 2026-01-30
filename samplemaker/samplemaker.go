// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker



type Drive struct {
	SectorSize int
	NumSectors int
	MbrCopyProtected bool
	UseGPT bool
	PartitionAlignment PartAlignType
	MbrSignature uint32
	Heads, SectorsPerTrack int
	GptRevision string
	GptHeaderSize int
	DataStartLBA, DataEndLBA int
	DiskGUID string
	NumPartTableEntries uint32
	PartTableEntrySize uint32
	Partitions []*Partition
	partAlignSectors int
	segments []segment
}





type Partition struct {
	MbrNumber, GptNumber int
	partX int
	Start int
	End int
	startIsAbsolute, endIsAbsolute, startRelativeToArea, endRelativeToArea, endIsSize bool
	Type PartitionType
	UUID string
	Attributes PartitionAttributes
	MenuName string
}

type PartAlignType int
const (
	PtaNone PartAlignType = iota
	PtaCylinder
	PtaTrack
	Pta1MB
	Pta64K
	Pta4K
)

type PartitionType int
// Enumeration constants for PartitionType are generated automatically;
// see partition.go

type PartitionAttributes uint64
const (
	Patt_required  = 1 <<  0
	Patt_nonMenu   = 1 <<  1
	Patt_boot      = 1 <<  2
	Patt_MS_ro     = 1 << 60
	Patt_MS_shadow = 1 << 61
	Patt_MS_hidden = 1 << 62
	Patt_MS_nomnt  = 1 << 63
)

func (p *Partition) sectorsRequired() int {
	return 1 + p.End - p.Start
}

const (
	DefaultMbrSignature = 0x12345678
	DefaultGptRevision = "1.0"
	DefaultDiskGUID = "12345678-1234-1234-1234-123456789ABC"
)

func NewMbrDrive() Drive {
	return Drive{
		SectorSize: defaultSectorSize,
		MbrSignature: DefaultMbrSignature,
		GptRevision: DefaultGptRevision,
		GptHeaderSize: 92,
		DiskGUID: DefaultDiskGUID,
		NumPartTableEntries: 128,
		PartTableEntrySize: 128,
	}
}

func NewGptDrive() Drive {
	dr := NewMbrDrive()
	dr.UseGPT = true
	return dr
}

func (dr Drive) SectorSize512() Drive {
	return dr.adjustSectorSize(normalSectorSize)
}

func (dr Drive) SectorSize4K() Drive {
	return dr.adjustSectorSize(bigSectorSize)
}

func (dr Drive) adjustSectorSize(newSS int) Drive {
	if dr.SectorSize != 0 && dr.NumSectors != 0 {
		dr.NumSectors = (dr.NumSectors * dr.SectorSize) / newSS
	}
	for _, part := range dr.Partitions {
		if part.End != 0 && part.endIsSize {
			sz := (part.End * dr.SectorSize) / newSS
			if sz > 0 {
				part.End = sz
			}
		}
	}
	dr.SectorSize = newSS
	return dr
}

func (dr Drive) Sectors(secCount int) Drive {
	if len(dr.Partitions) > 0 {
		dr.Partitions[len(dr.Partitions)-1].End = secCount
		dr.Partitions[len(dr.Partitions)-1].endIsSize = true
	} else {
		dr.NumSectors = secCount
	}
	return dr
}

func (dr Drive) SizeKB(kb int) Drive {
	return dr.Sectors(kb * 1024 / dr.SectorSize)
}

func (dr Drive) SizeMB(mb int) Drive {
	return dr.Sectors(mb * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) SizeGB(gb int) Drive {
	return dr.Sectors(gb * 1024 * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) SizeCHS(cyl, heads, spt int) Drive {
	dr.Heads = heads
	dr.SectorsPerTrack = spt
	dr.NumSectors = dr.SectorSize * spt * cyl * heads
	return dr
}

func (dr Drive) CopyProtected() Drive {
	dr.MbrCopyProtected = true
	return dr
}

func (dr Drive) AlignCylinder() Drive {
	dr.PartitionAlignment = PtaCylinder
	return dr
}

func (dr Drive) AlignTrack() Drive {
	dr.PartitionAlignment = PtaTrack
	return dr
}

func (dr Drive) Align1MB() Drive {
	dr.PartitionAlignment = Pta1MB
	return dr
}

func (dr Drive) Align64KB() Drive {
	dr.PartitionAlignment = Pta64K
	return dr
}

func (dr Drive) Align4KB() Drive {
	dr.PartitionAlignment = Pta4K
	return dr
}

func (dr Drive) Signature(sig uint32) Drive {
	dr.MbrSignature = sig
	return dr
}

func (dr Drive) Geometry(heads, spt int) Drive {
	dr.Heads = heads
	dr.SectorsPerTrack = spt
	return dr
}

func (dr Drive) GptHeaderParams(revision string, headerSize int,
		partTableEntries, partTableEntrySize int) Drive {
	if len(revision) > 0 {
		dr.GptRevision = revision
	}
	if headerSize > 0 {
		dr.GptHeaderSize = headerSize
	}
	if partTableEntries > 0 {
		dr.NumPartTableEntries = uint32(partTableEntries)
	}
	if partTableEntrySize > 0 {
		dr.PartTableEntrySize = uint32(partTableEntrySize)
	}
	return dr
}

func (dr Drive) GUID(guid string) Drive {
	if part := dr.lastPartition(); part != nil {
		part.UUID = guid
	} else {
		dr.DiskGUID = guid
	}
	return dr
}

func (dr Drive) StartLBA(lba int) Drive {
	dr.DataStartLBA = lba
	return dr
}

func (dr Drive) EndLBA(lba int) Drive {
	dr.DataEndLBA = lba
	return dr
}


func (dr Drive) Partition(pt PartitionType) Drive {
	dr.Partitions = append(dr.Partitions, &Partition{Type: pt, partX: len(dr.Partitions)})
	return dr
}

func (dr Drive) MBR(n int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.MbrNumber = n
	}
	return dr
}

func (dr Drive) GPT(n int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.GptNumber = n
	}
	return dr
}

func (dr Drive) StartNext() Drive {
	return dr
}

func (dr Drive) StartGap(numSectors int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.Start = numSectors
	}
	return dr
}

func (dr Drive) StartGapKB(kb int) Drive {
	return dr.StartGap(kb * 1024 / dr.SectorSize)
}

func (dr Drive) StartGapMB(mb int) Drive {
	return dr.StartGap(mb * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) StartGapGB(gb int) Drive {
	return dr.StartGap(gb * 1024 * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) StartInArea(numSectors int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.Start = numSectors
		part.startRelativeToArea = true
	}
	return dr
}

func (dr Drive) StartAbsolute(sector int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.Start = sector
		part.startIsAbsolute = true
	}
	return dr
}

func (dr Drive) StartAbsoluteKB(kb int) Drive {
	return dr.StartAbsolute(kb * 1024 / dr.SectorSize)
}

func (dr Drive) StartAbsoluteMB(mb int) Drive {
	return dr.StartAbsolute(mb * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) StartAbsoluteGB(gb int) Drive {
	return dr.StartAbsolute(gb * 1024 * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) EndFill() Drive {
	return dr
}

func (dr Drive) EndGap(numSectors int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.End = numSectors
	}
	return dr
}

func (dr Drive) EndGapKB(kb int) Drive {
	return dr.EndGap(kb * 1024 / dr.SectorSize)
}

func (dr Drive) EndGapMB(mb int) Drive {
	return dr.EndGap(mb * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) EndGapGB(gb int) Drive {
	return dr.EndGap(gb * 1024 * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) EndInArea(numSectors int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.End = numSectors
		part.endRelativeToArea = true
	}
	return dr
}

func (dr Drive) EndAbsolute(sector int) Drive {
	if part := dr.lastPartition(); part != nil {
		part.End = sector
		part.endIsAbsolute = true
	}
	return dr
}

func (dr Drive) EndAbsoluteKB(kb int) Drive {
	return dr.EndAbsolute(kb * 1024 / dr.SectorSize)
}

func (dr Drive) EndAbsoluteMB(mb int) Drive {
	return dr.EndAbsolute(mb * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) EndAbsoluteGB(gb int) Drive {
	return dr.EndAbsolute(gb * 1024 * 1024 * 1024 / dr.SectorSize)
}

func (dr Drive) Required() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_required
	}
	return dr
}

func (dr Drive) NonMenu() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_nonMenu
	}
	return dr
}

func (dr Drive) Bootable() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_boot
	}
	return dr
}

func (dr Drive) MS_ReadOnly() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_MS_ro
	}
	return dr
}

func (dr Drive) MS_Shadow() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_MS_shadow
	}
	return dr
}

func (dr Drive) MS_Hidden() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_MS_hidden
	}
	return dr
}

func (dr Drive) NoMount() Drive {
	if part := dr.lastPartition(); part != nil {
		part.Attributes |= Patt_MS_nomnt
	}
	return dr
}

func (dr Drive) Name(name string) Drive {
	if part := dr.lastPartition(); part != nil {
		part.MenuName = name
	}
	return dr
}




func (dr Drive) lastPartition() *Partition {
	if len(dr.Partitions) > 0 {
		return dr.Partitions[len(dr.Partitions) - 1]
	}
	return nil
}

