// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package samplemaker

import (
	"fmt"
	"testing"
)


func testDriveStruct(t testproxy, want, got Drive) {
	if tp, is := t.(subtesting); is {
		tp.t.Helper()
	}
	if got.SectorSize != want.SectorSize {
		t.Errorf("want SectorSize %d, got %d", want.SectorSize, got.SectorSize)
	}
	if got.NumSectors != want.NumSectors {
		t.Errorf("want NumSectors %d, got %d", want.NumSectors, got.NumSectors)
	}
	if got.MbrCopyProtected != want.MbrCopyProtected {
		t.Errorf("want MbrCopyProtected %t", want.MbrCopyProtected)
	}
	if got.UseGPT != want.UseGPT {
		t.Errorf("want UseGPT %t, got %t", want.UseGPT, got.UseGPT)
	}
	if got.PartitionAlignment != want.PartitionAlignment {
		t.Errorf("want PartitionAlignment %d, got %d", want.PartitionAlignment,
			got.PartitionAlignment)
	}
	if got.MbrSignature != want.MbrSignature {
		t.Errorf("want MbrSignature %s, got %s", want.MbrSignature, got.MbrSignature)
	}
	if got.Heads != want.Heads {
		t.Errorf("want Heads %d, got %d", want.Heads, got.Heads)
	}
	if got.SectorsPerTrack != want.SectorsPerTrack {
		t.Errorf("want SectorsPerTrack %d, got %d", want.SectorsPerTrack,
			got.SectorsPerTrack)
	}
	if got.GptRevision != want.GptRevision {
		t.Errorf("want GptRevision %s, got %s", want.GptRevision, got.GptRevision)
	}
	if got.GptHeaderSize != want.GptHeaderSize {
		t.Errorf("want GptHeaderSize %d, got %d", want.GptHeaderSize, got.GptHeaderSize)
	}
	if got.DataStartLBA != want.DataStartLBA {
		t.Errorf("want DataStartLBA %d, got %d", want.DataStartLBA, got.DataStartLBA)
	}
	if got.DataEndLBA != want.DataEndLBA {
		t.Errorf("want DataEndLBA %d, got %d", want.DataEndLBA, got.DataEndLBA)
	}
	if got.DiskGUID != want.DiskGUID {
		t.Errorf("want DiskGUID %d, got %d", want.DiskGUID, got.DiskGUID)
	}
	if got.NumPartTableEntries != want.NumPartTableEntries {
		t.Errorf("want NumPartTableEntries %d, got %d", want.NumPartTableEntries,
			got.NumPartTableEntries)
	}
	if got.PartTableEntrySize != want.PartTableEntrySize {
		t.Errorf("want PartTableEntrySize %d, got %d", want.PartTableEntrySize,
			got.PartTableEntrySize)
	}
	if got.partAlignSectors != want.partAlignSectors {
		t.Errorf("want partAlignSectors %d, got %d", want.partAlignSectors,
			got.partAlignSectors)
	}
	if len(got.Partitions) != len(want.Partitions) {
		t.Errorf("want %d partitions; got %d", len(got.Partitions), len(want.Partitions))
	}
	for partX, part := range want.Partitions {
		if partX >= len(got.Partitions) {
			break
		}
		gp := got.Partitions[partX]
		if gp.MbrNumber != part.MbrNumber {
			t.Errorf("partition %d: want MbrNumber %d, got %d", partX, part.MbrNumber,
				gp.MbrNumber)
		}
		if gp.GptNumber != part.GptNumber {
			t.Errorf("partition %d: want GptNumber %d, got %d", partX, part.GptNumber,
				gp.GptNumber)
		}
		if gp.partX != part.partX {
			t.Errorf("partition %d: want partX %d, got %d", partX, part.partX, gp.partX)
		}
		if gp.Start != part.Start {
			t.Errorf("partition %d: want Start %d, got %d", partX, part.Start, gp.Start)
		}
		if gp.End != part.End {
			t.Errorf("partition %d: want End %d, got %d", partX, part.End, gp.End)
		}
		if gp.startIsAbsolute != part.startIsAbsolute {
			t.Errorf("partition %d: want startIsAbsolute %t, got %t", partX,
				part.startIsAbsolute, gp.startIsAbsolute)
		}
		if gp.endIsAbsolute != part.endIsAbsolute {
			t.Errorf("partition %d: want endIsAbsolute %t, got %t", partX,
				part.endIsAbsolute, gp.endIsAbsolute)
		}
		if gp.startRelativeToArea != part.startRelativeToArea {
			t.Errorf("partition %d: want startRelativeToArea %t, got %t", partX,
				part.startRelativeToArea, gp.startRelativeToArea)
		}
		if gp.endRelativeToArea != part.endRelativeToArea {
			t.Errorf("partition %d: want endRelativeToArea %t, got %t", partX,
				part.endRelativeToArea, gp.endRelativeToArea)
		}
		if gp.endIsSize != part.endIsSize {
			t.Errorf("partition %d: want endIsSize %t, got %t", partX,
				part.endIsSize, gp.endIsSize)
		}
		if gp.Type != part.Type {
			t.Errorf("partition %d: want Type %d, got %d", partX, part.Type, gp.Type)
		}
		if gp.UUID != part.UUID {
			t.Errorf("partition %d: want UUID %s, got %s", partX, part.UUID, gp.UUID)
		}
		if gp.Attributes != part.Attributes {
			t.Errorf("partition %d: want Attributes %04X, got %04X", partX,
				part.Attributes, gp.Attributes)
		}
		if gp.MenuName != part.MenuName {
			t.Errorf("partition %d: want MenuName %s, got %s", partX, part.MenuName,
				gp.MenuName)
		}
	}
	testWalkSegments(t, "outer", want.segments, got.segments)
}


