// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later
        
package coders
        
import "fmt"


func humanizeDriveBytes(bytect uint) string {
	switch {
	case bytect < 2049:
		return fmt.Sprintf("%d bytes", bytect)
	case bytect < 1000 * 1000:
		return fmt.Sprintf("%.2f KB", float32(bytect) / 1000)
	case bytect < 1000 * 1000 * 1000:
		return fmt.Sprintf("%.2f MB", float64(bytect) / (1000 * 1000))
	case bytect < 1000 * 1000 * 1000 * 1000:
		return fmt.Sprintf("%.2f GB", float64(bytect) / (1000 * 1000 * 1000))
	}
	return fmt.Sprintf("%.2f TB", float64(bytect) / (1000 * 1000 * 1000 * 1000))
}

