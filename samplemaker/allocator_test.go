// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker

import (
	"fmt"
	"testing"
)

type testproxy interface {
	Error(...any)
	Errorf(string, ...any)
}

type subtesting struct {
	t *testing.T
	callback func (string) string
}
func (st subtesting) Error(args ...any) {
	for _, arg := range args {
		st.t.Helper()
		var msg string
		if e, is := arg.(error); is {
			msg = e.Error()
		} else if s, is := arg.(string); is {
			msg = s
		}
		st.t.Error(st.callback(msg))
	}
}
func (st subtesting) Errorf(msg string, parms ...any) {
	st.t.Helper()
	st.t.Error(st.callback(fmt.Sprintf(msg, parms...)))
}
func (st subtesting) Helper() {}


func testWalkAllocator(t testproxy, a *allocatorType, segments []segment) (int, int) {
	if tp, is := t.(subtesting); is {
		tp.t.Helper()
	}
	if len(a.segments) == 0 {
		t.Errorf("allocator has no segments")
	}
	if segments != nil && len(segments) != len(a.segments) {
		t.Errorf("expected allocation to have %d segments; %d found", len(segments),
			len(a.segments))
		segments = nil
	}
	startLBA := a.segments[0].startLBA
	endLBA := startLBA - 1
	for i, seg := range a.segments {
		if seg.startLBA != endLBA + 1 {
			t.Errorf("allocator segment %d: expected startLBA %d, got %d", i,
				endLBA + 1, seg.startLBA)
		}
		size := seg.sectorsRequired()
		if segments != nil {
			want := segments[i]
			if seg.startLBA != want.startLBA && want.startLBA != endLBA + 1 {
				t.Errorf("allocator segment %d: want start %d, have %d", i,
					want.startLBA, seg.startLBA)
			}
			if seg.segtype != want.segtype {
				t.Errorf("allocator segment %d: want segtype %d, have %d", i,
					want.segtype, seg.segtype)
			}
			if seg.endLBA != want.endLBA && want.endLBA != endLBA + size {
				t.Errorf("allocator segment %d: want end %d, have %d", i,
					want.endLBA, seg.endLBA)
			}
		}
		endLBA += size
		if seg.endLBA != endLBA {
			t.Errorf("allocator segment %d: expected endLBA %d, got %d", i,
				endLBA, seg.endLBA)
		}
	}
	return startLBA, endLBA
}


func testFreeSpots(t *testing.T, want, got []freeSpotType) {
	if len(want) != len(got) {
		t.Errorf("wanted %d free spots; found %d", len(want), len(got))
	}
	for i, w := range want {
		if i >= len(got) {
			return
		}
		g := got[i]
		if g.segX != w.segX {
			t.Errorf("segment %d: wanted segX=%d, got %d", i, w.segX, g.segX)
		}
		if g.additional != w.additional {
			t.Errorf("segment %d: wanted additional=%d, got %d", i, w.additional,
				g.additional)
		}
		if g.startLBA != w.startLBA {
			t.Errorf("segment %d: wanted startLBA=%d, got %d", i, w.startLBA,
				g.startLBA)
		}
		if g.endLBA != w.endLBA {
			t.Errorf("segment %d: wanted endLBA=%d, got %d", i, w.endLBA, g.endLBA)
		}
	}
}