func testWalkSegments(t testproxy, context string, want, have []segment) {
	if tp, is := t.(subtesting); is {
		tp.t.Helper()
	}
	if len(want) != len(have) {
		t.Errorf("expected %d %s segments, got %d", len(want), context, len(have))
	}
	for segX, wseg := range want {
		if segX >= len(have) {
			continue
		}
		hseg := have[segX]
		if hseg.startLBA != wseg.startLBA {
			t.Errorf("expected startLBA %d in %s segment %d, got %d", wseg.startLBA,
				context, segX, hseg.startLBA)
		}
		if hseg.endLBA != wseg.endLBA {
			t.Errorf("expected endLBA %d in %s segment %d, got %d", wseg.endLBA,
				context, segX, hseg.endLBA)
		}
		if hseg.segtype != wseg.segtype {
			t.Errorf("expected segtype %d (%s) in %s segment %d, got %d (%s)",
				wseg.segtype, segtypeDescs[wseg.segtype], context, segX,
				hseg.segtype, segtypeDescs[hseg.segtype])
		}
		if wseg.partInfo != nil {
			if hseg.partInfo == nil {
				t.Errorf("expected partition not found in %s segment %d", context,
					segX)
			} else if hseg.partInfo.partX != wseg.partInfo.partX {
				t.Errorf("expected partition %d in %s segment %d, found %d",
					wseg.partInfo.partX, context, segX, hseg.partInfo.partX)
			}
		} else if hseg.partInfo != nil {
			t.Errorf("unexpected partition %d found in %s segment %d",
				hseg.partInfo.partX, context, segX)
		}
		if wseg.data == nil {
			if hseg.data != nil {
				t.Errorf("unexpected data found in %s segment %d", context, segX)
			}
			continue
		}
		wtype := fmt.Sprintf("%T", wseg.data)
		htype := fmt.Sprintf("%T", hseg.data)
		if htype != wtype {
			t.Errorf("expected data type %s in %s sector %d, got %s", wtype, context,
				segX, htype)
			continue
		}
		switch w := wseg.data.(type) {
		case *mbrData:
			h := hseg.data.(*mbrData)
			if len(h.partitions) != len(w.partitions) {
				t.Errorf("expected %d MBR partitions in %s segment %d, got %d",
					len(w.partitions), context, segX, len(h.partitions))
			}
			maxparts := len(w.partitions)
			if len(h.partitions) < maxparts {
				maxparts = len(h.partitions)
			}
			for i := range maxparts {
				wp := w.partitions[i]
				hp := h.partitions[i]
				if wp != nil {
					if hp == nil {
						t.Errorf("expected MBR partition %d" +
							" in %s segment %d", i, context, segX)
					} else if hp.partX != wp.partX {
						t.Errorf("expected MBR partition %d to be # %d" +
							" in %s segment %d, got %d", i, wp.partX,
							context, segX, hp.partX)
					}
				} else if hp != nil {
					t.Errorf("unexpedted MBR partition %d set in %s segment %d",
						i, context, segX)
				}
			}
		case *gptData:
			h := hseg.data.(*gptData)
			if len(h.partitions) != len(w.partitions) {
				t.Errorf("expected %d GPT partitions in %s segment %d, got %d",
					len(w.partitions), context, segX, len(h.partitions))
			}
			maxparts := len(w.partitions)
			if len(h.partitions) < maxparts {
				maxparts = len(h.partitions)
			}
			for i := range maxparts {
				wp := w.partitions[i]
				hp := h.partitions[i]
				if wp != nil {
					if hp == nil {
						t.Errorf("expected GPT partition %d" +
							" in %s segment %d", i, context, segX)
					} else if hp.partX != wp.partX {
						t.Errorf("expected GPT partition %d to be # %d" +
							" in %s segment %d, got %d", i, wp.partX,
							context, segX, hp.partX)
					}
				} else if hp != nil {
					t.Errorf("unexpected GPT partition %d set in %s segment %d",
						i, context, segX)
				}
			}
			if h.numSectors != w.numSectors {
				t.Errorf("expected GPT to have %d sectors in %s segment %d, got %d",
					w.numSectors, context, segX, h.numSectors)
			}
		case *allocatorType:
			h := hseg.data.(*allocatorType)
			isExtended := w.partType > 0
			var ctx string
			if isExtended {
				ctx = "extended"
			} else {
				ctx = "main"
			}
			if h.partType != w.partType {
				t.Errorf("expected partType %d in %s segment %d, got %d",
					w.partType, context, segX, h.partType)
			}
			testWalkSegments(t, ctx, w.segments, h.segments)
		case *embrData:
			h := hseg.data.(*embrData)
			if w.dataPartition == nil {
				if h.dataPartition != nil {
					t.Errorf("unexpected EMBR data partition in %s segment %d",
						context, segX)
				}
			} else if h.dataPartition == nil {
				t.Errorf("expected EMBR data partition in %s segment %d", context,
					segX)
			} else if h.dataPartition.partX != w.dataPartition.partX {
				t.Errorf("expected EMBR data parition to point to # %d in" +
					" %s segment %d; got %d", w.dataPartition.partX,
					context, segX, h.dataPartition.partX)
			}
			if h.nextEmbrLBA != w.nextEmbrLBA {
				t.Errorf("expected EMBR nextEmbrLBA %d in %s segment %d, got %d",
					w.nextEmbrLBA, context, segX, h.nextEmbrLBA)
			}
			if h.nextEmbrSize != w.nextEmbrSize {
				t.Errorf("expected EMBR nextEmbrSize %d in %s segment %d, got %d",
					w.nextEmbrSize, context, segX, h.nextEmbrSize)
			}
		}
	}
}


