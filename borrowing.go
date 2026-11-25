// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package lawyer

import (
	"cmp"
	"slices"

	"github.com/thehale/lawyer/internal/spdx"
)

// A borrowing is a license someone else's header names, with that header's
// copyright line.
type borrowing struct {
	license   spdx.License
	copyright string
}

const borrowedDirectory = "LICENSES"

// Covering is the licensing with a place for the text of each license that
// someone else's header among licensables names, beside owner's.
func (l Licensing) Covering(licensables Licensables, owner string) Licensing {
	l.borrowings = licensables.borrowings(owner)
	return l
}

func (l Licensables) borrowings(owner string) []borrowing {
	var borrowings []borrowing
	for licensable, err := range l.All() {
		if err == nil && licensable.header.IsOthers(owner) {
			borrowings = append(borrowings, borrowingsOf(licensable.header, owner)...)
		}
	}
	slices.SortStableFunc(borrowings, func(a, b borrowing) int { return cmp.Compare(a.license.ID, b.license.ID) })
	return slices.CompactFunc(borrowings, func(a, b borrowing) bool { return a.license.ID == b.license.ID })
}

func borrowingsOf(header Header, owner string) []borrowing {
	licenses, err := header.License().Licenses()
	var borrowings []borrowing
	for _, license := range licenses {
		if err == nil {
			borrowings = append(borrowings, borrowing{license: license, copyright: header.OthersCopyright(owner)})
		}
	}
	return borrowings
}

func borrowedName(license spdx.License) string {
	return borrowedDirectory + "/" + string(license.ID) + ".txt"
}
