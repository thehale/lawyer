// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package lawyer

import (
	"fmt"

	"github.com/thehale/lawyer/internal/copyright"
	"github.com/thehale/lawyer/internal/spdx"
)

// A slot is where one of a declaration's licenses goes, or a license someone
// else's header names, and the files there.
type slot struct {
	license         spdx.License
	names           []string
	path            Path
	present         []licenseFile
	othersCopyright string
}

// violations are how file falls short of holding the slot's license, with
// the copyright line expectation calls for when the license is declared.
func (s slot) violations(file licenseFile, expectation copyright.Expectation) []string {
	switch {
	case s.othersCopyright == "":
		return file.violations(s.license, expectation)
	case s.license.IsWrittenIn(file.content):
		return nil
	default:
		return []string{fmt.Sprintf("text differs from %s", s.license.ID)}
	}
}

// canonical is the text file should hold: the slot's license, with the
// copyright line expectation calls for when the license is declared, or else
// with the copyright line of the header that names it.
func (s slot) canonical(file licenseFile, expectation copyright.Expectation) string {
	if s.othersCopyright == "" {
		return file.canonical(s.license, expectation)
	} else {
		return s.license.TextWithCopyright(s.othersCopyright)
	}
}