func mkTestPartitionVector(numEntries int, pairs ...int) partitionVector {
	pv := make([]*Partition, numEntries)
	for i := 0; i < len(pairs) - 1; i += 2 {
		partNum := pairs[i]
		index := pairs[i+1]
		pv[partNum - 1] = &Partition{partX: index}
	}
	return pv
}


func humanizeSize(sz int) string {
	sf := float32(sz)
	if sz < 1024 * 1024 {
		return fmt.Sprintf("%.2f KB", sf / 1024)
	}
	if sz < 1024 * 1024 * 1024 {
		return fmt.Sprintf("%.2f MB", sf / (1024 * 1024))
	}
	return fmt.Sprintf("%.2f GB", sf / (1024 * 1024 * 1024))
}

var partAlignCodeMap map[PartAlignType]string = map[PartAlignType]string{
	PtaNone: "unaligned",
	PtaCylinder: "cylinder",
	PtaTrack: "track",
	Pta1MB: "1 MB",
	Pta64K: "64 KB",
	Pta4K: "4 KB",
}

var partAttMap []struct{m PartitionAttributes; desc string} =
		[]struct{m PartitionAttributes; desc string} {
	{Patt_required, "required"},
	{Patt_nonMenu, "non-menu"},
	{Patt_boot, "boot"},
	{Patt_MS_ro, "MS-read-only"},
	{Patt_MS_shadow, "MS-shadow"},
	{Patt_MS_hidden, "MS-hidden"},
	{Patt_MS_nomnt, "MS-no-mount"},
}

func decodePartitionAttributes(mask PartitionAttributes) string {
	var out string
	for _, pair := range partAttMap {
		if mask & pair.m > 0 {
			out += ", " + pair.desc
		}
	}
	if len(out) > 0 {
		out = out[2:]
	}
	return out
}

func printDrive(dr Drive) {
	sectorSize := dr.SectorSize
	numSectors := dr.NumSectors
	fmt.Printf("SectorSize = %d\n", sectorSize)
	if numSectors == 0 {
		fmt.Println("NumSectors: unbounded")
	} else {
		fmt.Printf("NumSectors: %d  (%s)\n", numSectors,
			humanizeSize(numSectors * sectorSize))
	}
	fmt.Printf("MBR: Copy-protected=%t    Signature: 0x%08X\n", dr.MbrCopyProtected,
		dr.MbrSignature)
	if numSectors == 0 || dr.Heads == 0 || dr.SectorsPerTrack == 0{
		fmt.Printf("CHS: %d heads, %d sectors per track\n", dr.Heads, dr.SectorsPerTrack)
	} else {
		divisor := dr.Heads * dr.SectorsPerTrack
		cyl := (dr.NumSectors + divisor - 1) / divisor
		var clip string
		if cyl > maxCylinders {
			cyl = maxCylinders
			clip = " (truncated)"
		}
		fmt.Printf("CHS: %d cylinders%s, %d heads, %d sectors per track\n", cyl, clip,
			dr.Heads, dr.SectorsPerTrack)
	}
	if dr.UseGPT {
		fmt.Printf("GPT: revision=%s, header size=%d, GUID=%s\n", dr.GptRevision,
			dr.GptHeaderSize, dr.DiskGUID)
		fmt.Printf("     %d partition-table entries; entry size %d\n",
			dr.NumPartTableEntries, dr.PartTableEntrySize)
	}
	fmt.Printf("Sectors available for data: %d through %d\n", dr.DataStartLBA, dr.DataEndLBA)
	fmt.Printf("Partition alignment: %s (%d)\n", partAlignCodeMap[dr.PartitionAlignment],
		dr.PartitionAlignment)
	fmt.Println("Partitions")
	for partX, part := range dr.Partitions {
		fmt.Printf(" %3d: %s (type index %d)\n", partX, partitionTypeData[part.Type].desc,
			part.Type)
		if len(part.MenuName) > 0 {
			fmt.Printf("     Menu-entry Name: %s\n", part.MenuName)
		}
		fmt.Printf("      start %d (%s)  ", part.Start, humanizeSize(part.Start))
		if part.startIsAbsolute {
			fmt.Println("absolute sector")
		} else if part.startRelativeToArea {
			fmt.Println("relative to data area")
		} else {
			fmt.Println("relative to free space")
		}
		fmt.Printf("      end %d (%s)  ", part.End, humanizeSize(part.End))
		if part.endIsSize {
			fmt.Println("size")
		} else if part.startIsAbsolute {
			fmt.Println("absolute sector")
		} else if part.startRelativeToArea {
			fmt.Println("relative to data area")
		} else {
			fmt.Println("relative to free space")
		}
		if uint32(part.Attributes) != 0 {
			fmt.Printf("     Attributes: %s\n",
				decodePartitionAttributes(part.Attributes))
		}
	}
	fmt.Println("Segments")
	printPartitionSegments(dr.segments, "  ")
}

