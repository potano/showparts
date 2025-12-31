// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package drive
        
import (
        "os"
	"fmt"
	"sort"

	"potano.showparts/coders"
	"potano.showparts/streamReader"
)



type MBRTypeType int

const (
	MBRType_empty MBRTypeType = iota
	MBRType_normal
	MBRType_protective
)

const (
	driveprop_hasGPT = 1 << iota
	driveprop_copyProtected
	driveprop_hasMBR_bootable
	driveprop_hasMBR_ESP
	driveprop_hasMBR_extended
	driveprop_hybrid
	driveprop_hasMultipleGPTs
)

type Drive struct {
	MBRType MBRTypeType
	driveprop int
	reader *streamReader.Sfile
	Mbr coders.Sector0
	SectorSize int
	Gpt coders.GPT_Header
	Partitions coders.Partitions
}


func (dr *Drive) HasExtendedPartition() bool {
	return dr.driveprop & driveprop_hasMBR_extended > 0
}

func (dr *Drive) HasGPT() bool {
	return dr.driveprop & driveprop_hasGPT > 0
}

func (dr *Drive) HasHybridMBR() bool {
	return dr.driveprop & driveprop_hybrid > 0
}


func DecodeDiskImageHeader(reader *streamReader.Sfile, ss512, ss4K bool) (*Drive, error) {
	contents := make([]byte, coders.MinimumHeaderFetchLength)
	var gpth coders.GPT_Header
	var sectorSize int

	err := reader.ReadAt(contents, 0)
	if err != nil {
		return nil, fmt.Errorf("%s reading file header", err)
	}
	s0, err := coders.DecodeSector0(contents)
	if err != nil {
		return nil, reader.Errorf("%s decoding sector 0", err)
	}
	dr := &Drive{reader: reader, Mbr: s0}
	protective := s0.IsProtectiveMBR()
	esp := s0.HasESP()
	bootable := s0.IsBootable()
	extended := s0.HasExtendedPartition()
	copyProtected := s0.IsCopyProtected()
	if len(s0.Partitions) == 0 {
		dr.MBRType = MBRType_empty
	} else if protective && len(s0.Partitions) == 1 {
		dr.MBRType = MBRType_protective
	} else {
		dr.MBRType = MBRType_normal
	}
	if esp {
		dr.driveprop |= driveprop_hasMBR_ESP
	}
	if extended {
		dr.driveprop |= driveprop_hasMBR_extended
	}
	if bootable {
		dr.driveprop |= driveprop_hasMBR_bootable
	}
	if copyProtected {
		dr.driveprop |= driveprop_copyProtected
	}

	var trySize int
	if (ss512 || ss4K) && (ss512 != ss4K) {
		if ss512 {
			trySize = coders.NormalSectorSize
		} else {
			trySize = coders.LargeSectorSize
		}
	}
	gpth, err = coders.DecodeGPT_Header(contents, trySize)
	if err != nil {
		switch err {
		case coders.ErrNotGPT:
			// nop: leave drive properties unchanged
		case coders.ErrMultipleGPTs:
			dr.driveprop |= driveprop_hasGPT | driveprop_hasMultipleGPTs
		default:
			return nil, err
		}
	} else {
		dr.driveprop |= driveprop_hasGPT
		dr.Gpt = gpth
		sectorSize = gpth.SectorSize
	}

	if sectorSize == 0 {
		if ss4K && !ss512 {
			sectorSize = coders.LargeSectorSize
		} else {
			sectorSize = coders.NormalSectorSize
		}
	}
	dr.SectorSize = sectorSize
	return dr, nil
}


func (dr *Drive) ResolvePartitions(useMBR, useGPT bool) error {
	mbrPartitions, gptPartitions, err := dr.gatherTopPartitions(useGPT)
	if err != nil {
		return err
	}

	if dr.driveprop & driveprop_hasMBR_extended > 0 {
		index := 5
		ext := dr.Mbr.ExtendedEntry()
		if ext == nil {
			return fmt.Errorf("assertion error: could not find extended partition")
		}
		extendedAreaBaseLBA := uint64(ext.Start_LBA)
		extSectorLBA := extendedAreaBaseLBA
		buf := make([]byte, dr.SectorSize)
		for {
			err := dr.reader.ReadAt(buf, int(extSectorLBA) * dr.SectorSize)
			if err != nil {
				return err
			}
			es0, err := coders.DecodeSector0(buf)
			if err != nil {
				return dr.reader.Errorf("%s decoding extended partition", err)
			}
			parts := es0.DecodeExtendedPartitionTable(dr.SectorSize, index,
				extSectorLBA, dr.Mbr.Signature)
			if len(parts) > 0 {
				mbrPartitions = append(mbrPartitions, parts[0])
				index++
			}
			ext := es0.ExtendedEntry()
			if ext == nil {
				break
			}
			extSectorLBA = extendedAreaBaseLBA + uint64(ext.Start_LBA)
		}
	}

	var isHybrid bool
	if dr.MBRType == MBRType_normal && len(gptPartitions) > 0 {
		isHybrid = true
		for _, mbrPart := range mbrPartitions {
			if coders.IsExtendedPartitionType(mbrPart.TypeCode) {
				continue
			}
			found := false
			for _, gptPart := range gptPartitions {
				if gptPart.StartLBA == mbrPart.StartLBA &&
						gptPart.EndLBA == mbrPart.EndLBA {
					found = true
					break
				}
			}
			if !found {
				isHybrid = false
				break
			}
		}
	} else if (dr.driveprop & driveprop_hasMBR_ESP > 0) && len(gptPartitions) == 0 {
		isHybrid = true
	}
	if isHybrid {
		dr.driveprop |= driveprop_hybrid
	}

	if useMBR || !dr.HasGPT() {
		if useGPT {
			return dr.reader.Errorf("no GPT partition label")
		}
		dr.Partitions = mbrPartitions
	} else if dr.driveprop & driveprop_hasMultipleGPTs > 0 {
		return dr.reader.Errorf("cannot resolve sector size; specify -ss512 or -ss4K")
	} else {
		dr.Partitions = gptPartitions
	}

	return nil
}


