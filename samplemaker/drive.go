// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker

import (
	"io"
	"fmt"
	"math"
	"errors"
)

const (
	normalSectorSize = 512
	bigSectorSize = 4096
	defaultSectorSize = normalSectorSize
	defaultSectorsPerTrack = 63
	defaultNumberOfHeads = 255
	maxCylinders = 1023
	maxMbrPhysicalPartition = 4
	maxMbrLBA = math.MaxUint32
	minPartitionSectors = 2
	gptPartitionEncodingSize = 128
)

const (
	DefaultPartUUID1 = "43138d8d-22e5-9c8d-8b71-4a77c149c682"
	DefaultPartUUID2 = "cea8538d-4b6e-8123-0242-c0fc744add24"
	DefaultPartUUID3 = "189f99b9-7625-4916-4984-f5e3fa6182e8"
	DefaultPartUUID4 = "373c7690-5710-3f1a-cd36-de4300690be3"
	DefaultPartUUID5 = "0e4fc0dc-1c0d-358b-f5d6-bc4c5399c8ad"
	DefaultPartUUID6 = "c6147878-a07a-f2d3-b19d-35a1d035d733"
	DefaultPartUUID7 = "fd6cb113-012d-4606-0fad-edd68be7bb41"
	DefaultPartUUID8 = "76aa9935-5528-e251-cb27-f507b4087ec0"
)

var defaultPartUUIDs []string = []string {
	DefaultPartUUID1, DefaultPartUUID2, DefaultPartUUID3, DefaultPartUUID4,
	DefaultPartUUID5, DefaultPartUUID6, DefaultPartUUID7, DefaultPartUUID8,
}



type outerSegmentList struct {segments []segment; nextSector int}
func (o *outerSegmentList) append(seg segment) {
	next := o.nextSector + seg.sectorsRequired()
	if seg.startLBA == 0 {
		seg.startLBA = o.nextSector
		seg.endLBA = next - 1
	}
	o.segments = append(o.segments, seg)
	o.nextSector = next
}