var segTypeMap map[segmentType]string = map[segmentType]string {
	st_mbr: "MBR",
	st_gpt: "GPT header + partition table",
	st_dataArea: "main data area",
	st_pad: "inter-partition padding",
	st_free: "free space",
	st_partition: "data partition",
	st_shadow: "shadow partition",
	st_extended: "extended partition",
	st_embr: "extended MBR",
}

func printPartitionSegments(segments []segment, indent string) {
	for segX, seg := range segments {
		fmt.Printf("%s%d: %s   [%d - %d]\n", indent, segX, segTypeMap[seg.segtype],
			seg.startLBA, seg.endLBA)
		if seg.partInfo != nil {
			fmt.Printf("%s    Partition %d\n", indent, seg.partInfo.partX)
		}
		if seg.data != nil {
			switch d := seg.data.(type) {
			case *mbrData:
				fmt.Printf("%s   Partitions", indent)
				for partX, part := range d.partitions {
					if part != nil {
						fmt.Printf(" %d:%d", partX + 1, part.partX)
					}
				}
				fmt.Println()
			case *gptData:
				fmt.Printf("%s   Partitions", indent)
				for partX, part := range d.partitions {
					if part != nil {
						fmt.Printf(" %d:%d", partX + 1, part.partX)
					}
				}
				fmt.Println()
			case *allocatorType:
				fmt.Printf("%s   Segments\n", indent)
				printPartitionSegments(d.segments, indent + "    ")
			}
		}
	}
}