func testWalkEmbrChain(t testproxy, a *allocatorType, embrs []embrData) {
	if tp, is := t.(subtesting); is {
		tp.t.Helper()
	}
	chainPos := 0
	cur := a.segments[0]
	for {
		if chainPos >= len(embrs) {
			t.Errorf("have EMBR-chain position %d, but there are only %d expected",
				chainPos, len(embrs))
		}
		if cur.segtype != st_embr {
			t.Errorf("segment %d in chain is not an EMBR segment", chainPos)
		}
		var embr embrData
		if e, is := cur.data.(*embrData); !is {
			t.Errorf("segment %d in chain does not hold EMBR data", chainPos)
		} else {
			embr = *e
		}
		wantEmbr := embrs[chainPos]
		if embr.dataPartition != wantEmbr.dataPartition {
			var pStart, pEnd int
			if embr.dataPartition != nil {
				part := embr.dataPartition
				pStart, pEnd = part.Start, part.End
			}
			if wantEmbr.dataPartition == nil {
				t.Errorf("segment %d in chain expected to have no data; " +
					"got [%d, %d]", chainPos, pStart, pEnd)
			} else {
				part := wantEmbr.dataPartition
				wStart, wEnd := part.Start, part.End
				t.Errorf("segment %d in chain expected to point to [%d-%d], " +
					"not [%d, %d]", chainPos, wStart, wEnd, pStart, pEnd)
			}
		}
		if embr.nextEmbrLBA != wantEmbr.nextEmbrLBA {
			t.Errorf("segment %d in chain wanted next LBA %d, got %d",
				chainPos, wantEmbr.nextEmbrLBA, embr.nextEmbrLBA)
		}
		if embr.nextEmbrSize != wantEmbr.nextEmbrSize {
			t.Errorf("segment %d in chain wanted extended-partition size %d, got %d",
				chainPos, wantEmbr.nextEmbrSize, embr.nextEmbrSize)
		}
		if embr.dataPartition == nil {
			// Illegal: pointer to next EMBR w/o pointer to current data partition
			if embr.nextEmbrLBA != 0 {
				t.Errorf("segment %d in chain expected to be end", chainPos)
			}
			break
		} else if embr.nextEmbrLBA == 0 {
			// Normal to end chain with pointer to data but no more EMBR's in chain
			break
		}
		found := false
		for _, seg := range a.segments {
			if seg.startLBA == embr.nextEmbrLBA {
				cur = seg
				chainPos++
				found = true
				break
			}
		}
		if !found {
			t.Errorf("unresolved next LBA %d in segment %d in chain", embr.nextEmbrLBA,
				chainPos)
		}
	}
	if chainPos != len(embrs) - 1 {
		t.Errorf("expected %d segments in chain; found %d", len(embrs), chainPos + 1)
	}
}



var segtypeDescs []string = []string{"st_mbr", "st_gpt", "st_dataArea", "st_pad", "st_free",
	"st_partition", "st_shadow", "st_extended", "st_embr"}
func printSegments(segments []segment) {
	for i, s := range segments {
		fmt.Printf("  %d: {startLBA=%d, endLBA=%d, segtype=%s (%d)\n", i, s.startLBA,
			s.endLBA, segtypeDescs[s.segtype], s.segtype)
	}
}



func quickpart() *Partition {
	return &Partition{}
}

func (part *Partition) abs(lba int) *Partition {
	if part.startRelativeToArea {
		part.End = lba
		part.endIsAbsolute = true
	} else {
		part.Start = lba
		part.startIsAbsolute = true
		part.startRelativeToArea = true
	}
	return part
}

func (part *Partition) rel(offset int) *Partition {
	if part.startRelativeToArea {
		part.End = offset
		part.endIsAbsolute = false
	} else {
		part.Start = offset
		part.startIsAbsolute = false
		part.startRelativeToArea = true
	}
	return part
}



func Test_newAllocator(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	start, stop := testWalkAllocator(t, alloc, nil)
	if start != startLBA {
		t.Errorf("expected starting LBA %d, got %d", startLBA, start)
	}
	if stop != endLBA {
		t.Errorf("expected ending LBA %d, got %d", endLBA, stop)
	}
}


func Test_newAllocatorFindFreeSpace(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	wantSegments := []segment{{startLBA: 15, endLBA: 100, segtype: st_free}}
	testWalkAllocator(t, alloc, wantSegments)
	freeSpots := alloc.findFreeAreas(false)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 100}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFindSectorsRequired(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	want := 86
	got := alloc.sectorsRequired()
	if got != want {
		t.Errorf("expected sectorsRequired()==%d, got %d", want, got)
	}
}


func Test_newAllocatorEndpoints(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	wantStartLBA := 15
	wantEndLBA := 100
	startLBA, endLBA = alloc.endpoints()
	if startLBA != wantStartLBA {
		t.Errorf("expected startLBA %d, got %d", wantStartLBA, startLBA)
	}
	if endLBA != wantEndLBA {
		t.Errorf("expected endLBA %d, got %d", wantEndLBA, endLBA)
	}
}


