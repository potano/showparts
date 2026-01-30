// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package samplemaker

//go:generate go run generate.go

// Caution: after editing partitionTypeData, do not edit the following
// enumeration constants manually: use `go generate` instead.
const (
	PtLinux	PartitionType	= iota
	PtLinuxSwap
	PtFAT12
	PtFAT16
	PtNTFS
	PtExtendedLBA
	PtExtendedCHS
	PtESP
	PtProtective
	PtLinuxBoot
	PtBiosBootloader
)

type partitionTypeDataType struct {
	enum		PartitionType
	mbrType		byte
	gptType		string
	desc		string
	isShadow	bool
	isExtended	bool
	cannotBeLogical	bool
}

var partitionTypeData []partitionTypeDataType = []partitionTypeDataType{
	{
		enum:		PtLinux,
		mbrType:	0x83,
		gptType:	"0FC63DAF-8483-4772-8E79-3D69D8477DE4",
		desc:		"Linux",
	},
	{
		enum:		PtLinuxSwap,
		mbrType:	0x82,
		gptType:	"0657FD6D-A4AB-43C4-84E5-0933C84B4F4F",
		desc:		"Linux swap",
	},
	{
		enum:		PtFAT12,
		mbrType:	0x01,
		gptType:	"EBD0A0A2-B9E5-4433-87C0-68B6B72699C7",
		desc:		"FAT 12",
	},
	{
		enum:		PtFAT16,
		mbrType:	0x06,
		gptType:	"EBD0A0A2-B9E5-4433-87C0-68B6B72699C7",
		desc:		"FAT 16",
	},
	{
		enum:		PtNTFS,
		mbrType:	0x07,
		gptType:	"EBD0A0A2-B9E5-4433-87C0-68B6B72699C7",
		desc:		"NTFS / HPFS",
	},
	{
		enum:		PtExtendedLBA,
		mbrType:	0x0F,
		// No GPT type!
		desc:			"Extended LBA",
		isExtended:		true,
		cannotBeLogical:	true,
	},
	{
		enum:		PtExtendedCHS,
		mbrType:	0x05,
		// No GPT type!
		desc:			"Extended CHS",
		isExtended:		true,
		cannotBeLogical:	true,
	},
	{
		enum:			PtESP,
		mbrType:		0xEF,
		gptType:		"C12A7328-F81F-11D2-BA4B-00A0C93EC93B",
		desc:			"EFI System (ESP)",
		cannotBeLogical:	true,
	},
	{
		enum:		PtProtective,
		mbrType:	0xEE,
		// No GPT type!
		desc:			"Protective",
		isShadow:		true,
		cannotBeLogical:	true,
	},
	{
		enum:		PtLinuxBoot,
		mbrType:	0xEA,
		gptType:	"BC13C2FF-59E6-4262-A352-B275FD6F7172",
		desc:		"Linux boot (XBOOTLDR)",
	},
	{
		enum:	PtBiosBootloader,
		// No MBR type!
		gptType:		"21686148-6449-6E6F-744E-656564454649",
		desc:			"BIOS bootloader",
		cannotBeLogical:	true,
	},
}
