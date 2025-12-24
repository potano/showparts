// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package coders

import (
	"os"
	"testing"
)

func Test_sector0(t *testing.T) {
	buf := make([]byte, 512)
	for _, f := range []struct{file string; s0 Sector0} {
		// sample1: MBR w/ extlinux on EXT2 boot partition mounting root on LVM
		{"sample1.img", Sector0{false, false, 0x908633DB, 4, []MBR_entry{
			MBR_entry{1, 0x83, true, MBR_CHS{0, 32, 33}, MBR_CHS{130, 170, 40},
				2048, 2097152},
			MBR_entry{2, 0x82, false, MBR_CHS{130, 170, 41}, MBR_CHS{151, 0, 41},
				2099200, 16777216},
			MBR_entry{3, 0x8E, false, MBR_CHS{151, 0, 42}, MBR_CHS{769, 80, 63},
				18876416, 1934648752}}}},
		// sample2: Hybrid MBR+GPT dual-mode Grub multiboot USB stick
		{"sample2.img", Sector0{true, false, 0, 4, []MBR_entry{
			MBR_entry{1, 0xEE, false, MBR_CHS{0, 0, 2}, MBR_CHS{1023, 255, 63},
				1, 121143295}}}},
		// sample3: GPT dual-mode Grub for x86 OpenWRT
		{"sample3.img", Sector0{true, false, 0x4C5AF05C, 4, []MBR_entry{
			MBR_entry{1, 0xEE, false, MBR_CHS{0, 0, 2}, MBR_CHS{15, 99, 38},
				1, 246303}}}},
		// sample4: GPT 4096-byte sectors
		{"sample4.img", Sector0{true, false, 0x00000000, 4, []MBR_entry{
			MBR_entry{1, 0xEE, false, MBR_CHS{0, 0, 2}, MBR_CHS{1023, 255, 63},
				1, 246303}}}},
	} {
		fh, err := os.Open(f.file)
		if err != nil {
			t.Errorf("Failed to open %s: %s", f.file, err)
		}
		_, err = fh.Read(buf)
		if err != nil {
			t.Errorf("Error reading %s: %s", f.file, err)
		}
		fh.Close()
		s0, err := DecodeSector0(buf)
		if err != nil {
			t.Errorf("Decoder error: %s", err)
		}
		if s0.IsProtectiveMBR != f.s0.IsProtectiveMBR {
			t.Errorf("%s: expected IsProtectiveMBR=%t", f.file, f.s0.IsProtectiveMBR)
		}
		if s0.IsCopyProtected != f.s0.IsCopyProtected {
			t.Errorf("%s: expected IsCopyProtected=%t", f.file, f.s0.IsCopyProtected)
		}
		if s0.Signature != f.s0.Signature {
			t.Errorf("%s: expected Signature %08X, got %08X", f.file,
				f.s0.Signature, s0.Signature)
		}
		if s0.PartitionTableCapacity != f.s0.PartitionTableCapacity {
			t.Errorf("%s: expected PartitionTableCapacity %d, got %d", f.file,
				f.s0.PartitionTableCapacity, s0.PartitionTableCapacity)
		}
		if len(s0.Partitions) != len(f.s0.Partitions) {
			t.Errorf("%s: expected %d partitions; got %d", f.file,
				len(f.s0.Partitions), len(s0.Partitions))
		}
		for i, p := range s0.Partitions {
			q := f.s0.Partitions[i]
			index := q.Index
			if p.Index != q.Index {
				t.Errorf("%s defined partition %d: expected index %d; got %d",
					f.file, i, index, p.Index)
			}
			if p.Type != q.Type {
				t.Errorf("%s partition %d: expected type %02X, got %02X\n",
					f.file, index, q.Type, p.Type)
			}
			if p.Boot != q.Boot {
				t.Errorf("%s partition %d: expected bootable=%t\n",
					f.file, index, q.Boot)
			}
			if p.Start_CHS.Cylinder != q.Start_CHS.Cylinder ||
					p.Start_CHS.Head != q.Start_CHS.Head ||
					p.Start_CHS.Sector != q.Start_CHS.Sector {
				t.Errorf("%s partition %d: expected Start CHS (%d, %d, %d), " +
					"got (%d, %d, %d)", f.file, index, q.Start_CHS.Cylinder,
					q.Start_CHS.Head, q.Start_CHS.Sector, p.Start_CHS.Cylinder,
					p.Start_CHS.Head, p.Start_CHS.Sector)
			}
			if p.End_CHS.Cylinder != q.End_CHS.Cylinder ||
					p.End_CHS.Head != q.End_CHS.Head ||
					p.End_CHS.Sector != q.End_CHS.Sector {
				t.Errorf("%s partition %d: expected End CHS (%d, %d, %d), " +
					"got (%d, %d, %d)", f.file, index, q.End_CHS.Cylinder,
					q.End_CHS.Head, q.End_CHS.Sector, p.End_CHS.Cylinder,
					p.End_CHS.Head, p.End_CHS.Sector)
			}
		}
	}
}


