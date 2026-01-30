// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package samplemaker

import (
        "os"
	"os/exec"
        "fmt"
	"testing"
)


const write_test_image_filename = "test.img"


func Test_fullWrites(t *testing.T) {
	for i, test := range []struct{dr Drive; dump, verif string} {
		{ // Normal MBR drive
			NewMbrDrive().Sectors(1000).
				Partition(PtLinux).Sectors(700).MBR(1).
				Partition(PtLinuxSwap).MBR(2),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512

test.img1 : start=           1, size=         700, type=83
test.img2 : start=         701, size=         299, type=82
`,
			`test.img:
No errors detected.
`,
		},
		{ // MBR drive with two partitions in full extended partition
			NewMbrDrive().Sectors(1000).
				Partition(PtLinux).Sectors(50).MBR(1).Bootable().
				Partition(PtExtendedLBA).MBR(2).
				Partition(PtLinux).Sectors(500).MBR(5).
				Partition(PtLinuxSwap).MBR(6),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512

test.img1 : start=           1, size=          50, type=83, bootable
test.img2 : start=          51, size=         949, type=f
test.img5 : start=          52, size=         500, type=83
test.img6 : start=         553, size=         447, type=82
`,
			`test.img:
No errors detected.
`,
		},
		{ // MBR drive with two partitions in not-completely full extended partition
			NewMbrDrive().Sectors(1000).
				Partition(PtLinux).Sectors(50).MBR(1).Bootable().
				Partition(PtExtendedLBA).MBR(2).
				Partition(PtLinux).Sectors(500).MBR(5).
				Partition(PtLinuxSwap).Sectors(200).MBR(6),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512

test.img1 : start=           1, size=          50, type=83, bootable
test.img2 : start=          51, size=         949, type=f
test.img5 : start=          52, size=         500, type=83
test.img6 : start=         553, size=         200, type=82
`,
			`test.img:
No errors detected.
Remaining 247 unallocated 512-byte sectors.
`,
		},
		{ // MBR drive with three partitions full extended partition
			NewMbrDrive().Sectors(1000).
				Partition(PtLinux).Sectors(50).MBR(1).Bootable().
				Partition(PtExtendedLBA).MBR(2).
				Partition(PtLinux).Sectors(500).MBR(5).
				Partition(PtLinuxSwap).Sectors(200).MBR(6).
				Partition(PtFAT16).MBR(7),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512

test.img1 : start=           1, size=          50, type=83, bootable
test.img2 : start=          51, size=         949, type=f
test.img5 : start=          52, size=         500, type=83
test.img6 : start=         553, size=         200, type=82
test.img7 : start=         754, size=         246, type=6
`,
			`test.img:
No errors detected.
`,
		},
		{ // MBR drive with three partitions full extended partition at 4K alignment
			NewMbrDrive().Sectors(1000).Align4KB().
				Partition(PtLinux).Sectors(50).MBR(1).Bootable().
				Partition(PtExtendedLBA).MBR(2).
				Partition(PtLinux).Sectors(500).MBR(5).
				Partition(PtLinuxSwap).Sectors(200).MBR(6).
				Partition(PtFAT16).MBR(7),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512

test.img1 : start=           8, size=          50, type=83, bootable
test.img2 : start=          64, size=         936, type=f
test.img5 : start=          65, size=         500, type=83
test.img6 : start=         568, size=         200, type=82
test.img7 : start=         768, size=         232, type=6
`,
			`test.img:
No errors detected.
Remaining 7 unallocated 512-byte sectors.
`,
		},
		{ // GPT drive with a protective MBR
			NewGptDrive().Sectors(1000).
				Partition(PtLinux).Sectors(700).GPT(1).
				Partition(PtLinuxSwap).GPT(2).
				Partition(PtProtective).MBR(1),
			`label: gpt
label-id: 12345678-1234-1234-1234-123456789ABC
device: test.img
unit: sectors
first-lba: 34
last-lba: 966
grain: 512
sector-size: 512

test.img1 : start=          34, size=         700, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, uuid=43138D8D-22E5-9C8D-8B71-4A77C149C682
test.img2 : start=         734, size=         233, type=0657FD6D-A4AB-43C4-84E5-0933C84B4F4F, uuid=CEA8538D-4B6E-8123-0242-C0FC744ADD24
`,
			`test.img:
No errors detected.
Header version: 1.0
Using 2 out of 128 partitions.
A total of 0 free sectors is available in 0 segments (the largest is 0 B).
`,
		},
		{ // GPT drive with a protective MBR and 64K partition alignment
			NewGptDrive().Sectors(1000).Align64KB().
				Partition(PtLinux).Sectors(700).GPT(1).
				Partition(PtLinuxSwap).GPT(2).
				Partition(PtProtective).MBR(1),
			`label: gpt
label-id: 12345678-1234-1234-1234-123456789ABC
device: test.img
unit: sectors
first-lba: 128
last-lba: 966
grain: 512
sector-size: 512

test.img1 : start=         128, size=         700, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, uuid=43138D8D-22E5-9C8D-8B71-4A77C149C682
test.img2 : start=         896, size=          71, type=0657FD6D-A4AB-43C4-84E5-0933C84B4F4F, uuid=CEA8538D-4B6E-8123-0242-C0FC744ADD24
`,
			`test.img:
No errors detected.
Header version: 1.0
Using 2 out of 128 partitions.
A total of 68 free sectors is available in 1 segment.
`,
		},
		{ // GPT drive with an empty MBR.
		  // Unfortunately this fools sfdisk into treating drive as having a DOS disklabel
		  // gdisk does detect the GPT disklabel but unfortunately enters interactive mode
			NewGptDrive().Sectors(1000).
				Partition(PtLinux).Sectors(700).GPT(1).
				Partition(PtLinuxSwap).GPT(2),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512
`,
			`test.img:
No errors detected.
Remaining 999 unallocated 512-byte sectors.
`,
		},
		{ // UEFI-compliant hybrid MBR drive
			NewMbrDrive().Sectors(1000).
				Partition(PtLinuxBoot).Sectors(20).Bootable().MBR(1).
				Partition(PtESP).Sectors(76).MBR(2).
				Partition(PtLinux).Sectors(700).MBR(3).
				Partition(PtLinuxSwap).MBR(4),
			`label: dos
label-id: 0x12345678
device: test.img
unit: sectors
grain: 512
sector-size: 512

test.img1 : start=           1, size=          20, type=ea, bootable
test.img2 : start=          21, size=          76, type=ef
test.img3 : start=          97, size=         700, type=83
test.img4 : start=         797, size=         203, type=82
`,
			`test.img:
No errors detected.
`,
		},
		{ // UEFI-compliant hybrid GPT drive using hybrid MBR
			NewGptDrive().Sectors(1000).
				Partition(PtLinuxBoot).Sectors(20).Bootable().NonMenu().GPT(1).
				Partition(PtESP).Sectors(76).GPT(2).
				Partition(PtLinux).Sectors(700).GPT(3).
				Partition(PtProtective).MBR(1),
			`label: gpt
label-id: 12345678-1234-1234-1234-123456789ABC
device: test.img
unit: sectors
first-lba: 34
last-lba: 966
grain: 512
sector-size: 512

test.img1 : start=          34, size=          20, type=BC13C2FF-59E6-4262-A352-B275FD6F7172, uuid=43138D8D-22E5-9C8D-8B71-4A77C149C682, attrs="NoBlockIOProtocol LegacyBIOSBootable"
test.img2 : start=          54, size=          76, type=C12A7328-F81F-11D2-BA4B-00A0C93EC93B, uuid=CEA8538D-4B6E-8123-0242-C0FC744ADD24
test.img3 : start=         130, size=         700, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, uuid=189F99B9-7625-4916-4984-F5E3FA6182E8
`,
			`test.img:
No errors detected.
Header version: 1.0
Using 3 out of 128 partitions.
A total of 137 free sectors is available in 1 segment.
`,
		},
		{ // GPT drive with unbounded size (size determined by sum of partition sizes)
			NewGptDrive().
				Partition(PtLinux).Sectors(700).GPT(1).
				Partition(PtLinuxSwap).SizeKB(8).GPT(2).
				Partition(PtProtective).MBR(1),
			`label: gpt
label-id: 12345678-1234-1234-1234-123456789ABC
device: test.img
unit: sectors
first-lba: 34
last-lba: 749
grain: 512
sector-size: 512

test.img1 : start=          34, size=         700, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, uuid=43138D8D-22E5-9C8D-8B71-4A77C149C682
test.img2 : start=         734, size=          16, type=0657FD6D-A4AB-43C4-84E5-0933C84B4F4F, uuid=CEA8538D-4B6E-8123-0242-C0FC744ADD24
`,
			`test.img:
No errors detected.
Header version: 1.0
Using 2 out of 128 partitions.
A total of 0 free sectors is available in 0 segments (the largest is 0 B).
`,
		},
	} {
		tp := subtesting{t, func (msg string) string {
			return fmt.Sprintf("subtest %d: %s", i, msg)}}
		drive, err := test.dr.Prepare()
		if err != nil {
			tp.Error(err)
		}
		fh, err := os.Create(write_test_image_filename)
		if err != nil {
			tp.Error(err)
		}
		err = drive.Write(fh)
		if err != nil {
			tp.Error(err)
		}
		fh.Close()
		out, err := exec.Command("sfdisk", "-d", write_test_image_filename).Output()
		if err != nil {
			tp.Errorf("%s running sfdisk -d", err)
		}
		if string(out) != test.dump {
			tp.Errorf("expected dump %s\n  got %s", test.dump, out)
		}
		out, err = exec.Command("sfdisk", "-V", write_test_image_filename).Output()
		if err != nil {
			tp.Errorf("%s running sfdisk -V", err)
		}
		if string(out) != test.verif {
			t.Errorf("expected verification %s\n  got %s", test.verif, out)
		}
	}
	err := os.Remove(write_test_image_filename)
	if err != nil {
		t.Error(err)
	}
}