func Test_Drive_Composition(t *testing.T) {
	for i, test := range []struct{setup, want Drive} {
		{ // Basic case: MBR drive with default settings
			NewMbrDrive(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
			},
		},
		{ // SectorSize512()
			NewMbrDrive().SectorSize512(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
			},
		},
		{ // SectorSize4K()
			NewMbrDrive().SectorSize4K(),
			Drive{
				SectorSize: 4096,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
			},
		},
		{ // Sectors()
			NewMbrDrive().Sectors(300),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 300,
			},
		},
		{ // SizeKB()
			NewMbrDrive().SizeKB(12),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 24,
			},
		},
		{ // SizeKB() in context of 4K sector size
			NewMbrDrive().SectorSize4K().SizeKB(12),
			Drive{
				SectorSize: 4096,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 3,
			},
		},
		{ // Equivalent to changing the sector size after setting the size in KB
			NewMbrDrive().SizeKB(12).SectorSize4K(),
			Drive{
				SectorSize: 4096,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 3,
			},
		},
		{ // SizeMB()
			NewMbrDrive().SizeMB(12),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 12 * 1024 * 1024 / 512,
			},
		},
		{ // SizeGB()
			NewMbrDrive().SizeGB(12),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 12 * 1024 * 1024 * 1024 / 512,
			},
		},
		{ // SizeCHS()
			NewMbrDrive().SizeCHS(789, 8, 43),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 512 * 43 * 8 * 789,
				Heads: 8,
				SectorsPerTrack: 43,
			},
		},
		{ // Geometry() (setting separate from SizeCHS that does not set size)
			NewMbrDrive().Geometry(8, 43),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Heads: 8,
				SectorsPerTrack: 43,
			},
		},
		{ // Geometry() specified with drive size
			NewMbrDrive().Geometry(8, 43).SizeMB(10),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 10 * 1024 * 1024 / 512,
				Heads: 8,
				SectorsPerTrack: 43,
			},
		},
		{ // CopyProtected()
			NewMbrDrive().CopyProtected(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				MbrCopyProtected: true,
			},
		},
		{ // AlignCylinder()
			NewMbrDrive().AlignCylinder(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				PartitionAlignment: PtaCylinder,
			},
		},
		{ // AlignTrack()
			NewMbrDrive().AlignTrack(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				PartitionAlignment: PtaTrack,
			},
		},
		{ // Align1MB()
			NewMbrDrive().Align1MB(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				PartitionAlignment: Pta1MB,
			},
		},
		{ // Align64KB()
			NewMbrDrive().Align64KB(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				PartitionAlignment: Pta64K,
			},
		},
		{ // Align4KB()
			NewMbrDrive().Align4KB(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				PartitionAlignment: Pta4K,
			},
		},
		{ // MbrSignature()
			NewMbrDrive().Signature(0x3141),
			Drive{
				SectorSize: defaultSectorSize,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				MbrSignature: 0x3141,
			},
		},
		{ // Basic GPT drive with default settings
			NewGptDrive(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				UseGPT: true,
			},
		},
		{ // StartLBA()
			NewGptDrive().StartLBA(45),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				UseGPT: true,
				DataStartLBA: 45,
			},
		},
		{ // EndLBA()
			NewGptDrive().EndLBA(45),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				UseGPT: true,
				DataEndLBA: 45,
			},
		},
		{ // GptHeaderParams
			NewGptDrive().GptHeaderParams("1.1", 120, 64, 256),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.1",
				GptHeaderSize: 120,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 64,
				PartTableEntrySize: 256,
				UseGPT: true,
			},
		},
		{ // Empty partition
			NewMbrDrive().Partition(PtLinux),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux}},
			},
		},
		{ // GUID()
			NewMbrDrive().
			  Partition(PtLinux).GUID("466af39b-961c-adc6-7eda-4fc8402ed23f"),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						Type: PtLinux,
						UUID: "466af39b-961c-adc6-7eda-4fc8402ed23f",
					},
				},
			},
		},
		{ // partition Sectors()
			NewMbrDrive().Partition(PtLinux).Sectors(500),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 500, endIsSize: true}},
			},
		},
		{ // partition SizeKB()
			NewMbrDrive().Partition(PtLinux).SizeKB(500),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 500 * 2, endIsSize: true}},
			},
		},
		{ // partition SizeMB()
			NewMbrDrive().Partition(PtLinux).SizeMB(500),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 500 * 1024 * 2, endIsSize: true}},
			},
		},
		{ // partition SizeGB()
			NewMbrDrive().Partition(PtLinux).SizeGB(500),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 500 * 2097152, endIsSize: true}},
			},
		},
		{ // partition SizeGB() with late sector-size change
			NewMbrDrive().Partition(PtLinux).SizeGB(500).SectorSize4K(),
			Drive{
				SectorSize: 4096,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 500 * 262144, endIsSize: true}},
			},
		},
		{ // MBR()
			NewMbrDrive().Partition(PtLinux).MBR(1),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{MbrNumber: 1, Type: PtLinux}},
			},
		},
		{ // GPT()
			NewGptDrive().Partition(PtLinux).GPT(1),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				UseGPT: true,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{GptNumber: 1, Type: PtLinux}},
			},
		},
		{ // StartNext()
			NewMbrDrive().Partition(PtLinux).StartNext(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux}},
			},
		},
		{ // StartGap() from beginning of free area
			NewMbrDrive().Partition(PtLinux).StartGap(100),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Start: 100}},
			},
		},
		{ // StartGap() from end of free area
			NewMbrDrive().Partition(PtLinux).StartGap(-100),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Start: -100}},
			},
		},
		{ // StartGapKB()
			NewMbrDrive().Partition(PtLinux).StartGapKB(100),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Start: 100 * 2}},
			},
		},
		{ // StartGapMB()
			NewMbrDrive().Partition(PtLinux).StartGapMB(100),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Start: 100 * 2048}},
			},
		},
		{ // StartGapGB()
			NewMbrDrive().Partition(PtLinux).StartGapGB(100),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Start: 100 * 2097152}},
			},
		},
		{ // StartWithinArea() from beginning of whole allocation area
			NewMbrDrive().Partition(PtLinux).StartInArea(50),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Start: 50, startRelativeToArea: true}},
			},
		},
		{ // StartWithinArea() end of whole allocation area
			NewMbrDrive().Partition(PtLinux).StartInArea(-50),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Start: -50, startRelativeToArea: true}},
			},
		},
		{ // StartAbsolute()
			NewMbrDrive().Partition(PtLinux).StartAbsolute(250),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Start: 250, startIsAbsolute: true}},
			},
		},
		{ // StartAbsolute() as sector from end of drive
			NewMbrDrive().Sectors(300).Partition(PtLinux).StartAbsolute(-250),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				NumSectors: 300,
				Partitions: []*Partition{
					{Type: PtLinux, Start: -250, startIsAbsolute: true}},
			},
		},
		{ // StartAbsoluteKB()
			NewMbrDrive().Partition(PtLinux).StartAbsoluteKB(250),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Start: 250 * 2, startIsAbsolute: true}},
			},
		},
		{ // StartAbsoluteMB()
			NewMbrDrive().Partition(PtLinux).StartAbsoluteMB(250),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Start: 250 * 2048, startIsAbsolute: true}},
			},
		},
		{ // StartAbsoluteGB()
			NewMbrDrive().Partition(PtLinux).StartAbsoluteGB(250),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Start: 250 * 2097152,
						startIsAbsolute: true}},
			},
		},
		{ // EndFill()
			NewMbrDrive().Partition(PtLinux).EndFill(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux}},
			},
		},
		{ // EndGap()
			NewMbrDrive().Partition(PtLinux).EndGap(45),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 45}},
			},
		},
		{ // EndGapKB()
			NewMbrDrive().Partition(PtLinux).EndGapKB(45),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 45 * 2}},
			},
		},
		{ // EndGapMB()
			NewMbrDrive().Partition(PtLinux).EndGapMB(45),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 45 * 2048}},
			},
		},
		{ // EndGapGB()
			NewMbrDrive().Partition(PtLinux).EndGapGB(45),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 45 * 2097152}},
			},
		},
		{ // partition Sectors()
			NewMbrDrive().Partition(PtLinux).Sectors(720),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 720, endIsSize: true}},
			},
		},
		{ // partition SizeKB()
			NewMbrDrive().Partition(PtLinux).SizeKB(720),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 720 * 2, endIsSize: true}},
			},
		},
		{ // partition SizeMB()
			NewMbrDrive().Partition(PtLinux).SizeMB(720),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 720 * 2048, endIsSize: true}},
			},
		},
		{ // partition SizeGB()
			NewMbrDrive().Partition(PtLinux).SizeGB(720),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 720 * 2097152, endIsSize: true}},
			},
		},
		{ // EndInArea() from beginning of whole allocation area
			NewMbrDrive().Partition(PtLinux).EndInArea(50),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 50, endRelativeToArea: true}},
			},
		},
		{ // EndInArea() end of whole allocation area
			NewMbrDrive().Partition(PtLinux).EndInArea(-50),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: -50, endRelativeToArea: true}},
			},
		},
		{ // EndAbsoluteKB()
			NewMbrDrive().Partition(PtLinux).EndAbsoluteKB(225),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 225 * 2, endIsAbsolute: true}},
			},
		},
		{ // EndAbsoluteMB()
			NewMbrDrive().Partition(PtLinux).EndAbsoluteMB(225),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 225 * 2048, endIsAbsolute: true}},
			},
		},
		{ // EndAbsoluteGB()
			NewMbrDrive().Partition(PtLinux).EndAbsoluteGB(225),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, End: 225 * 2097152, endIsAbsolute: true}},
			},
		},
		{ // partition Bootable()
			NewMbrDrive().Partition(PtLinux).Bootable(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Attributes: Patt_boot}},
			},
		},
		{ // partition NonMenu()
			NewMbrDrive().Partition(PtLinux).NonMenu(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Attributes: Patt_nonMenu}},
			},
		},
		{ // partition Bootable() NonMenu()
			NewMbrDrive().Partition(PtLinux).Bootable().NonMenu(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Attributes: Patt_boot | Patt_nonMenu}},
			},
		},
		{ // partition Required()
			NewMbrDrive().Partition(PtLinux).Required(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Attributes: Patt_required}},
			},
		},
		{ // partition MS_ReadOnly()
			NewMbrDrive().Partition(PtLinux).MS_ReadOnly(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{{Type: PtLinux, Attributes: Patt_MS_ro}},
			},
		},
		{ // partition MS_Shadow()
			NewMbrDrive().Partition(PtLinux).MS_Shadow(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Attributes: Patt_MS_shadow}},
			},
		},
		{ // partition MS_Hidden()
			NewMbrDrive().Partition(PtLinux).MS_Hidden(),
			Drive{
				SectorSize: defaultSectorSize,
				MbrSignature: DefaultMbrSignature,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{Type: PtLinux, Attributes: Patt_MS_hidden}},
			},
		},
	} {
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		testDriveStruct(tp, test.want, test.setup)
	}
}


