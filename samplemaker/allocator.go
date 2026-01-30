// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker


import (
	"fmt"
	"errors"
)


type allocatorType struct {
	segments []segment
	freeEmbr, prevEmbr *embrData
	partType PartitionType
}


func newAllocator(startLBA, endLBA int) *allocatorType {
	return &allocatorType{
		segments: []segment{{startLBA: startLBA, endLBA: endLBA, segtype: st_free}},
	}
}


func newExtendedAllocator(startLBA, endLBA int, partType PartitionType) *allocatorType {
	allocator := newAllocator(startLBA, endLBA)
	allocator.partType = partType
	_, allocator.freeEmbr = allocator.insertEmbrSegment()
	return allocator
}


func (a *allocatorType) sectorsRequired() int {
	return 1 + a.segments[len(a.segments)-1].endLBA - a.segments[0].startLBA
}


func (a *allocatorType) endpoints() (int, int) {
	return a.segments[0].startLBA, a.segments[len(a.segments)-1].endLBA
}


func (a *allocatorType) write(dr Drive, outerseg segment, writer driveWriter) error {
	for _, seg := range a.segments {
		err := seg.write(dr, writer)
		if err != nil {
			return err
		}
	}
	return nil
}


func (a *allocatorType) positionPartition(startLBA, endLBA int,
		absoluteStart, absoluteEnd bool) (int, int, freeSpotType, error) {
	var free freeSpotType
	var foundStart, foundEnd int
	candidates := a.findFreeAreas(absoluteStart || absoluteEnd)
	if absoluteStart {
		candidates = freeSpotsAtLBA(candidates, startLBA)
	} else {
		candidates = freeSpotsSizeAtLeast(candidates, startLBA + 1)
	}
	for _, candidate := range candidates {
		freeStart, freeEnd := candidate.startLBA, candidate.endLBA
		foundStart, foundEnd = startLBA, endLBA
		if !absoluteStart {
			if startLBA < 0 {
				if freeEnd == 0 {
					goto unboundedError
				}
				foundStart = freeEnd + startLBA
			} else {
				foundStart = freeStart + startLBA
			}
		}
		if absoluteEnd {
			if freeEnd == 0 || freeStart <= endLBA && endLBA <= freeEnd {
				if foundStart > endLBA {
					goto startBeforeBeginningError
				}
				return foundStart, endLBA, candidate, nil
			}
		} else {
			if endLBA < 1 {
				if freeEnd == 0 {
					goto unboundedError
				}
				foundEnd = freeEnd + endLBA
			} else {
				foundEnd = freeStart + endLBA
			}
			if freeStart <= foundStart && (freeEnd == 0 || foundStart <= freeEnd) &&
					freeStart <= foundEnd &&
						(freeEnd == 0 || foundEnd <= freeEnd) {
				if foundStart > foundEnd {
					goto startBeforeBeginningError
				}
				return foundStart, foundEnd, candidate, nil
			}
		}
	}

	return 0, 0, free, errors.New("no space for partition")

	unboundedError:
	return 0, 0, free, errors.New("offset relative to unbound upper endpoint")

	startBeforeBeginningError:
	return 0, 0, free, errors.New("partition would have negative size")
}