func Test_newAllocatorFreeSpotAtLBA(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsAtLBA(freeSpots, 20)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 100}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFreeSpotAtLBANotFoundLow(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsAtLBA(freeSpots, 10)
	wantFreeSpots := []freeSpotType{}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFreeSpotAtLBANotFoundHigh(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsAtLBA(freeSpots, 101)
	wantFreeSpots := []freeSpotType{}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFreeSpotAtLBA_unbound(t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsAtLBA(freeSpots, 20)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 0}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFreeSpotSizeAtLeast(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsSizeAtLeast(freeSpots, 50)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 100}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFreeSpotSizeAtLeastUnboundEnd(t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsSizeAtLeast(freeSpots, 50)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 0}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorFreeSpotSizeTooBig(t *testing.T) {
	startLBA := 15
	endLBA := 100
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsSizeAtLeast(freeSpots, 87)
	wantFreeSpots := []freeSpotType{}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newNewAllocatorUnbounded (t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	start, stop := testWalkAllocator(t, alloc, nil)
	if start != startLBA {
		t.Errorf("expected starting LBA %d, got %d", startLBA, start)
	}
	if stop != endLBA {
		t.Errorf("expected ending LBA %d, got %d", endLBA, stop)
	}
}


func Test_newAllocatorUnboundedFindFreeSpace(t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	wantSegments := []segment{{startLBA: 15, endLBA: 0, segtype: st_free}}
	testWalkAllocator(t, alloc, wantSegments)
	freeSpots := alloc.findFreeAreas(false)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 0}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorUnboundedFindSectorsRequired(t *testing.T) {
	// Typically, client code would trim unbounded segments before using sectorsRequired
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	want := -14
	got := alloc.sectorsRequired()
	if got != want {
		t.Errorf("expected sectorsRequired()==%d, got %d", want, got)
	}
}


func Test_newAllocatorUnboundedEndpoints(t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	wantStartLBA := 15
	wantEndLBA := 0
	startLBA, endLBA = alloc.endpoints()
	if startLBA != wantStartLBA {
		t.Errorf("expected startLBA %d, got %d", wantStartLBA, startLBA)
	}
	if endLBA != wantEndLBA {
		t.Errorf("expected endLBA %d, got %d", wantEndLBA, endLBA)
	}
}


func Test_newAllocatorUnboundedFreeSpotAtLBA(t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsAtLBA(freeSpots, 20)
	wantFreeSpots := []freeSpotType{{segX: 0, additional: 0, startLBA: 15, endLBA: 0}}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


func Test_newAllocatorUnboundedFreeSpotAtLBANotFoundLow(t *testing.T) {
	startLBA := 15
	endLBA := 0
	alloc := newAllocator(startLBA, endLBA)
	freeSpots := alloc.findFreeAreas(false)
	freeSpots = freeSpotsAtLBA(freeSpots, 10)
	wantFreeSpots := []freeSpotType{}
	testFreeSpots(t, wantFreeSpots, freeSpots)
}


// Note: Test_newAllocatorUnboundedFreeSpotAtLBANotFoundHigh(t *testing.T) {




func Test_positionPartitionBoundAllocator(t *testing.T) {
	startLBA := 15
	endLBA := 100
	for i, test := range []struct {
		pSt int; pStAbs bool	// partition start offset w/ offset-is-absolute flag
		pEn int; pEnAbs bool	// partition end offset w/ offset-is-absolute flag
		startLBA, endLBA int	// expected partition endpoints
		freeSpots []freeSpotType// free spots found
		errmsg string		// error message
	} {
		{ // both endpoints absolute LBA's
			15, true,	// start sector of partition: absolute sector 15
			75, true,	// end sector of partition: absolute sector 75
			15, 75,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // both endpoints absolute LBA's; out of bounds to the left
			10, true,	// start sector of partition: absolute sector 10
			75, true,	// end sector of partition: absolute sector 75
			0, 0,
			[]freeSpotType{{0, 0, 15, 100}},
			"no space for partition",
		},
		{ // both endpoints absolute LBA's; out of bounds to the right
			15, true,	// start sector of partition: absolute sector 15
			101, true,	// end sector of partition: absolute sector 101
			0, 0,
			[]freeSpotType{{0, 0, 15, 100}},
			"no space for partition",
		},
		{ // both endpoints absolute LBA's, but reversed
			75, true,	// start sector of partition: absolute sector 75
			15, true,	// end sector of partition: absolute sector 15
			15, 75,
			[]freeSpotType{{0, 0, 15, 100}},
			"partition would have negative size",
		},
		{ // starting endpoint absolute, end relative to start of free area
			15, true,	// start sector of partition: absolute sector 15
			40, false,	// end sector of partition: 40 sectors from free-area start
			15, 55,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint absolute, end relative to end of free area
			15, true,	// start sector of partition: absolute sector 15
			-30, false,	// end sector of partition: 30 sectors from free-area end
			15, 70,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint absolute, end at end of free area
			15, true,	// start sector of partition: absolute sector 15
			0, false,	// end sector of partition: end of free-area end
			15, 100,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint absolute too far to left, end relative to start of free area
			5, true,	// start sector of partition: absolute sector 5
			40, false,	// end sector of partition: 40 sectors from free-area start
			0, 0,
			[]freeSpotType{{0, 0, 15, 100}},
			"no space for partition",
		},
		{ // starting endpoint zero offset from start, end relative to start of free area
			0, false,	// start sector of partition: 0 sectors from free-area start
			40, false,	// end sector of partition: 40 sectors from free-area start
			15, 55,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint zero offset from start, end zero offset from end
			0, false,	// start sector of partition: 0 sectors from free-area start
			0, false,	// end sector of partition: 0 sectors from free-area end
			15, 100,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint zero offset from start, end offset from end
			0, false,	// start sector of partition: 0 sectors from free-area start
			-10, false,	// end sector of partition: 10 sectors from free-area end
			15, 90,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint offset from start, end offset from end
			12, false,	// start sector of partition: 12 sectors from start
			-10, false,	// end sector of partition: 10 sectors from free-area end
			27, 90,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // starting endpoint offset from start, end offset from end; start after end
			60, false,	// start sector of partition: 60 sectors from start
			-30, false,	// end sector of partition: 30 sectors from free-area end
			75, 70,
			[]freeSpotType{{0, 0, 15, 100}},
			"partition would have negative size",
		},
		{ // starting and ending endpoints offset from start
			12, false,	// start sector of partition: 12 sectors from start
			30, false,	// end sector of partition: 30 sectors from free-area start
			27, 45,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
		{ // aligned at end of segment: starting and ending endpoints offset from end
			-12, false,	// start sector of partition: 12 sectors from end
			0, false,	// end sector of partition: aligned to end of free area
			88, 100,
			[]freeSpotType{{0, 0, 15, 100}},
			"",
		},
	} {
		alloc := newAllocator(startLBA, endLBA)
		gotStart, gotEnd, freeSpots, err :=
			alloc.positionPartition(test.pSt, test.pEn, test.pStAbs, test.pEnAbs)
		if err != nil {
			if err.Error() != test.errmsg {
				t.Errorf("subtest %d: expected error %s, got %s", i, test.errmsg,
					err)
			}
			continue
		} else if len(test.errmsg) > 0 {
			t.Errorf("subtest %d: expected error %s", i, test.errmsg)
			continue
		}
		if gotStart != test.startLBA {
			t.Errorf("subtest %d: wanted startLBA=%d, got %d", i,
				test.startLBA, gotStart)
		}
		if gotEnd != test.endLBA {
			t.Errorf("subtest %d: wanted endLBA=%d, got %d", i, test.endLBA, gotEnd)
		}
		testFreeSpots(t, test.freeSpots, []freeSpotType{freeSpots})
	}
}


func Test_positionPartitionAllocatorUnboundAtEnd(t *testing.T) {
	startLBA := 15
	endLBA := 0
	for i, test := range []struct {
		pSt int; pStAbs bool	// partition start offset w/ offset-is-absolute flag
		pEn int; pEnAbs bool	// partition end offset w/ offset-is-absolute flag
		startLBA, endLBA int	// expected partition endpoints
		freeSpots []freeSpotType// free spots found
		errmsg string		// error message
	} {
		{ // both endpoints absolute LBA's
			15, true,	// start sector of partition: absolute sector 15
			75, true,	// end sector of partition: absolute sector 75
			15, 75,
			[]freeSpotType{{0, 0, 15, 0}},
			"",
		},
		{ // both endpoints absolute LBA's; out of bounds to the left
			10, true,	// start sector of partition: absolute sector 10
			75, true,	// end sector of partition: absolute sector 75
			0, 0,
			[]freeSpotType{{0, 0, 15, 0}},
			"no space for partition",
		},
		{ // both endpoints absolute LBA's, but reversed
			75, true,	// start sector of partition: absolute sector 75
			15, true,	// end sector of partition: absolute sector 15
			15, 75,
			[]freeSpotType{{0, 0, 15, 0}},
			"partition would have negative size",
		},
		{ // starting endpoint absolute, end relative to start of free area
			15, true,	// start sector of partition: absolute sector 15
			40, false,	// end sector of partition: 40 sectors from free-area start
			15, 55,
			[]freeSpotType{{0, 0, 15, 0}},
			"",
		},
		{ // starting endpoint absolute, end relative to end of free area
			15, true,	// start sector of partition: absolute sector 15
			-30, false,	// end sector of partition: 30 sectors from free-area end
			15, 70,
			[]freeSpotType{{0, 0, 15, 0}},
			"offset relative to unbound upper endpoint",
		},
		{ // starting endpoint zero offset from start, end relative to start of free area
			0, false,	// start sector of partition: 0 sectors from free-area start
			40, false,	// end sector of partition: 40 sectors from free-area start
			15, 55,
			[]freeSpotType{{0, 0, 15, 0}},
			"",
		},
		{ // aligned at end of segment: starting and ending endpoints offset from end
			-12, false,	// start sector of partition: 12 sectors from end
			0, false,	// end sector of partition: aligned to end of free area
			0, 0,
			[]freeSpotType{{0, 0, 15, 0}},
			"offset relative to unbound upper endpoint",
		},
	} {
		alloc := newAllocator(startLBA, endLBA)
		gotStart, gotEnd, freeSpots, err :=
			alloc.positionPartition(test.pSt, test.pEn, test.pStAbs, test.pEnAbs)
		if err != nil {
			if err.Error() != test.errmsg {
				t.Errorf("subtest %d: expected error %s, got %s", i, test.errmsg,
					err)
			}
			continue
		} else if len(test.errmsg) > 0 {
			t.Errorf("subtest %d: expected error %s", i, test.errmsg)
			continue
		}
		if gotStart != test.startLBA {
			t.Errorf("subtest %d: wanted startLBA=%d, got %d", i,
				test.startLBA, gotStart)
		}
		if gotEnd != test.endLBA {
			t.Errorf("subtest %d: wanted endLBA=%d, got %d", i, test.endLBA, gotEnd)
		}
		testFreeSpots(t, test.freeSpots, []freeSpotType{freeSpots})
	}
}




func Test_addPartitionBoundedFreeSpot(t *testing.T) {
	startLBA := 15
	endLBA := 99
	for i, test := range []struct {
		align int
		partitions []*Partition
		wantSegments []segment
		errmsg string
	} {
		{ // absolutely positioned segment at start of free area
			1,	// no sector alignment
			[]*Partition{quickpart().abs(15).abs(30)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // absolutely positioned segment at start of free area; pad to 8 sectors
			8,	// align on the 8's
			[]*Partition{quickpart().abs(15).abs(30)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 31, segtype: st_pad},
				{startLBA: 32, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // absolutely positioned segment at start of free area; pad to 10 sectors
			10,	// align on the 10's
			[]*Partition{quickpart().abs(15).abs(30)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 39, segtype: st_pad},
				{startLBA: 40, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // absolutely positioned segment in middle of free area; pad to 10 sectors
			10,	// align on the 10's
			[]*Partition{quickpart().abs(34).abs(66)},
			[]segment{
				{startLBA: 15, endLBA: 33, segtype: st_free},
				{startLBA: 34, endLBA: 66, segtype: st_partition},
				{startLBA: 67, endLBA: 69, segtype: st_pad},
				{startLBA: 70, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partition at start of free area
			1,	// no sector alignment
			[]*Partition{quickpart().rel(0).rel(15)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // two relatively positioned partitions at start of free area
			1,	// no sector alignment
			[]*Partition{quickpart().rel(0).rel(15), quickpart().rel(0).rel(24)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 55, segtype: st_partition},
				{startLBA: 56, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // two relatively positioned partitions at start of free area; align to 8 sectors
			8,	// 8-sector alignment
			[]*Partition{quickpart().rel(0).rel(15), quickpart().rel(0).rel(24)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 31, segtype: st_pad},
				{startLBA: 32, endLBA: 56, segtype: st_partition},
				{startLBA: 57, endLBA: 63, segtype: st_pad},
				{startLBA: 64, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partition at end of free area; no padding to end
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-19).rel(0)},
			[]segment{
				{startLBA: 15, endLBA: 79, segtype: st_free},
				{startLBA: 80, endLBA: 99, segtype: st_partition},
			},
			"",
		},
		{ // relatively positioned partition near end of free area; padding to end
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-19).rel(-5)},
			[]segment{
				{startLBA: 15, endLBA: 79, segtype: st_free},
				{startLBA: 80, endLBA: 94, segtype: st_partition},
				{startLBA: 95, endLBA: 99, segtype: st_pad},
			},
			"",
		},
		{ // relatively positioned partition toward end of free area; padding plus free
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-29).rel(-15)},
			[]segment{
				{startLBA: 15, endLBA: 69, segtype: st_free},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partitions added from end of free area; w/ padding
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-29).rel(-15), quickpart().rel(-25).rel(-8)},
			[]segment{
				{startLBA: 15, endLBA: 43, segtype: st_free},
				{startLBA: 44, endLBA: 61, segtype: st_partition},
				{startLBA: 62, endLBA: 69, segtype: st_pad},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partitions added from end of free area; w/ large gap
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-29).rel(-15), quickpart().rel(-35).rel(-28)},
			[]segment{
				{startLBA: 15, endLBA: 33, segtype: st_free},
				{startLBA: 34, endLBA: 41, segtype: st_partition},
				{startLBA: 42, endLBA: 49, segtype: st_pad},
				{startLBA: 50, endLBA: 69, segtype: st_free},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partitions w/ one absolutely positioned in pad+free
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-29).rel(-15), quickpart().rel(-35).rel(-28),
				quickpart().abs(46).abs(63)},
			[]segment{
				{startLBA: 15, endLBA: 33, segtype: st_free},
				{startLBA: 34, endLBA: 41, segtype: st_partition},
				{startLBA: 42, endLBA: 45, segtype: st_free},
				{startLBA: 46, endLBA: 63, segtype: st_partition},
				{startLBA: 64, endLBA: 69, segtype: st_pad},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 99, segtype: st_free},
			},
			"",
		},
	} {
		dr := Drive{SectorSize: 512, partAlignSectors: test.align}
		alloc := newAllocator(startLBA, endLBA)
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		var lasterr error
		for partX, part := range test.partitions {
			pStart, pEnd, freeSpot, err :=
				alloc.positionPartition(part.Start, part.End,
					part.startIsAbsolute, part.endIsAbsolute)
			if err != nil {
				tp.Errorf("error in positionPartition: %s", err)
			}
			partSeg := newPartitionSegment(pStart, pEnd, part)
			err = alloc.addPartition(dr, partSeg, freeSpot)
			if err != nil {
				if partX < len(test.partitions) - 1 {
					tp.Errorf("unexpected error %s", err)
				}
				lasterr = err
			}
		}
		if lasterr != nil {
			if lasterr.Error() != test.errmsg {
				tp.Errorf("expected error %s, got %s", test.errmsg, lasterr)
			}
			continue
		} else if len(test.errmsg) > 0 {
			tp.Errorf("expected error %s", test.errmsg)
			continue
		}
		start, end := testWalkAllocator(tp, alloc, test.wantSegments)
		if start != startLBA {
			tp.Errorf("expected allocation to start at %d, not %d", startLBA, start)
		}
		if end != endLBA {
			tp.Errorf("expected allocation to start at %d, not %d", endLBA, end)
		}
	}
}


func Test_addPartitionUnboundedFreeSpot(t *testing.T) {
	startLBA := 15
	endLBA := 0
	for i, test := range []struct {
		align int
		partitions []*Partition
		wantSegments []segment
		errmsg string
	} {
		{ // absolutely positioned segment at start of free area
			1,	// no sector alignment
			[]*Partition{quickpart().abs(15).abs(30)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // absolutely positioned segment at start of free area; pad to 8 sectors
			8,	// align on the 8's
			[]*Partition{quickpart().abs(15).abs(30)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 31, segtype: st_pad},
				{startLBA: 32, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // absolutely positioned segment at start of free area; pad to 10 sectors
			10,	// align on the 10's
			[]*Partition{quickpart().abs(15).abs(30)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 39, segtype: st_pad},
				{startLBA: 40, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // absolutely positioned segment in middle of free area; pad to 10 sectors
			10,	// align on the 10's
			[]*Partition{quickpart().abs(34).abs(66)},
			[]segment{
				{startLBA: 15, endLBA: 33, segtype: st_free},
				{startLBA: 34, endLBA: 66, segtype: st_partition},
				{startLBA: 67, endLBA: 69, segtype: st_pad},
				{startLBA: 70, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partition at start of free area
			1,	// no sector alignment
			[]*Partition{quickpart().rel(0).rel(15)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // two relatively positioned partitions at start of free area
			1,	// no sector alignment
			[]*Partition{quickpart().rel(0).rel(15), quickpart().rel(0).rel(24)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 55, segtype: st_partition},
				{startLBA: 56, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // two relatively positioned partitions at start of free area; align to 8 sectors
			8,	// 8-sector alignment
			[]*Partition{quickpart().rel(0).rel(15), quickpart().rel(0).rel(24)},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 31, segtype: st_pad},
				{startLBA: 32, endLBA: 56, segtype: st_partition},
				{startLBA: 57, endLBA: 63, segtype: st_pad},
				{startLBA: 64, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partition at end of free area; no padding to end
			10,	// no sector alignment
			[]*Partition{quickpart().rel(-19).rel(0)},
			[]segment{
				{startLBA: 15, endLBA: 79, segtype: st_free},
				{startLBA: 80, endLBA: 0, segtype: st_partition},
			},
			"offset relative to unbound upper endpoint",
		},
		{ // relatively positioned partitions added before fixed partition
			10,	// no sector alignment
			[]*Partition{quickpart().abs(70).abs(84), quickpart().rel(-25).rel(-8)},
			[]segment{
				{startLBA: 15, endLBA: 43, segtype: st_free},
				{startLBA: 44, endLBA: 61, segtype: st_partition},
				{startLBA: 62, endLBA: 69, segtype: st_pad},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partition added from end of free area; w/ large gap
			10,	// no sector alignment
			[]*Partition{quickpart().abs(70).abs(84), quickpart().rel(-35).rel(-28)},
			[]segment{
				{startLBA: 15, endLBA: 33, segtype: st_free},
				{startLBA: 34, endLBA: 41, segtype: st_partition},
				{startLBA: 42, endLBA: 49, segtype: st_pad},
				{startLBA: 50, endLBA: 69, segtype: st_free},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 0, segtype: st_free},
			},
			"",
		},
		{ // relatively positioned partitions w/ one absolutely positioned in pad+free
			10,	// no sector alignment
			[]*Partition{quickpart().abs(70).abs(84), quickpart().rel(-35).rel(-28),
				quickpart().abs(46).abs(63)},
			[]segment{
				{startLBA: 15, endLBA: 33, segtype: st_free},
				{startLBA: 34, endLBA: 41, segtype: st_partition},
				{startLBA: 42, endLBA: 45, segtype: st_free},
				{startLBA: 46, endLBA: 63, segtype: st_partition},
				{startLBA: 64, endLBA: 69, segtype: st_pad},
				{startLBA: 70, endLBA: 84, segtype: st_partition},
				{startLBA: 85, endLBA: 89, segtype: st_pad},
				{startLBA: 90, endLBA: 0, segtype: st_free},
			},
			"",
		},
	} {
		dr := Drive{SectorSize: 512, partAlignSectors: test.align}
		alloc := newAllocator(startLBA, endLBA)
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		var lasterr error
		for partX, part := range test.partitions {
			pStart, pEnd, freeSpot, err :=
				alloc.positionPartition(part.Start, part.End,
					part.startIsAbsolute, part.endIsAbsolute)
			if err != nil {
				lasterr = err
				break
			}
			partSeg := newPartitionSegment(pStart, pEnd, part)
			err = alloc.addPartition(dr, partSeg, freeSpot)
			if err != nil {
				if partX < len(test.partitions) - 1 {
					tp.Errorf("unexpected error %s", err)
				}
				lasterr = err
			}
		}
		if lasterr != nil {
			if lasterr.Error() != test.errmsg {
				tp.Errorf("expected error %s, got %s", test.errmsg, lasterr)
			}
			continue
		} else if len(test.errmsg) > 0 {
			t.Errorf("subtest %d: expected error %s", i, test.errmsg)
			continue
		}
		start, end := testWalkAllocator(tp, alloc, test.wantSegments)
		if start != startLBA {
			tp.Errorf("expected allocation to start at %d, not %d", startLBA, start)
		}
		if end != endLBA {
			tp.Errorf("expected allocation to start at %d, not %d", endLBA, end)
		}
	}
}


func Test_clearingUnbounded(t *testing.T) {
	for i, test := range []struct {
		segments []segment
		wantSegments []segment
		errmsg string
	} {
		{
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 0, segtype: st_free},
			},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
			},
			"",
		},
		{
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 31, segtype: st_pad},
				{startLBA: 32, endLBA: 99, segtype: st_free},
			},
			[]segment{
				{startLBA: 15, endLBA: 30, segtype: st_partition},
				{startLBA: 31, endLBA: 31, segtype: st_pad},
				{startLBA: 32, endLBA: 99, segtype: st_free},
			},
			"",
		},
		{
			[]segment{
				{startLBA: 40, endLBA: 99, segtype: st_free},
			},
			nil,
			"",
		},
	} {
		alloc := &allocatorType{segments: test.segments}
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		err := alloc.trimUnboundedAllocation()
		if err != nil {
			if err.Error() != test.errmsg {
				tp.Errorf("expected error %s, got %s", test.errmsg, err)
			}
			continue
		} else if len(test.errmsg) > 0 {
			t.Errorf("subtest %d: expected error %s", i, test.errmsg)
			continue
		}
		testWalkAllocator(tp, alloc, test.wantSegments)
	}
}





func Test_newEmbrAllocator(t *testing.T) {
	startLBA := 100
	endLBA := 200
	alloc := newExtendedAllocator(startLBA, endLBA, 0x0F)
	wantSegments := []segment{
		{startLBA: 100, endLBA: 100, segtype: st_embr},
		{startLBA: 101, endLBA: 200, segtype: st_free}}
	start, end := testWalkAllocator(t, alloc, wantSegments)
	if start != startLBA {
		t.Errorf("expected start LBA %d; got %d", startLBA, start)
	}
	if end != endLBA {
		t.Errorf("expected end LBA %d; got %d", endLBA, end)
	}
	testWalkEmbrChain(t, alloc, []embrData{{nil, nil, 0, 0}})
}


func Test_addPartitionExtended(t *testing.T) {
	startLBA := 100
	for i, test := range []struct {
		align, endLBA int
		partitions []*Partition
		wantSegments []segment
		wantEmbr []embrData
		embrPartFill []int
		errmsg string
	} {
		{ // relatively positioned partition at start of free area
			1,	// no sector alignment
			199,	// bounded allocator
			[]*Partition{quickpart().rel(0).rel(30)},
			[]segment{
				{startLBA: 100, endLBA: 100, segtype: st_embr},
				{startLBA: 101, endLBA: 131, segtype: st_partition},
				{startLBA: 132, endLBA: 132, segtype: st_embr},
				{startLBA: 133, endLBA: 199, segtype: st_free},
			},
			[]embrData{{nil, nil, 132, 0}, {nil, nil, 0, 0}},
			[]int{0},
			"",
		},
		{ // same with 10-sector partition alignment
			10,	// align on the 10's
			199,
			[]*Partition{quickpart().rel(0).rel(30)},
			[]segment{
				{startLBA: 100, endLBA: 100, segtype: st_embr},
				{startLBA: 101, endLBA: 131, segtype: st_partition},
				{startLBA: 132, endLBA: 132, segtype: st_embr},
				{startLBA: 133, endLBA: 139, segtype: st_pad},
				{startLBA: 140, endLBA: 199, segtype: st_free},
			},
			[]embrData{{nil, nil, 132, 0}, {nil, nil, 0, 0}},
			[]int{0},
			"",
		},
		{ // with EMBR exactly replacing a padding segment
			10,	// align on the 10's
			199,
			[]*Partition{quickpart().rel(0).rel(37)},
			[]segment{
				{startLBA: 100, endLBA: 100, segtype: st_embr},
				{startLBA: 101, endLBA: 138, segtype: st_partition},
				{startLBA: 139, endLBA: 139, segtype: st_embr},
				{startLBA: 140, endLBA: 199, segtype: st_free},
			},
			[]embrData{{nil, nil, 139, 0}, {nil, nil, 0, 0}},
			[]int{0},
			"",
		},
		{ // two relatively positioned partitions
			10,	// align on the 10's
			199,
			[]*Partition{quickpart().rel(0).rel(30), quickpart().rel(0).rel(30)},
			[]segment{
				{startLBA: 100, endLBA: 100, segtype: st_embr},
				{startLBA: 101, endLBA: 131, segtype: st_partition},
				{startLBA: 132, endLBA: 132, segtype: st_embr},
				{startLBA: 133, endLBA: 133, segtype: st_embr},
				{startLBA: 134, endLBA: 139, segtype: st_pad},
				{startLBA: 140, endLBA: 170, segtype: st_partition},
				{startLBA: 171, endLBA: 179, segtype: st_pad},
				{startLBA: 180, endLBA: 199, segtype: st_free},
			},
			[]embrData{{nil, nil, 132, 39}, {nil, nil, 133, 0}, {nil, nil, 0, 0}},
			[]int{0, 1},
			"",
		},
		{ // unbounded allocator; one partition
			1,	// no sector alignment
			0,	// unbounded allocator
			[]*Partition{quickpart().rel(0).rel(30)},
			[]segment{
				{startLBA: 100, endLBA: 100, segtype: st_embr},
				{startLBA: 101, endLBA: 131, segtype: st_partition},
				{startLBA: 132, endLBA: 132, segtype: st_embr},
				{startLBA: 133, endLBA: 0, segtype: st_free},
			},
			[]embrData{{nil, nil, 132, 0}, {nil, nil, 0, 0}},
			[]int{0},
			"",
		},
	} {
		wantSegments := test.wantSegments
		wantEmbr := test.wantEmbr
		dr := Drive{SectorSize: 512, partAlignSectors: test.align}
		alloc := newExtendedAllocator(startLBA, test.endLBA, 0x0F)
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		partitions := make([]*Partition, 10)
		for partX, part := range test.partitions {
			pStart, pEnd, freeSpot, err :=
				alloc.positionPartition(part.Start, part.End,
					part.startIsAbsolute, part.endIsAbsolute)
			if err != nil {
				tp.Errorf("error in positionPartition: %s", err)
			}
			partSeg := newPartitionSegment(pStart, pEnd, part)
			err = alloc.addPartition(dr, partSeg, freeSpot)
			if err != nil {
				tp.Errorf("unexpected error %s", err)
			}
			part.Start = pStart
			part.End = pEnd
			partitions[partX] = part
		}
		for pos, from := range test.embrPartFill {
			wantEmbr[pos].dataPartition = partitions[from]
		}
		testWalkAllocator(tp, alloc, wantSegments)
		testWalkEmbrChain(tp, alloc, wantEmbr)
	}
}

