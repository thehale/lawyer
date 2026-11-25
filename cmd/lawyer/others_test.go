// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"strings"
	"testing"
)

var acme = []string{"--copyright-owner", "Acme Inc", "--license", "MIT"}

func TestOthersHeadersAreKeptAndTheirLicensesWritten(t *testing.T) {
	createProject(t, map[string]string{"template.sh": headed, "new.sh": "echo\n"})
	git(t, "", "init", "--quiet")

	check := invoke(t, "", append([]string{"check"}, acme...)...)
	fix := invoke(t, "", append([]string{"check", "--fix"}, acme...)...)
	again := invoke(t, "", append([]string{"check"}, acme...)...)
	template, _ := os.ReadFile("template.sh")
	borrowed, _ := os.ReadFile("LICENSES/MPL-2.0.txt")

	expected := text(`
new.sh: missing header
LICENSE: text differs from MIT
LICENSES/MPL-2.0.txt: missing
`)
	fixed := text(`
new.sh: fixed
LICENSE: fixed
LICENSES/MPL-2.0.txt: fixed
`)
	if check.stderr != expected || fix.stdout != fixed || again.code != 0 || string(template) != headed || string(borrowed) != string(mpl) {
		t.Errorf("check %q; fix %q %q; check after: exit %d, %q; template.sh %q", check.stderr, fix.stdout, fix.stderr, again.code, again.stderr, template)
	}
}

func TestOthersMITTextTakesTheirCopyrightLine(t *testing.T) {
	createProject(t, map[string]string{"vendor.sh": "# Copyright (c) 2020 Someone Else\n# SPDX-License-Identifier: MIT\n"})
	git(t, "", "init", "--quiet")

	invoke(t, "", append([]string{"check", "--fix"}, mine...)...)
	borrowed, _ := os.ReadFile("LICENSES/MIT.txt")

	if !strings.HasPrefix(string(borrowed), "MIT License\n\nCopyright (c) 2020 Someone Else\n") {
		t.Errorf("LICENSES/MIT.txt %q", borrowed[:min(80, len(borrowed))])
	}
}

func TestAnUnborrowedLicenseTextIsRemoved(t *testing.T) {
	createProject(t, map[string]string{"LICENSES/MIT.txt": "text\n"})
	git(t, "", "init", "--quiet")

	check := invoke(t, "", append([]string{"check"}, mine...)...)
	fix := invoke(t, "", append([]string{"check", "--fix"}, mine...)...)

	if check.stderr != "LICENSES/MIT.txt: not a license someone else's header names\n" || fix.stdout != "LICENSES/MIT.txt: removed\n" {
		t.Errorf("check %q; fix %q", check.stderr, fix.stdout)
	}
}

func TestOthersUnknownLicenseFails(t *testing.T) {
	createProject(t, map[string]string{"vendor.sh": "# Copyright (c) 2020 Someone Else\n# SPDX-License-Identifier: BSD-4-Clause\n"})
	git(t, "", "init", "--quiet")

	if got := invoke(t, "", append([]string{"check"}, mine...)...); got.stderr != "vendor.sh: unknown license BSD-4-Clause\n" {
		t.Errorf("exit %d, stderr %q", got.code, got.stderr)
	}
}

func TestOthersLicenseIsNotRemovedFromTheirLine(t *testing.T) {
	shared := text(`
# Copyright (c) 2026 Joseph Hale
# Copyright (c) 2026 Acme Inc
# SPDX-License-Identifier: MPL-2.0
`)
	createProject(t, map[string]string{"shared.sh": shared})
	git(t, "", "init", "--quiet")

	fix := invoke(t, "", append([]string{"check", "--fix"}, acme...)...)
	after, _ := os.ReadFile("shared.sh")

	expected := text(`
shared.sh: expected MIT, found MPL-2.0
shared.sh: left alone, since another owner's copyright line shares its license
`)
	if fix.code != 1 || fix.stderr != expected || string(after) != shared {
		t.Errorf("fix: exit %d, %q; shared.sh %q", fix.code, fix.stderr, after)
	}
}

func TestTheLicenseIsReadWithoutOthersTexts(t *testing.T) {
	createProject(t, map[string]string{"template.sh": headed, "LICENSES/Apache-2.0.txt": "text\n"})
	git(t, "", "init", "--quiet")

	if got := invoke(t, "", "check", "--copyright-owner", "Joseph Hale"); got.stderr != "LICENSES/Apache-2.0.txt: not a license someone else's header names\n" {
		t.Errorf("exit %d, stderr %q", got.code, got.stderr)
	}
}
