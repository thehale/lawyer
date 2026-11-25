// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package header

import "testing"

func TestIsOthers(t *testing.T) {
	cases := map[string]bool{
		"# Copyright (c) 2020 Someone Else\n# SPDX-License-Identifier: MIT\n": true,
		"# Copyright (c) 2020 Someone Else\n#\n# This Source Code Form is subject to the terms of the Mozilla Public\n# License, v. 2.0. If a copy of the MPL was not distributed with this\n# file, You can obtain one at https://mozilla.org/MPL/2.0/.\n": true,
		"# Copyright Someone Else\n# SPDX-License-Identifier: MIT\n":                                            false,
		"# Copyright (c) 2020 Someone Else\n":                                                                   false,
		"# Copyright (c) 2020 Someone Else\n# SPDX-License-Identifier: MIT OR\n":                                false,
		"# Copyright (c) 2020 Someone Else\n# Copyright (c) 2026 Joseph Hale\n# SPDX-License-Identifier: MIT\n": false,
	}
	for content, isOthers := range cases {
		if got := Read(bash(t), content).IsOthers("Joseph Hale"); got != isOthers {
			t.Errorf("%q: got %t", content, got)
		}
	}
}

func TestStrands(t *testing.T) {
	cases := map[string]bool{
		"# Copyright (c) 2020 Someone Else\n# Copyright (c) 2026 Joseph Hale\n# SPDX-License-Identifier: MIT\n":     true,
		"# Copyright (c) 2020 Someone Else\n# Copyright (c) 2026 Joseph Hale\n# SPDX-License-Identifier: MPL-2.0\n": false,
		"# Copyright Someone Else\n# SPDX-License-Identifier: MIT\n":                                                true,
		"# Copyright (c) 2020 Someone Else\n# Copyright (c) 2026 Joseph Hale\n":                                     false,
		"# Copyright (c) 2026 Joseph Hale\n# SPDX-License-Identifier: MIT\n":                                        false,
	}
	for content, strands := range cases {
		if got := Read(bash(t), content).Strands(expectation); got != strands {
			t.Errorf("%q: got %t", content, got)
		}
	}
}