func (dr *Drive) gatherTopPartitions(useGPT bool) (coders.Partitions, coders.Partitions, error) {
	var mbrPartitions, gptPartitions coders.Partitions
	var err error
	mbrPartitions = dr.Mbr.DecodePartitionTable(dr.SectorSize)
	if dr.HasGPT() {
		offset := int(dr.Gpt.PartitionTableLBA) * dr.Gpt.SectorSize
		buf := make([]byte, int(dr.Gpt.PartitionTableSizeBytes))
		err = dr.reader.ReadAt(buf, offset)
		if err != nil {
			err = dr.reader.Errorf("%s reading partition table", err)
		} else {
			gptPartitions, err = dr.Gpt.DecodePartitionTable(buf)
			if err != nil {
				err = dr.reader.Errorf("%s reading GPT partition table", err)
			}
		}
	} else if useGPT {
		err = fmt.Errorf("no GPT disk label")
	}
	return mbrPartitions, gptPartitions, err
}




type ExportItemType struct {
        index int
        filename string
        startOffset, endOffset uint64
}

func MakeExportItemListFromSpecs(input []string) ([]ExportItemType, error) {
        output := make([]ExportItemType, len(input))
        for ii, arg := range input {
                var digits, index int
                var name string
                for p, c := range arg {
                        if c >= '0' && c <= '9' {
                                digits++
                                index = index * 10 + (int(c) - '0')
                        } else if c == ':' {
                                name = arg[p+1:]
                                break
                        }
                }
                if digits == 0 || len(name) == 0 {
                        return output, fmt.Errorf("bad partition-extraction format: %s", arg)
                }
                output[ii] = ExportItemType{index: index, filename: name}
        }
        return output, nil
}


func (dr *Drive) MakeExportItemStrategy(requested []ExportItemType,
		useMBR, useGPT bool) ([]ExportItemType, error) {
	partitions, gptPartitions, err := dr.gatherTopPartitions(useGPT)
	if err != nil {
		return nil, err
	}
	if !useMBR || !dr.HasGPT() {
		partitions = gptPartitions
	}
	dr.Partitions = partitions
	sectorSize := uint64(dr.SectorSize)
	reMap := make(map[int]ExportItemType, len(requested))
	numStdoutFiles := 0
	for _, exp := range requested {
		i := exp.index
		if _, exists := reMap[i]; exists {
			return nil, fmt.Errorf("multiple exports requested for partition %d", i)
		}
		reMap[i] = exp
		if exp.filename == "-" {
			numStdoutFiles++
		}
	}
	if numStdoutFiles > 1 {
		return nil, fmt.Errorf("no more than one partition can be written to stdout")
	}
	exports := make([]ExportItemType, 0, len(requested))
	for _, part := range dr.Partitions {
		if exp, hit := reMap[part.Index]; hit {
			exp.startOffset = part.StartLBA * sectorSize
			exp.endOffset = part.EndLBA * sectorSize
			exports = append(exports, exp)
			delete(reMap, part.Index)
		}
	}
	if len(reMap) > 0 {
		nums := make([]int, 0, len(reMap))
		for i := range reMap {
			nums = append(nums, i)
		}
		sort.Ints(nums)
		return nil, fmt.Errorf("partition(s) not found: %v", nums)
	}
	sort.Slice(exports, func (i, j int) bool {
		return exports[i].startOffset < exports[j].startOffset
	})
	var pos uint64
	for _, exp := range exports {
		if pos >= exp.startOffset {
			return nil, fmt.Errorf("overlapping partitions")
		}
		pos = exp.endOffset
	}
	return exports, nil
}


func (dr *Drive) ExportSelectedPartitions(exports []ExportItemType) error {
	for _, exp := range exports {
		err := dr.exportPartition(exp)
		if err != nil {
			return err
		}
	}
	return nil
}


func (dr *Drive) exportPartition(exp ExportItemType) error {
	filename := exp.filename
	var fh *os.File
	var err error
	if filename == "-" {
		filename = "<stdout>"
		fh = os.Stdout
	} else {
		fh, err = os.Create(filename)
		if err != nil {
			return fmt.Errorf("%s creating file %s", err, filename)
		}
	}
	writer, err := dr.reader.NewCopyWriter(filename, fh, streamReader.Compression_guess)
	if err != nil {
		fh.Close()
		return err
	}
	defer writer.Close()
	return writer.CopyOutRange(int(exp.startOffset), int(exp.endOffset - exp.startOffset))
}