func Test_GPTHeader_decode(t *testing.T) {
	buf := make([]byte, 16896)
	for _, f := range []struct{file string; msg string; gpth GPT_Header} {
		{"sample1.img", "not a GPT", GPT_Header{}},
		{"sample2.img", "", GPT_Header{512, "1.0", 121143295, 2048, 121143262,
			"F34DA419-B3E7-4AFD-B3D9-3A1C4FCA664A", 2, 128, 128, 0x3F2ACDBF,
			16384, 32}},
		{"sample3.img", "", GPT_Header{512, "1.0", 246304, 34, 246271,
			"4C5AF05C-D0CB-83ED-2C0F-30276DC7A100", 2, 128, 128, 0x0FFF1805,
			16384, 32}},
		{"sample4.img", "", GPT_Header{4096, "1.0", 13107199, 256, 13107194,
			"EF1FCE08-729D-3746-AA79-2B78034DAFA9", 2, 128, 128, 0xADA5CC1C,
			16384, 4}},
	} {
		fh, err := os.Open(f.file)
		if err != nil {
			t.Errorf("Failed to open %s: %s", f.file, err)
		}
		_, err = fh.Read(buf)
		if err != nil {
			t.Errorf("Error reading %s: %s", f.file, err)
		}
		fh.Close()
		got, err := DecodeGPT_Header(buf, 0)
		if len(f.msg) > 0 {
			if err == nil {
				t.Errorf("%s: Expected error %s; got no error", f.file, f.msg)
			}
			if f.msg != err.Error() {
				t.Errorf("%s: Expected error %s; got %s", f.file, f.msg, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: Got error %s", f.file, err)
		}
		want := f.gpth
		if got.SectorSize != want.SectorSize {
			t.Errorf("%s: Wanted sector size %d; got %d", f.file, want.SectorSize,
				got.SectorSize)
		}
		if got.RevisionNumber != want.RevisionNumber {
			t.Errorf("%s: Wanted revision number %s; got %s", f.file,
				want.RevisionNumber, got.RevisionNumber)
		}
		if got.BackupHeaderLBA != want.BackupHeaderLBA {
			t.Errorf("%s: Wanted backup-header LBA %d; got %d", f.file,
				want.BackupHeaderLBA, got.BackupHeaderLBA)
		}
		if got.FirstUsableLBA != want.FirstUsableLBA {
			t.Errorf("%s: Wanted first usable LBA %d; got %d", f.file,
				want.FirstUsableLBA, got.FirstUsableLBA)
		}
		if got.LastUsableLBA != want.LastUsableLBA {
			t.Errorf("%s: Wanted last usable LBA %d; got %d", f.file,
				want.LastUsableLBA, got.LastUsableLBA)
		}
		if got.DiskGUID != want.DiskGUID {
			t.Errorf("%s: Wanted disk GUID %s; got %s", f.file,
				want.DiskGUID, got.DiskGUID)
		}
		if got.PartitionTableLBA != want.PartitionTableLBA {
			t.Errorf("%s: Wanted partition-table LBA %d; got %d", f.file,
				want.PartitionTableLBA, got.PartitionTableLBA)
		}
		if got.PartitionTableCapacity != want.PartitionTableCapacity {
			t.Errorf("%s: Wanted partition-table capacity %d; got %d", f.file,
				want.PartitionTableCapacity, got.PartitionTableCapacity)
		}
		if got.PartitionTableEntrySize != want.PartitionTableEntrySize {
			t.Errorf("%s: Wanted partition-table entry size %d; got %d", f.file,
				want.PartitionTableEntrySize, got.PartitionTableEntrySize)
		}
		if got.PartitionTableCRC != want.PartitionTableCRC {
			t.Errorf("%s: Wanted partition-table CRC %X; got %X", f.file,
				want.PartitionTableCRC, got.PartitionTableCRC)
		}
		if got.PartitionTableSizeBytes != want.PartitionTableSizeBytes {
			t.Errorf("%s: Wanted partition-table size %d bytes; got %d", f.file,
				want.PartitionTableSizeBytes, got.PartitionTableSizeBytes)
		}
		if got.PartitionTableSizeSectors != want.PartitionTableSizeSectors {
			t.Errorf("%s: Wanted partition-table size %d sectors; got %d", f.file,
				want.PartitionTableSizeSectors, got.PartitionTableSizeSectors)
		}
	}
}


type testcasePartition struct {
	index int; typeCode uint16; typeGUID, partUUID string; startLBA, endLBA uint64;
	sizeSectors, sizeBytes uint; attributes uint64; name string
}

func checkPartition(t *testing.T, file string, i int, want testcasePartition, got Partition) {
	t.Helper()
	if got.Index != want.index {
		t.Errorf("%s found partition %d: expected index %d; got %d", file, i,
			want.index, got.Index)
	}
	if got.TypeCode != want.typeCode {
		t.Errorf("%s partition %d: expected type code %X, got %X", file, i,
			want.typeCode, got.TypeCode)
	}
	if len(want.typeGUID) == GUIDLength {
		decoded := got.TypeGUID.Decode()
		if decoded != want.typeGUID {
			t.Errorf("%s partition %d: expected type GUID %s; got %s", file,
				got.Index, want.typeGUID, decoded)
		}
	} else if len(want.typeGUID) == 0 {
		if !got.TypeGUID.IsZero() {
			t.Errorf("%s partition %d: expected zero type GUID; got %s", file,
				got.Index, got.TypeGUID.Decode())
		}
	} else {
		t.Errorf("test case has invalid GUID length %d in '%s'", len(want.typeGUID),
			want.typeGUID)
		t.Fail()
	}
	if got.PartUUID != want.partUUID {
		t.Errorf("%s partition %d: expected partition unique GUID %s; got %s", file,
			got.Index, want.partUUID, got.PartUUID)
	}
	if got.StartLBA != want.startLBA {
		t.Errorf("%s partition %d: expected start LBA %d; got %d", file, i,
			want.startLBA, got.StartLBA)
	}
	if got.EndLBA != want.endLBA {
		t.Errorf("%s partition %d: expected end LBA %d; got %d", file, i,
			want.endLBA, got.EndLBA)
	}
	if got.SizeSectors != want.sizeSectors {
		t.Errorf("%s partition %d: expected %d sectors; got %d", file, i,
			want.sizeSectors, got.SizeSectors)
	}
	if got.SizeBytes != want.sizeBytes {
		t.Errorf("%s partition %d: expected %d bytes; got %d", file, i,
			want.sizeBytes, got.SizeBytes)
	}
	if got.Attributes != want.attributes {
		t.Errorf("%s partition %d: expected attributes %d; got %d", file, i,
			want.attributes, got.Attributes)
	}
	if got.Name != want.name {
		t.Errorf("%s partition %d: expected name %s; got %s", file, i, want.name, got.Name)
	}
}


func Test_MBRPartition(t *testing.T) {
	buf := make([]byte, 512)
	for _, f := range []struct{file string; sectorSize int; parts []testcasePartition} {
		{"sample1.img", 512, []testcasePartition {
			{1, 0x83, "", "908633db-01", 2048, 2099199, 2097152, 1073741824, 0, ""},
			{2, 0x82, "", "908633db-02", 2099200, 18876415, 16777216, 8589934592,
				0, ""},
			{3, 0x8e, "", "908633db-03", 18876416, 1953525167, 1934648752,
				990540161024, 0, ""}}},
		{"sample2.img", 512, []testcasePartition {
			{1, 0xee, "", "00000000-01", 1, 121143295, 121143295, 62025367040, 0, ""}}},
		{"sample3.img", 512, []testcasePartition {
			{1, 0xee, "", "4c5af05c-01", 1, 246303, 246303, 126107136, 0, ""}}},
		{"sample4.img", 4096, []testcasePartition {
			{1, 0xee, "", "00000000-01", 1, 13107199, 13107199, 53687087104, 0, ""}}},
	} {
		fh, err := os.Open(f.file)
		if err != nil {
			t.Errorf("Failed to open %s: %s", f.file, err)
		}
		_, err = fh.Read(buf)
		if err != nil {
			t.Errorf("Error reading %s: %s", f.file, err)
		}
		fh.Close()
		mbr, err := DecodeSector0(buf)
		if err != nil {
			t.Errorf("%s: %s", f.file, err)
		}
		parts := mbr.DecodePartitionTable(f.sectorSize)
		if len(parts) != len(f.parts) {
			t.Errorf("%s: expected %d partitions; got %d", f.file, len(f.parts),
				len(parts))
			continue
		}
		for i, got := range parts {
			want := f.parts[i]
			checkPartition(t, f.file, i, want, got)
		}
	}
}


func Test_GPTPartition(t *testing.T) {
	buf := make([]byte, 128 * 256 + 8192)
	for _, f := range []struct{file string; parts []testcasePartition} {
		{"sample2.img", []testcasePartition {
			{1, 0xef02, "21686148-6449-6E6F-744E-656564454649",
				"F7A84CAA-EC9B-4B7B-B3CA-419270F6B487",
				2048, 4095, 2048, 1048576, 0x6, ""},
			{2, 0xef00, "C12A7328-F81F-11D2-BA4B-00A0C93EC93B",
				"12A643EA-6BCC-49B1-8546-12635B646E01",
				4096, 135167, 131072, 67108864, 0, ""},
			{3, 0x8300, "0FC63DAF-8483-4772-8E79-3D69D8477DE4",
				"F83FAE75-260B-484B-9355-2A634BC9E4DB",
				135168, 121141247, 121006080, 61955112960, 0, ""},
		}},
		{"sample3.img", []testcasePartition {
			{1, 0x8300, "0FC63DAF-8483-4772-8E79-3D69D8477DE4",
				"4C5AF05C-D0CB-83ED-2C0F-30276DC7A101",
				512, 33279, 32768, 16777216, 0x4, ""},
			{2, 0x8300, "0FC63DAF-8483-4772-8E79-3D69D8477DE4",
				"4C5AF05C-D0CB-83ED-2C0F-30276DC7A102",
				33280, 246271, 212992, 109051904, 0, ""},
			{128, 0xef02, "21686148-6449-6E6F-744E-656564454649",
				"4C5AF05C-D0CB-83ED-2C0F-30276DC7A180",
				34, 511, 478, 244736, 0, ""},
		}},
		{"sample4.img", []testcasePartition {
			{1, 0xef00, "C12A7328-F81F-11D2-BA4B-00A0C93EC93B",
				"B08F1B10-D250-EF45-AF57-3FB508E3799C",
				256, 5375, 5120, 20971520, 0, ""},
			{2, 0x8300, "0FC63DAF-8483-4772-8E79-3D69D8477DE4",
				"838B2D41-E142-EB4C-A752-DB81EB18DC16",
				5376, 13106943, 13101568, 53664022528, 0, ""},
		}},
	} {
		fh, err := os.Open(f.file)
		if err != nil {
			t.Errorf("Failed to open %s: %s", f.file, err)
		}
		_, err = fh.Read(buf)
		if err != nil {
			t.Errorf("Error reading %s: %s", f.file, err)
		}
		fh.Close()
		gpth, err := DecodeGPT_Header(buf, 0)
		if err != nil {
			t.Errorf("%s: %s", f.file, err)
		}
		offset := int(gpth.PartitionTableLBA) * gpth.SectorSize
		tlen := int(gpth.PartitionTableSizeBytes)
		if offset + tlen > len(buf) {
			t.Errorf("%s: unanticipated overlong buffer requirement %d", f.file,
				offset + tlen)
			t.Fail()
		}
		parts, err := gpth.DecodePartitionTable(buf[offset:offset + tlen])
		if err != nil {
			t.Errorf("%s: decoding partitions: %s", f.file, err)
		}
		if len(parts) != len(f.parts) {
			t.Errorf("%s: expected %d partitions; got %d", f.file, len(f.parts),
				len(parts))
			continue
		}
		for i, got := range parts {
			want := f.parts[i]
			checkPartition(t, f.file, i, want, got)
		}
	}
}


func Test_GUID_Encoder(t *testing.T) {
	for _, f := range []struct{guid string; msg string; enc BinaryGUID} {
		{"F83FAE75-260B-484B-9355-2A634BC9E4DB", "",
			BinaryGUID{0x75, 0xae, 0x3f, 0xf8, 0x0b, 0x26, 0x4b, 0x48,
				   0x93, 0x55, 0x2a, 0x63, 0x4b, 0xc9, 0xe4, 0xdb}},
		{"f83fae75-260b-484b-9355-2a634bc9e4db", "",
			BinaryGUID{0x75, 0xae, 0x3f, 0xf8, 0x0b, 0x26, 0x4b, 0x48,
				   0x93, 0x55, 0x2a, 0x63, 0x4b, 0xc9, 0xe4, 0xdb}},
		{"F83FAE75-260B-484B-9355-2A634BC9E4DBC",	// overlong
			"F83FAE75-260B-484B-9355-2A634BC9E4DBC: bad format", BinaryGUID{}},
		{"F83FAE75-260B-484B-9355-2A634BC9E4D",		// too short
			"F83FAE75-260B-484B-9355-2A634BC9E4D: bad format", BinaryGUID{}},
		{"F83FAE75-260B-484B-9355=2A634BC9E4DB",	// no fourth hyphen
			"F83FAE75-260B-484B-9355=2A634BC9E4DB: bad format", BinaryGUID{}},
		{"F83FAZG5-260B-484B-9355-2A634BC9E4DB",	// nom-hex digit: too large
			"F83FAZG5-260B-484B-9355-2A634BC9E4DB: bad format", BinaryGUID{}},
		{"F83FA7G5-260B-484B-9355-2A634BC9E4DB",	// nom-hex digit: too large
			"F83FA7G5-260B-484B-9355-2A634BC9E4DB: bad format", BinaryGUID{}},
		{"F83FA7@5-260B-484B-9355-2A634BC9E4DB",	// nom-hex digit: middling
			"F83FA7@5-260B-484B-9355-2A634BC9E4DB: bad format", BinaryGUID{}},
		{"F83FA7/5-260B-484B-9355-2A634BC9E4DB",	// nom-hex digit: too small
			"F83FA7/5-260B-484B-9355-2A634BC9E4DB: bad format", BinaryGUID{}},
	} {
		got, err := EncodeBinaryGUID(f.guid)
		if len(f.msg) > 0 {
			if err == nil {
				t.Errorf("%s: expected error %s", f.guid, f.msg)
			} else if f.msg != err.Error() {
				t.Errorf("%s: expected error %s, got %s", f.guid, f.msg, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error %s", f.guid, err)
		}
		for i, v := range f.enc {
			if v != got[i] {
				t.Errorf("%s: wanted %X; got %X", f.guid, f.enc, got)
			}
		}
	}
}

