// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker


type segmentType int
const (
	st_mbr segmentType = iota	// Master Boot Record
	st_gpt				// GUID Partition Table with header
	st_dataArea			// area for allocating partitions
	st_pad				// padding between partitions
	st_free				// free areas for allocating partitions
	st_partition			// normal data partition
	st_shadow			// shadow partition (for protective MBR's)
	st_extended			// extended partition
	st_embr				// extended MBR
)


type segment struct {
	startLBA, endLBA int
	segtype segmentType
	partInfo *Partition
	data segmentDataType
}


type segmentDataType interface {
	sectorsRequired() int
	write(Drive, segment, driveWriter) error
}



func (s segment) sectorsRequired() int {
	if s.data != nil {
		return s.data.sectorsRequired()
	}
	return 1 + s.endLBA - s.startLBA
}


func (s segment) write(dr Drive, writer driveWriter) error {
	if s.data != nil {
		return s.data.write(dr, s, writer)
	}
	if s.partInfo != nil {
		return s.partInfo.write(dr, s, writer)
	}
	return writer.writeSectors(nil, 1 + s.endLBA - s.startLBA)
}







func newMbrSegment(mbr *mbrData) segment {
	return segment{segtype: st_mbr, data: mbr}
}






func newGptSegment(gpt *gptData) segment {
	return segment{segtype: st_gpt, data: gpt}
}









func newDataAreaMasterSegment(startLBA, endLBA int) segment {
	return segment{
		startLBA: startLBA,
		endLBA: endLBA,
		segtype: st_dataArea,
		data: newAllocator(startLBA, endLBA),
	}
}








func newPadSegment(startLBA, endLBA int) segment {
	return segment{
		startLBA: startLBA,
		endLBA: endLBA,
		segtype: st_free,
	}
}

func newPadSegmentBySize(startLBA, size int) segment {
	return segment{
		startLBA: startLBA,
		endLBA: startLBA + size - 1,
		segtype: st_free,
	}
}







func newFreeSegmentBySize(startLBA, size int) segment {
	return segment{
		startLBA: startLBA,
		endLBA: startLBA + size - 1,
		segtype: st_free,
	}
}






func newPartitionSegment(startLBA, endLBA int, part *Partition) segment {
	return segment{
		startLBA: startLBA,
		endLBA: endLBA,
		segtype: partitionSegmentType(part.Type),
		partInfo: part,
	}
}

func partitionSegmentType(ptype PartitionType) segmentType {
	data := partitionTypeData[ptype]
	if data.isExtended {
		return st_extended
	} else if data.isShadow {
		return st_shadow
	}
	return st_partition
}


func (part *Partition) write(dr Drive, seg segment, writer driveWriter) error {
	stamper := dr.makePartitionStamper(part)
	return writer.writeStampedSectors(stamper, 1 + part.End - part.Start)
}