func Test_drivePreparation(t *testing.T) {
	for i, test := range []struct{setup, want Drive} {
		{ // MBR drive of defined size without partitions
			NewMbrDrive().SizeKB(500),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 1000,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 1,
				DataEndLBA: 999,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4),
						},
					},
					{
						startLBA: 1,
						endLBA: 999,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 1,
									endLBA: 999,
									segtype: st_free,
								},
							},
						},
					},
				},
			},
		},
		{ // MBR drive with single partition
			NewMbrDrive().SizeKB(500).
				Partition(PtLinux).MBR(1),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 1000,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 1,
				DataEndLBA: 999,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						MbrNumber: 1,
						partX: 0,
						Start: 1,
						End: 999,
						Type: PtLinux,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4, 1, 0),
						},
					},
					{
						startLBA: 1,
						endLBA: 999,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 1,
									endLBA: 999,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
							},
						},
					},
				},
			},
		},
		{ // GPT drive with single partition
			NewGptDrive().SizeKB(500).
				Partition(PtLinux).GPT(1),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 1000,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 34,
				DataEndLBA: 966,
				UseGPT: true,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						GptNumber: 1,
						partX: 0,
						Start: 34,
						End: 966,
						Type: PtLinux,
						UUID: DefaultPartUUID1,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4),
						},
					},
					{
						startLBA: 1,
						endLBA: 33,
						segtype: st_gpt,
						data: &gptData{
							partitions:
								mkTestPartitionVector(128, 1, 0),
							numSectors: 33,
						},
					},
					{
						startLBA: 34,
						endLBA: 966,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 34,
									endLBA: 966,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
							},
						},
					},
					{
						startLBA: 967,
						endLBA: 999,
						segtype: st_gpt,
						data: &gptData{
							partitions:
								mkTestPartitionVector(128, 1, 0),
							numSectors: 33,
						},
					},
				},
			},
		},
		{ // GPT drive with single partition and explicit UUID
			NewGptDrive().SizeKB(500).
				Partition(PtLinux).GPT(1).
				  GUID("36b2c331-b1c6-8718-556e-f3717a2d3441"),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 1000,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 34,
				DataEndLBA: 966,
				UseGPT: true,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						GptNumber: 1,
						partX: 0,
						Start: 34,
						End: 966,
						Type: PtLinux,
						UUID: "36b2c331-b1c6-8718-556e-f3717a2d3441",
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4),
						},
					},
					{
						startLBA: 1,
						endLBA: 33,
						segtype: st_gpt,
						data: &gptData{
							partitions:
								mkTestPartitionVector(128, 1, 0),
							numSectors: 33,
						},
					},
					{
						startLBA: 34,
						endLBA: 966,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 34,
									endLBA: 966,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
							},
						},
					},
					{
						startLBA: 967,
						endLBA: 999,
						segtype: st_gpt,
						data: &gptData{
							partitions:
								mkTestPartitionVector(128, 1, 0),
							numSectors: 33,
						},
					},
				},
			},
		},
		{ // GPT drive with two partitions and a protective MBR
			NewGptDrive().SizeKB(500).
				Partition(PtLinux).GPT(1).SizeKB(400).
				Partition(PtLinuxSwap).GPT(2).
				Partition(PtProtective).MBR(1),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 1000,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 34,
				DataEndLBA: 966,
				UseGPT: true,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						GptNumber: 1,
						partX: 0,
						Start: 34,
						End: 833,
						Type: PtLinux,
						UUID: DefaultPartUUID1,
						endIsSize: true,
					},
					{
						GptNumber: 2,
						partX: 1,
						Start: 834,
						End: 966,
						Type: PtLinuxSwap,
						UUID: DefaultPartUUID2,
					},
					{
						MbrNumber: 1,
						partX: 2,
						Start: 1,
						End: 999,
						Type: PtProtective,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4, 1, 2),
						},
					},
					{
						startLBA: 1,
						endLBA: 33,
						segtype: st_gpt,
						data: &gptData{
							partitions: mkTestPartitionVector(128,
								1, 0, 2, 1),
							numSectors: 33,
						},
					},
					{
						startLBA: 34,
						endLBA: 966,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 34,
									endLBA: 833,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
								{
									startLBA: 834,
									endLBA: 966,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 1,
									},
								},
							},
						},
					},
					{
						startLBA: 967,
						endLBA: 999,
						segtype: st_gpt,
						data: &gptData{
							partitions: mkTestPartitionVector(128,
								1, 0, 2, 1),
							numSectors: 33,
						},
					},
				},
			},
		},
		{ // Unbounded MBR drive with two partitions
			NewMbrDrive().Signature(0x31415927).
				Partition(PtLinux).MBR(2).StartAbsoluteKB(300).SizeKB(300).
				Partition(PtLinuxSwap).MBR(1),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 1200,
				MbrSignature: 0x31415927,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 1,
				DataEndLBA: 1199,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						MbrNumber: 2,
						partX: 0,
						Start: 600,
						End: 1199,
						Type: PtLinux,
						startIsAbsolute: true,
						endIsSize: true,
					},
					{
						MbrNumber: 1,
						partX: 1,
						Start: 1,
						End: 599,
						Type: PtLinuxSwap,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4,
								1, 1, 2, 0),
						},
					},
					{
						startLBA: 1,
						endLBA: 1199,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 1,
									endLBA: 599,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 1,
									},
								},
								{
									startLBA: 600,
									endLBA: 1199,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
							},
						},
					},
				},
			},
		},
		{ // MBR drive with an empty extended partition
			NewMbrDrive().SizeKB(400).
				Partition(PtLinuxSwap).MBR(1).SizeKB(50).
				Partition(PtLinux).MBR(2).SizeKB(100).
				Partition(PtExtendedLBA).MBR(3),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 800,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 1,
				DataEndLBA: 799,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						MbrNumber: 1,
						partX: 0,
						Start: 1,
						End: 100,
						Type: PtLinuxSwap,
						endIsSize: true,
					},
					{
						MbrNumber: 2,
						partX: 1,
						Start: 101,
						End: 300,
						Type: PtLinux,
						endIsSize: true,
					},
					{
						MbrNumber: 3,
						partX: 2,
						Start: 301,
						End: 799,
						Type: PtExtendedLBA,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4,
								1, 0, 2, 1, 3, 2),
						},
					},
					{
						startLBA: 1,
						endLBA: 799,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 1,
									endLBA: 100,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
								{
									startLBA: 101,
									endLBA: 300,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 1,
									},
								},
								{
									startLBA: 301,
									endLBA: 799,
									segtype: st_extended,
									partInfo: &Partition{
										partX: 2,
									},
									data: &allocatorType{
									  partType: PtExtendedLBA,
									  segments: []segment{
									      {
									         startLBA: 301,
										 endLBA: 301,
										 segtype: st_embr,
										 data: &embrData{},
									      },
									      {
									         startLBA: 302,
										 endLBA: 799,
										 segtype: st_free,
									      },
									  },
								  	},
								
								},
							},
						},
					},
				},
			},
		},
		{ // MBR drive with an partial extended partition
			NewMbrDrive().SizeKB(400).
				Partition(PtLinuxSwap).MBR(1).SizeKB(50).
				Partition(PtLinux).MBR(2).SizeKB(100).
				Partition(PtExtendedLBA).MBR(3).
				Partition(PtLinux).MBR(5).Sectors(100),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 800,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 1,
				DataEndLBA: 799,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						MbrNumber: 1,
						partX: 0,
						Start: 1,
						End: 100,
						Type: PtLinuxSwap,
						endIsSize: true,
					},
					{
						MbrNumber: 2,
						partX: 1,
						Start: 101,
						End: 300,
						Type: PtLinux,
						endIsSize: true,
					},
					{
						MbrNumber: 3,
						partX: 2,
						Start: 301,
						End: 799,
						Type: PtExtendedLBA,
					},
					{
						MbrNumber: 5,
						partX: 3,
						Start: 302,
						End: 401,
						Type: PtLinux,
						endIsSize: true,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4,
								1, 0, 2, 1, 3, 2),
						},
					},
					{
						startLBA: 1,
						endLBA: 799,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 1,
									endLBA: 100,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
								{
									startLBA: 101,
									endLBA: 300,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 1,
									},
								},
								{
									startLBA: 301,
									endLBA: 799,
									segtype: st_extended,
									partInfo: &Partition{
										partX: 2,
									},
									data: &allocatorType{
									  partType: PtExtendedLBA,
									  segments: []segment{
									      {
									         startLBA: 301,
										 endLBA: 301,
										 segtype: st_embr,
										 data: &embrData{
										   dataPartition:
										     &Partition{
										       partX: 3},
										   nextEmbrLBA: 402,
										 },
									      },
									      {
										 startLBA: 302,
										 endLBA: 401,
										 segtype:
										   st_partition,
										 partInfo:
										   &Partition{
									 	     partX: 3},
									      },
									      {
										 startLBA: 402,
										 endLBA: 402,
										 segtype: st_embr,
										 data: &embrData{},
									      },
									      {
									         startLBA: 403,
										 endLBA: 799,
										 segtype: st_free,
									      },
									  },
								  	},
								
								},
							},
						},
					},
				},
			},
		},
		{ // MBR drive with a filled extended partition
			NewMbrDrive().SizeKB(400).
				Partition(PtLinuxSwap).MBR(1).SizeKB(50).
				Partition(PtLinux).MBR(2).SizeKB(100).
				Partition(PtExtendedLBA).MBR(3).
				Partition(PtLinux).MBR(5).Sectors(100).
				Partition(PtNTFS).MBR(6),
			Drive{
				SectorSize: defaultSectorSize,
				NumSectors: 800,
				MbrSignature: DefaultMbrSignature,
				Heads: 255,
				SectorsPerTrack: 63,
				DataStartLBA: 1,
				DataEndLBA: 799,
				GptRevision: "1.0",
				GptHeaderSize: 92,
				DiskGUID: DefaultDiskGUID,
				NumPartTableEntries: 128,
				partAlignSectors: 1,
				PartTableEntrySize: 128,
				Partitions: []*Partition{
					{
						MbrNumber: 1,
						partX: 0,
						Start: 1,
						End: 100,
						Type: PtLinuxSwap,
						endIsSize: true,
					},
					{
						MbrNumber: 2,
						partX: 1,
						Start: 101,
						End: 300,
						Type: PtLinux,
						endIsSize: true,
					},
					{
						MbrNumber: 3,
						partX: 2,
						Start: 301,
						End: 799,
						Type: PtExtendedLBA,
					},
					{
						MbrNumber: 5,
						partX: 3,
						Start: 302,
						End: 401,
						Type: PtLinux,
						endIsSize: true,
					},
					{
						MbrNumber: 6,
						partX: 4,
						Start: 403,
						End: 799,
						Type: PtNTFS,
					},
				},
				segments: []segment{
					{
						startLBA: 0,
						endLBA: 0,
						segtype: st_mbr,
						data: &mbrData{
							partitions: mkTestPartitionVector(4,
								1, 0, 2, 1, 3, 2),
						},
					},
					{
						startLBA: 1,
						endLBA: 799,
						segtype: st_dataArea,
						data: &allocatorType{
							segments: []segment {
								{
									startLBA: 1,
									endLBA: 100,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 0,
									},
								},
								{
									startLBA: 101,
									endLBA: 300,
									segtype: st_partition,
									partInfo: &Partition{
										partX: 1,
									},
								},
								{
									startLBA: 301,
									endLBA: 799,
									segtype: st_extended,
									partInfo: &Partition{
										partX: 2,
									},
									data: &allocatorType{
									  partType: PtExtendedLBA,
									  segments: []segment{
									      {
									         startLBA: 301,
										 endLBA: 301,
										 segtype: st_embr,
										 data: &embrData{
										   dataPartition:
										     &Partition{
										       partX: 3},
										   nextEmbrLBA: 402,
										   nextEmbrSize:
										     398,
										 },
									      },
									      {
										 startLBA: 302,
										 endLBA: 401,
										 segtype:
										   st_partition,
										 partInfo:
										   &Partition{
									 	     partX: 3},
									      },
									      {
										 startLBA: 402,
										 endLBA: 402,
										 segtype: st_embr,
										 data: &embrData{
										   dataPartition:
										     &Partition{
										       partX: 4},
										 },
									      },
									      {
									         startLBA: 403,
										 endLBA: 799,
										 segtype:
										   st_partition,
										 partInfo:
										   &Partition{
										     partX: 4},
									      },
									  },
								  	},
								
								},
							},
						},
					},
				},
			},
		},
	} {
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		drive, err := test.setup.Prepare()
		if err != nil {
			t.Error(err)
		}
		testDriveStruct(tp, test.want, drive)
	}
}