func (dr Drive) Prepare() (Drive, error) {
	var err error
	if dr.SectorSize != normalSectorSize && dr.SectorSize != bigSectorSize {
		return dr, fmt.Errorf("unexpected sector size %d", dr.SectorSize)
	}
	useCHS := dr.Heads > 0 && dr.SectorsPerTrack > 0
	if !useCHS {
		if dr.Heads == 0 {
			dr.Heads = defaultNumberOfHeads
		}
		if dr.SectorsPerTrack == 0 {
			dr.SectorsPerTrack = defaultSectorsPerTrack
		}
	}
	if dr.Heads > defaultNumberOfHeads || dr.SectorsPerTrack > defaultSectorsPerTrack {
		return dr, fmt.Errorf("geometry of Heads=%d, Sectors per track=%d out of bounds",
			dr.Heads, dr.SectorsPerTrack)
	}
	dr.partAlignSectors = dr.computePartAlignSector()

	var outerSegments outerSegmentList
	var sectorsReserveAtEnd int
	mbr := newMbr()
	outerSegments.append(newMbrSegment(mbr))
	var gpt *gptData
	if dr.UseGPT {
		gpt, err = newGpt(dr)
		if err != nil {
			return dr, err
		}
		outerSegments.append(newGptSegment(gpt))
		sectorsReserveAtEnd += gpt.sectorsRequired()
	}
	minimalStartSector := outerSegments.nextSector
	var padding int
	if dr.DataStartLBA != 0 {
		if dr.DataStartLBA < minimalStartSector {
			return dr, fmt.Errorf("GPT-specified start sector %d less than required %d",
				minimalStartSector, outerSegments.nextSector)
		}
		padding = dr.DataStartLBA - minimalStartSector
	} else if useCHS {
		cylinderSize := dr.Heads * dr.SectorsPerTrack
		padding = (cylinderSize - minimalStartSector % cylinderSize) - 1
	} else if dr.PartitionAlignment != PtaNone {
		padding = dr.paddingToAlignPartition(minimalStartSector) + 1
	}
	if padding > 0 {
		pad := newPadSegmentBySize(minimalStartSector, padding)
		outerSegments.append(pad)
		minimalStartSector = outerSegments.nextSector
	}
	dr.DataStartLBA = minimalStartSector

	if dr.NumSectors != 0 || dr.DataEndLBA != 0 {
		if dr.NumSectors != 0 {
			needEndLBA := dr.NumSectors - (sectorsReserveAtEnd + 1)
			if dr.DataEndLBA == 0 {
				dr.DataEndLBA = needEndLBA
			} else if dr.DataEndLBA != needEndLBA {
				return dr, fmt.Errorf(
					"NumSectors=%d with reserved sectors at end %d requires" +
					" DataEndLBA=%d", dr.NumSectors, sectorsReserveAtEnd,
					needEndLBA)
			}
		} else {
			dr.NumSectors = dr.DataEndLBA + sectorsReserveAtEnd + 1
		}
		if dr.DataEndLBA != 0 && dr.DataEndLBA < dr.DataStartLBA {
			return dr, fmt.Errorf("data area on disk would have negative size")
		}
	}

	dataArea := newDataAreaMasterSegment(minimalStartSector, dr.DataEndLBA)
	// defer adding data area to outer segments until partitions are all sized
	mainAllocator := dataArea.data.(*allocatorType)
	var extendedAllocator, currentAllocator *allocatorType
	allowableMbrLogicalPartitionNumber := maxMbrPhysicalPartition + 1

	for partX, part := range dr.Partitions {
		if part.MbrNumber < 1 && part.GptNumber < 1 {
			return dr, partError(partX, "no partition number set")
		}
		if part.MbrNumber > maxMbrPhysicalPartition {
			if partitionTypeData[part.Type].cannotBeLogical {
				return dr, partError(partX,
					"%s cannot reside in an extended partition",
					partitionTypeData[part.Type].desc)
			}
			if part.MbrNumber != allowableMbrLogicalPartitionNumber {
				return dr, partError(partX, "must have logical partition number %d",
					allowableMbrLogicalPartitionNumber)
			}
			allowableMbrLogicalPartitionNumber++
			if extendedAllocator == nil {
				return dr, partError(partX,
					"declared in absence of an extended partition")
			}
			currentAllocator = extendedAllocator
		} else {
			currentAllocator = mainAllocator
		}

		startLBA, endLBA := part.Start, part.End
		var minimumSize int
		absoluteStart, absoluteEnd := true, true
		if part.startIsAbsolute {
			startLBA, err = dr.fixDriveAbsoluteOffset(startLBA, 0)
			if err != nil {
				return dr, partError(partX, err)
			}
		} else if part.startRelativeToArea {
			startLBA, err = fixAreaOffset(currentAllocator, startLBA, 0)
			if err != nil {
				return dr, partError(partX, err)
			}
		} else {
			absoluteStart = false
			minimumSize = startLBA
			if minimumSize < 0 {
				minimumSize = - minimumSize
			}
		}

		if part.endIsSize {
			if endLBA < 0 {
				return dr, partError(partX, "negative size specified")
			}
			endLBA += startLBA - 1
			absoluteEnd = absoluteStart
		} else if part.endIsAbsolute {
			endLBA, err = dr.fixDriveAbsoluteOffset(endLBA, 1)
			if err != nil {
				return dr, partError(partX, err)
			}
		} else if part.endRelativeToArea {
			endLBA, err = fixAreaOffset(currentAllocator, endLBA, 1)
			if err != nil {
				return dr, partError(partX, err)
			}
		} else {
			absoluteEnd = false
		}

		isShadow := partitionTypeData[part.Type].isShadow
		if isShadow {
			if !absoluteStart {
				startLBA = 1
			}
			if !absoluteEnd {
				if dr.NumSectors == 0 {
					endLBA = maxMbrLBA
				} else {
					endLBA = dr.NumSectors - 1
				}
			}
			newPartitionSegment(startLBA, endLBA, part)
		} else {
			start, end, freeSpot, err := currentAllocator.positionPartition(
				startLBA, endLBA, absoluteStart, absoluteEnd)
			if err != nil {
				return dr, partError(partX, err)
			}
			startLBA, endLBA = start, end
			partSeg := newPartitionSegment(startLBA, endLBA, part)
			if partSeg.segtype == st_extended {
				if extendedAllocator != nil {
					return dr, partError(partX, "multiple extended partitions")
				}
				extendedAllocator = newExtendedAllocator(startLBA, endLBA,
					part.Type)
				partSeg.data = extendedAllocator
			}
			err = currentAllocator.addPartition(dr, partSeg, freeSpot)
			if err != nil {
				return dr, partError(partX, err)
			}
		}
		part.Start = startLBA
		part.End = endLBA
		if part.MbrNumber > 0 {
			if err := mbr.addPartition(part); err != nil {
				return dr, partError(partX, err)
			}
		}
		if part.GptNumber > 0 {
			if len(part.UUID) == 0 {
				part.UUID = defaultPartUUIDs[part.GptNumber-1]
			}
			if err := gpt.addPartition(part); err != nil {
				return dr, partError(partX, err)
			}
		}
	}
	if extendedAllocator != nil {
		err := extendedAllocator.trimUnboundedAllocation()
		if err != nil {
			return dr, err
		}
	}
	err = mainAllocator.trimUnboundedAllocation()
	if err != nil {
		return dr, err
	}
	_, dataArea.endLBA = mainAllocator.endpoints()
	outerSegments.append(dataArea)
	if dr.UseGPT {
		outerSegments.append(newGptSegment(gpt))
	}
	dr.segments = outerSegments.segments
	if dr.NumSectors == 0 {
		dr.NumSectors = outerSegments.nextSector
		dr.DataEndLBA = dr.NumSectors - (sectorsReserveAtEnd + 1)
	}
	return dr, nil
}