func (a *allocatorType) addPartition(dr Drive, newPart segment, freeSpot freeSpotType) error {
	segX := freeSpot.segX
	additional := freeSpot.additional
	freeStart := freeSpot.startLBA
	freeEnd := freeSpot.endLBA
	sectorsBefore := newPart.startLBA - freeStart
	var sectorsAfter int
	if freeEnd != 0 {
		sectorsAfter = freeEnd - newPart.endLBA
	}
	if sectorsBefore < 0 || sectorsAfter < 0 {
		return fmt.Errorf("severe allocator error: sectors before=%d, after=%d",
			sectorsBefore, sectorsAfter)
	}
	padding := dr.paddingToAlignPartition(newPart.endLBA)
	if freeEnd != 0 {
		if sectorsAfter > padding {
			sectorsAfter -= padding
		} else {
			padding = sectorsAfter
			sectorsAfter = 0
		}
	}
	addition := make([]segment, 0, 4)
	if sectorsBefore > 0 {
		next := freeStart + sectorsBefore
		addition = append(addition,
			segment{startLBA: freeStart, endLBA: next - 1, segtype: st_free})
		freeStart = next
	}
	next := freeStart + newPart.sectorsRequired()
	addition = append(addition, newPart)
	freeStart = next
	if padding > 0 {
		next = freeStart + padding
		addition = append(addition,
			segment{startLBA: freeStart, endLBA: next - 1, segtype: st_pad})
		freeStart = next
	}
	if sectorsAfter > 0 {
		next = freeStart + sectorsAfter
		addition = append(addition,
			segment{startLBA: freeStart, endLBA: next - 1, segtype: st_free})
		freeStart = next
	}
	if freeEnd == 0 {
		addition = append(addition, segment{startLBA: freeStart, segtype: st_free})
	}
	// append() doesn't like two ellipsis operators; break operation in two
	addition = append(addition, a.segments[segX+1+additional:]...)
	a.segments = append(a.segments[:segX], addition...)
	prev := a.prevEmbr
	cur := a.freeEmbr
	if cur != nil {
		embrLBA, next := a.insertEmbrSegment()
		a.freeEmbr = next
		cur.dataPartition = newPart.partInfo
		cur.nextEmbrLBA = embrLBA
		if prev != nil {
			prev.nextEmbrSize = 1 + newPart.endLBA - prev.nextEmbrLBA
		}
	}
	a.prevEmbr = cur
	return nil
}


func (a *allocatorType) trimUnboundedAllocation() error {
	if a.segments[len(a.segments) - 1].endLBA == 0 {
		a.segments = a.segments[:len(a.segments) - 1]
	}
	if len(a.segments) == 0 {
		return errors.New("empty allocation area")
	}
	return nil
}


func (a *allocatorType) insertEmbrSegment() (int, *embrData) {
	for sX, seg := range a.segments {
		if seg.segtype == st_free || seg.segtype == st_pad {
			embr := &embrData{extendedPartition: a}
			embrSegment := segment{
				startLBA: seg.startLBA,
				endLBA: seg.startLBA,
				segtype: st_embr,
				data: embr}
			a.segments[sX].startLBA++
			if seg.endLBA == 0 || seg.startLBA < seg.endLBA {
				a.segments = append(a.segments[:sX+1], a.segments[sX:]...)
			}
			a.segments[sX] = embrSegment
			return seg.startLBA, embr
		}
	}
	return 0, nil
}


type freeSpotType struct {
	segX, additional, startLBA, endLBA int
}


func (a *allocatorType) findFreeAreas(includePadding bool) []freeSpotType {
	var freeSpots []freeSpotType
	startX := -1
	var lastFreeX, freeStart, freeEnd int
	for segX, segment := range a.segments {
		if segment.segtype == st_free || (includePadding && segment.segtype == st_pad) {
			if startX < 0 {
				freeStart = segment.startLBA
				startX = segX
			}
			freeEnd = segment.endLBA
			lastFreeX = segX
		} else if startX >= 0 {
			freeSpots = append(freeSpots,
				freeSpotType{startX, lastFreeX - startX, freeStart, freeEnd})
			startX = -1
		}
	}
	if startX >= 0 {
		freeSpots = append(freeSpots,
			freeSpotType{startX, lastFreeX - startX, freeStart, freeEnd})
	}
	return freeSpots
}


func freeSpotsAtLBA(candidates []freeSpotType, lba int) []freeSpotType {
	for cX, spot := range candidates {
		if spot.startLBA <= lba && (spot.endLBA == 0 || lba <= spot.endLBA) {
			return candidates[cX:cX+1]
		}
	}
	return nil
}


func freeSpotsSizeAtLeast(candidates []freeSpotType, minsize int) []freeSpotType {
	out := make([]freeSpotType, 0, len(candidates))
	for _, spot := range candidates {
		if spot.endLBA == 0 || 1 + spot.endLBA - spot.startLBA >= minsize {
			out = append(out, spot)
		}
	}
	return out
}

