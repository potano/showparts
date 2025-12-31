// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package main
        
import (
        "os"
	"fmt"
	"flag"
	"path"

	"potano.showparts/coders"
	"potano.showparts/drive"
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
	var outputSpecs []drive.ExportItemType
	args := flag.Args()
        if len(args) > 0 {
                inputFile = args[0]
                if len(args) > 1 {
                        if !extractMode {
                                fatal("partitions set for extraction but -extract flag not set")
                        }
                        outputSpecs, err = drive.MakeExportItemListFromSpecs(args[1:])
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


	sourceinfo, err := drive.DecodeDiskImageHeader(reader, ss512, ss4K)
	if err != nil {
		fatal(err)
	}


	if !extractMode {
		err := sourceinfo.ResolvePartitions(useMBR, useGPT)
		if err != nil {
			fatal(err)
		}
	}
	haveGPT := sourceinfo.HasGPT()
	if showDetails {
		if sourceinfo.MBRType == drive.MBRType_protective {
			fmt.Println("Protective Master Boot Record")
		} else if sourceinfo.HasHybridMBR() {
			fmt.Println("Hybrid Master Boot Record")
		} else {
			fmt.Println("Master Boot Record")
		}
		coders.DumpSector0Info(sourceinfo.Mbr, os.Stdout, "  ")
		if haveGPT && !useMBR {
			fmt.Println("\nGPT Header record")
			coders.DumpGPTHeaderInfo(sourceinfo.Gpt, os.Stdout, "")
                        fmt.Println("\nGPT partition details")
		} else {
			fmt.Printf("\nMBR partition details (using sectors of %d bytes)\n",
				sourceinfo.SectorSize)
		}
		sourceinfo.Partitions.DetailedListing(os.Stdout, "  ")
	} else if showInfo {
		var str string
		switch sourceinfo.MBRType {
		case drive.MBRType_protective:
			str = "MBR is a protective MBR"
		case drive.MBRType_empty:
			str = "MBR is empty"
		default:
			if sourceinfo.HasHybridMBR() {
				str = "MBR is a hybrid MBR"
			} else {
				str = "MBR is a normal MBR"
			}
		}
		if haveGPT {
			str += "; GPT exists"
			if useMBR {
				str += " but using MBR"
			}
		} else {
			str += "; GPT does not exist"
		}
		fmt.Println(str)
		if haveGPT && !useMBR {
			gpth := sourceinfo.Gpt
			fmt.Println("\nDisklabel type: GPT")
			fmt.Printf("Disk identifier: %s\n", gpth.DiskGUID)
			fmt.Printf("Sector size: %d\n\n", gpth.SectorSize)
		} else {
			fmt.Println("\nDisklabel type: MBR")
			fmt.Printf("Disk identifier: 0x%08x\n", sourceinfo.Mbr.Signature)
			fmt.Printf("MBR partition details (using sectors of %d bytes)\n",
				sourceinfo.SectorSize)
		}
		sourceinfo.Partitions.SummaryTable(os.Stdout, "")
	} else if useGPT && !haveGPT {
		fmt.Println("-useGPT given on command line but no GPT disk label present")
		return
	}


	if extractMode && len(outputSpecs) > 0 {
		exports, err := sourceinfo.MakeExportItemStrategy(outputSpecs, useMBR, useGPT)
		if err != nil {
			fatal(err)
		}
		err = sourceinfo.ExportSelectedPartitions(exports)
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

