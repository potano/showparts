// Copyright © 2025 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

package coders

import (
	"errors"
	"fmt"
)


type CoderError struct {
	msg string
}

func (e CoderError) Error() string {
	return e.msg
}


func tooShortError(context string, needlen int) error {
	return CoderError{
		fmt.Sprintf("%s: buffer too short to contain sector of %d bytes", context, needlen)}
}

func decoderError(context string, err error) error {
	return CoderError{context + ": " + err.Error()}
}

func notBootSectorError() error {
	return CoderError{"sector is not a boot sector"}
}

func scanError(context string, msg string) error {
	return CoderError{context + ": " + msg}
}

var (
	ErrNotGPT = errors.New("not a GPT")
	ErrMultipleGPTs = errors.New("multiple GPT's found")
)