func (dr Drive) fixDriveAbsoluteOffset(lba, lessThan int) (int, error) {
	if lba < lessThan {
		if dr.NumSectors == 0 {
			return 0, errors.New("offset from end depends on end of unbound drive")
		}
		lba = (dr.NumSectors - 1) + lba
		if lba < 1 {
			return 0, errors.New("offset from end exceeds drive size")
		}
	}
	return lba, nil
}


func fixAreaOffset(allocator *allocatorType, lba, lessThan int) (int, error) {
	startLBA, endLBA := allocator.endpoints()
	if lba < lessThan {
		if endLBA == 0 {
			return 0, errors.New("offset from area end depends on unbound area")
		}
		lba = endLBA + lba
		if lba < 1 {
			return 0, errors.New("offset from end of area goes past beginning")
		}
	} else {
		lba = startLBA + lba
	}
	return lba, nil
}


func partError(partX int, msg any, args ...any) error {
	prefix := fmt.Sprintf("partition %d: ", partX)
	switch v := msg.(type) {
	case string:
		return fmt.Errorf(prefix + v, args...)
	case error:
		return errors.New(prefix + v.Error())
	}
	return errors.New(prefix)
}


func (dr Drive) computePartAlignSector() int {
	align := 1
	switch dr.PartitionAlignment {
	case PtaCylinder:
		align = dr.Heads * dr.SectorsPerTrack
	case PtaTrack:
		align = dr.SectorsPerTrack
	case Pta1MB:
		align = 1024 * 1024 / dr.SectorSize
	case Pta64K:
		align = 64 * 1024 / dr.SectorSize
	case Pta4K:
		align = 4 * 1024 / dr.SectorSize
	}
	return align
}


func (dr Drive) paddingToAlignPartition(startSector int) int {
	return (dr.partAlignSectors - startSector % dr.partAlignSectors) - 1
}


func (dr Drive) lbaToCHS(lba int) [3]byte {
	var out [3]byte
	if dr.Heads != 0 && dr.SectorsPerTrack != 0 {
		tracks := lba / dr.SectorsPerTrack
		sector := lba - (tracks * dr.SectorsPerTrack)
		cylinder := tracks / dr.Heads
		head := tracks - (cylinder * dr.Heads)
		if sector > defaultSectorsPerTrack {
			sector = defaultSectorsPerTrack
		}
		if head > defaultNumberOfHeads {
			head = defaultNumberOfHeads
		}
		if cylinder > maxCylinders {
			cylinder = maxCylinders
		}
		out[0] = byte(head)
		out[1] = byte((cylinder >> 8) | (sector & 0x3F))
		out[2] = byte(cylinder & 0xFF)
	}
	return out
}


func (dr Drive) Write(w io.Writer) error {
	writer := newDriveWriter(w, dr.SectorSize)
	for _, seg := range dr.segments {
		err := seg.write(dr, writer)
		if err != nil {
			return err
		}
	}
	return nil
}


func (dr Drive) makePartitionStamper(part *Partition) sectorStamper {
	numSectors := 1 + part.End - part.Start
	numlen := len(fmt.Sprintf("%d", numSectors))
	fmtstring := fmt.Sprintf("[sector %%%dd of %d] (sector size %d)", numlen, numSectors,
		dr.SectorSize)
	return func (snum int, buf []byte) {
		fmt.Appendf(buf[:0], fmtstring, snum)
	}
}

