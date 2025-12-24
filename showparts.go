// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package main
        
import (
        "os"
	"fmt"
	"flag"
	"path"
	"sort"

	"potano.showparts/coders"
	"potano.showparts/streamReader"
)


const programVersion = "1.0.0-alpha"

var helpMsg = `Display partition information from disk images and extract selected
filesystem images.

%s [<options>]* <diskimage> [<i>:<name>]*

Options:
   -mbr          Force use of MBR table even if a GPT is present
   -gpt          Force use of GPT table
   -ss512        Force a sector size of 512 bytes
   -ss4K         Force a sector size of 4K bytes
                 Note: normally the program tries sector sizes of 512 then
                 4096 bytes to search for the GPT header and uses whatever
                 is found first.  Specifying -ss4K forces it to use 4096
                 bytes even if a GPT header is found at 512 bytes.
                 MBR disk labels do not allow for reliable sector-size
                 determination.  If using the -mbr switch or if no GPT
                 header is present, specify -ss4K if the sector size is
                 known to be 4096 bytes.
   -details      Show detailed information about headers and partitions
   -decompress <mode>   Indicate a decompression mode for the input file
                        that overrides any such indication that the
                        filename extension implies.
                        Modes: none, gzip
   -extract      Enable partition-extraction mode
   -x            Alias for -extract

Positional arguments:
   <diskimage>   Name of the disk-image file to analyze.  Use a hyphen (-)
                 to specify standard input
   <i>:<name>    Index of partition to extract and the name of the file to
                 which to write its contents.  Example: "2:rootfs.img"
`



func main() {
	progname := path.Base(os.Args[0])

	var decompressMode string
	var useMBR, useGPT, ss512, ss4K, showDetails, extractMode bool
	var showVersion, showHelp bool
	flag.StringVar(&decompressMode, "decompress", "", "decompression mode of input file")
	flag.BoolVar(&useMBR, "mbr", false, "treat input as using MBR partitions")
	flag.BoolVar(&useGPT, "gpt", false, "treat input as using GPT partitions")
	flag.BoolVar(&ss512, "ss512", false, "use 512-byte sectors in input file")
	flag.BoolVar(&ss4K, "ss4K", false, "use 4096-byte sectors in input file")
	flag.BoolVar(&extractMode, "extract", false, "extract one or more partitions")
	flag.BoolVar(&extractMode, "x", false, "extract one or more partitions")
	flag.BoolVar(&showDetails, "details", false, "show details of headers and partitions")
	flag.BoolVar(&showVersion, "version", false, "show program version")
	flag.BoolVar(&showHelp, "help", false, "show help message")
	flag.BoolVar(&showHelp, "h", false, "show help message")
	flag.Parse()

	var err error

	if showHelp {
		fmt.Printf(helpMsg, progname)
		os.Exit(0)
	}
	if showVersion {
		fmt.Printf("%s version %s\n", progname, programVersion)
		os.Exit(0)
	}

	var inputFile string
	var outputSpecs []exportItemType
	args := flag.Args()
        if len(args) > 0 {
                inputFile = args[0]
                if len(args) > 1 {
                        if !extractMode {
                                fatal("partitions set for extraction but -extract flag not set")
                        }
                        outputSpecs, err = makeExportItemListFromSpecs(args[1:])
                        if err != nil {
                                fatal(err)
                        }
                }
        }

	showInfo := showDetails || len(outputSpecs) == 0

	inputCompression := streamReader.Compression_guess

	if len(decompressMode) > 0 && decompressMode != "none" {
		inputCompression = streamReader.ResolveCompressionMode(decompressMode, -1)
		if inputCompression < 0 {
			fatal("unknown decompression indicator %s", decompressMode)
		}
	}
	if useMBR && useGPT {
		fatal("can't use both of -useMBR and -useGPT")
	}

        var fh *os.File
	if inputFile == "" {
		fatal("No input file specified")
	}
        if inputFile == "-" {
                fh = os.Stdin
                inputFile = "<stdin>"
        } else {
                fh, err = os.Open(inputFile)
                if err != nil {
                        fatal("Failed to open %s: %s", inputFile, err)
                }
        }
	reader, err := streamReader.NewReader(inputFile, fh, inputCompression)
        if err != nil {
                if fh != os.Stdin {
                        fh.Close()
                }
                fatal("stream-reader error: %s", err)
        }
	defer reader.Close()


	sourceinfo, err := decodeDiskImageHeader(reader, useMBR, useGPT, ss512, ss4K)
	if err != nil {
		fatal(err)
	}


	haveGPT := sourceinfo.gpt != nil
	if showDetails {
		if haveGPT && sourceinfo.mbr.IsProtectiveMBR {
			fmt.Println("Protective Master Boot Record")
		} else {
			fmt.Println("Master Boot Record")
		}
		coders.DumpSector0Info(sourceinfo.mbr, os.Stdout, "  ")
		if haveGPT && !useMBR {
			fmt.Println("\nGPT Header record")
			coders.DumpGPTHeaderInfo(*sourceinfo.gpt, os.Stdout, "")
                        fmt.Println("\nGPT partition details")
		} else {
			fmt.Printf("\nMBR partition details (using sectors of %d bytes",
				sourceinfo.mbrSectorSize)
		}
		sourceinfo.partitions.DetailedListing(os.Stdout, "  ")
	} else if showInfo {
		str := "MBR is"
		if !sourceinfo.mbr.IsProtectiveMBR {
			str += " not"
		}
		str += " a protective MBR; "
		if haveGPT {
			str += "GPT exists"
			if useMBR {
				str += " but using MBR"
			}
		} else {
			str += "GPT does not exist"
		}
		fmt.Println(str)
		if haveGPT && !useMBR {
			gpth := *sourceinfo.gpt
			fmt.Println("\nDisklabel type: GPT")
			fmt.Printf("Disk identifier: %s\n", gpth.DiskGUID)
			fmt.Printf("Sector size: %d\n\n", gpth.SectorSize)
		} else {
			fmt.Println("\nDisklabel type: MBR")
			fmt.Printf("Disk identifier: 0x%08x\n", sourceinfo.mbr.Signature)
			fmt.Printf("MBR partition details (using sectors of %d bytes)\n",
				sourceinfo.mbrSectorSize)
		}
		sourceinfo.partitions.SummaryTable(os.Stdout, "")
	} else if useGPT && !haveGPT {
		fmt.Println("-useGPT given on command line but no GPT disk label present")
		return
	}


	if extractMode && len(outputSpecs) > 0 {
		exports, err := makeExportItemStrategy(sourceinfo, outputSpecs)
		if err != nil {
			fatal(err)
		}
		err = exportSelectedPartitions(reader, sourceinfo, exports)
		if err != nil {
			fatal(err)
		}
	}
}



