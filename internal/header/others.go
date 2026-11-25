// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package header

import (
	"github.com/thehale/lawyer/internal/detect"
	"github.com/thehale/lawyer/internal/spdx"
)

// IsOthers reports whether the header is complete and someone else's: a dated
// copyright line naming another owner than owner, and a license, with no
// copyright line for owner.
func (h Header) IsOthers(owner string) bool {
	claim := h.othersCopyright(owner)
	return h.copyrightOf(owner) == nil && claim != nil && claim.IsComplete() && h.License().IsWellFormed()
}

func (h Header) OthersCopyright(owner string) string {
	return h.othersCopyright(owner).Line
}

func (h Header) License() spdx.Expression {
	identity, notice := h.identity(), h.notice()

	switch {
	case identity != nil:
		return identity.License
	case notice != nil:
		return notice.License
	default:
		return ""
	}
}

// Strands reports whether the header expectation calls for would leave
// another owner's copyright line under a license other than the one it has.
func (h Header) Strands(expectation Expectation) bool {
	license := h.License()
	return h.othersCopyright(expectation.Copyright.Owner) != nil && license != "" && license != expectation.License
}

func (h Header) othersCopyright(owner string) *detect.Copyright {
	return first(h.claims, func(claim detect.Copyright) bool { return !claim.Statement.HasOwner(owner) })
}
