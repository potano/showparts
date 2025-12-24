// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package streamReader


import "strings"


const (
	Compression_guess = iota
	Compression_none
	Compression_gzip
)


func ResolveCompressionMode(indicator string, def int) int {
	switch indicator {
	case "":
		return Compression_none
	case "gzip", "gz", "z":
		return Compression_gzip
	}
	return def
}


func compressionModeFromFilename(filename string, cmode int) int {
	if cmode == Compression_guess {
		cmode = Compression_none
		b := strings.LastIndexByte(filename, '.')
		if b >= 0 {
			cmode = ResolveCompressionMode(filename[b+1:], Compression_none)
		}
	}
	return cmode
}