func fatal(msg any, parms... any) {
        switch v := msg.(type) {
        case string:
                fmt.Fprintf(os.Stderr, v, parms...)
        case error:
                fmt.Fprintln(os.Stderr, v.Error())
        default:
                fmt.Fprintln(os.Stderr, "fatal error")
        }
        fmt.Fprintln(os.Stderr, "")
        os.Exit(1)
}





type sourceinfoType struct {
	mbr coders.Sector0
	mbrSectorSize int
	gpt *coders.GPT_Header
	partitions coders.Partitions
}


func decodeDiskImageHeader(reader *streamReader.Sfile, useMBR, useGPT, ss512, ss4K bool,
		) (sourceinfoType, error) {
	contents := make([]byte, coders.MinimumHeaderFetchLength)
	var gpth coders.GPT_Header
	var sit sourceinfoType
	err := reader.ReadAt(contents, 0)
	if err != nil {
		return sit, fmt.Errorf("%s reading file header", err)
	}
	s0, err := coders.DecodeSector0(contents)
	if err != nil {
		return sit, reader.Errorf("%s decoding sector 0", err)
	}
	sit.mbr = s0
	haveGPT := false
	if !useMBR {
		var trySize int
		if (ss512 || ss4K) && (ss512 != ss4K) {
			if ss512 {
				trySize = 512
			} else {
				trySize = 4096
			}
		}
		gpth, err = coders.DecodeGPT_Header(contents, trySize)
		if err == nil {
			sit.gpt = &gpth
			haveGPT = true
		} else if useGPT {
			return sit, reader.Errorf("%s decoding GPT header", err)
		}
	}

	var partitions coders.Partitions
	if useMBR || !haveGPT {
		if ss4K && !ss512 {
			sit.mbrSectorSize = 4096
		} else {
			sit.mbrSectorSize = 512
		}
		partitions = s0.DecodePartitionTable(sit.mbrSectorSize)
	} else {
		offset := int(gpth.PartitionTableLBA) * gpth.SectorSize
		buf := make([]byte, int(gpth.PartitionTableSizeBytes))
		err = reader.ReadAt(buf, offset)
		if err != nil {
			return sit, fmt.Errorf("%s reading partition table", err)
		}
		partitions, err = gpth.DecodePartitionTable(buf)
		if err != nil {
			return sit, fmt.Errorf("%s reading GPT partition table", err)
		}
	}
	sit.partitions = partitions
	return sit, nil
}






type exportItemType struct {
        index int
        filename string
        startOffset, endOffset uint64
}

func makeExportItemListFromSpecs(input []string) ([]exportItemType, error) {
        output := make([]exportItemType, len(input))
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
                output[ii] = exportItemType{index: index, filename: name}
        }
        return output, nil
}


func makeExportItemStrategy(sourceinfo sourceinfoType,
		requestedExports []exportItemType) ([]exportItemType, error) {
	sectorSize := uint64(sourceinfo.mbrSectorSize)
	if sourceinfo.gpt != nil {
		sectorSize = uint64(sourceinfo.gpt.SectorSize)
	}
	reMap := make(map[int]exportItemType, len(requestedExports))
	numStdoutFiles := 0
	for _, exp := range requestedExports {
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
	exports := make([]exportItemType, 0, len(requestedExports))
	for _, part := range sourceinfo.partitions {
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


func  exportSelectedPartitions(reader *streamReader.Sfile, sourceinfo sourceinfoType,
		exports []exportItemType) error {
	for _, exp := range exports {
		err := exportPartition(reader, sourceinfo, exp)
		if err != nil {
			return err
		}
	}
	return nil
}


func exportPartition(reader *streamReader.Sfile, sourceinfo sourceinfoType,
		exp exportItemType) error {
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
	writer, err := reader.NewCopyWriter(filename, fh, streamReader.Compression_guess)
	if err != nil {
		fh.Close()
		return err
	}
	defer writer.Close()
	return writer.CopyOutRange(int(exp.startOffset), int(exp.endOffset - exp.startOffset))
}

