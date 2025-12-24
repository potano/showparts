// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package coders


type BinaryGUID [16]byte


var guidDecodeProgram []int = []int{
	6, 4, 2, 1, -8,
	11, 9, -13,
	16, 14, -18,
	19, 21, -23,
	24, 26, 28, 30, 32, 34}
var guidEncodeProgram []int = []int{
	3, 2, 1, 0, -1,
	5, 4, -1,
	7, 6, -1,
	8, 9, -1,
	10, 11, 12, 13, 14, 15,
}

const GUIDLength = 36

func (bg BinaryGUID) Decode() string {
	buf := make([]byte, GUIDLength)
	pos := 0
	for _, source := range []int{
		3, 2, 1, 0, -1,
		5, 4, -1,
		7, 6, -1,
		8, 9, -1,
		10, 11, 12, 13, 14, 15,
	} {
		if source < 0 {
			buf[pos] = '-'
			pos++
		} else {
			value := bg[source]
			high := value >> 4
			if high > 9 {
				high += ('A' - '0') - 10
			}
			buf[pos] = high + '0'
			pos++
			value &= 0xF
			if value > 9 {
				value += ('A' - '0') - 10
			}
			buf[pos] = value + '0'
			pos++
		}
	}
	return string(buf)
}


func (bg BinaryGUID) IsZero() bool {
	for _, v := range bg {
		if v != 0 {
			return false
		}
	}
	return true
}


func EncodeBinaryGUID(value string) (BinaryGUID, error) {
	var rv BinaryGUID
	pos := 0
	if len(value) != GUIDLength {
		goto err
	}
	for _, target := range []int{
		3, 2, 1, 0, -1,
		5, 4, -1,
		7, 6, -1,
		8, 9, -1,
		10, 11, 12, 13, 14, 15,
	} {
		c := value[pos]
		pos++
		if target < 0 {
			if c != '-' {
				goto err
			}
		} else {
			var v byte
			if c < '0' {
				goto err
			}
			if c > '9' {
				c &= 0xFF & ^('A' ^ 'a')
				if c > 'F' || c < 'A' {
					goto err
				}
				c -= ('A' - '0') - 10
			}
			v = (c - '0') << 4
			if pos >= len(value) {
				goto err
			}
			c := value[pos]
			pos++
			if c < '0' {
				goto err
			}
			if c > '9' {
				c &= 0xFF & ^('A' ^ 'a')
				if c > 'F' || c < 'A' {
					goto err
				}
				c -= ('A' - '0') - 10
			}
			rv[target] = v | (c - '0')
		}
	}
	return rv, nil

	err:
	return rv, scanError(value, "bad format")
}

