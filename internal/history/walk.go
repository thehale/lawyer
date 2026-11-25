// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package history

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/thehale/lawyer/internal/git"
	"github.com/thehale/lawyer/internal/paths"
)

type pass struct {
	files   map[string]paths.Path
	edits   map[paths.Path][]int
	years   []int
	section section
}

type section struct {
	name, from string
	file       paths.Path
	isHunk     bool
	lines      []string
}

const fewestWalked = 32

func (h History) Walk(files []paths.Path) History {
	if h.IsEveryEditDated() && len(files) >= fewestWalked {
		h.walked = h.committedYearsOf(h.namesOf(files))
	}
	return h
}

func (h History) namesOf(files []paths.Path) map[string]paths.Path {
	root, _ := filepath.Abs(string(h.root))
	prefix, _ := git.Run(string(h.root), "rev-parse", "--show-prefix")
	names := make(map[string]paths.Path, len(files))
	for _, file := range files {
		if name, isUnder := nameUnder(root, file); isUnder {
			names[strings.TrimSuffix(prefix, "\n")+name] = file
		}
	}
	return names
}

func (h History) committedYearsOf(files map[string]paths.Path) map[paths.Path][]int {
	pass := newPass(files)
	for line := range git.Lines(string(h.root), "log", "-M", "--format=%x00%ad", "--date=format:%Y", "--patch", "--cc", "--unified=0", "--text", "--no-color", "--no-ext-diff", "--no-prefix", "--no-relative") {
		pass.read(line)
	}
	pass.endSection()
	return pass.edits
}

func newPass(files map[string]paths.Path) *pass {
	edits := make(map[paths.Path][]int, len(files))
	for _, file := range files {
		edits[file] = nil
	}
	return &pass{files: files, edits: edits}
}

func (p *pass) read(line string) {
	switch {
	case strings.HasPrefix(line, marker):
		p.endSection()
		p.years = yearsOf(line[len(marker):])
	case strings.HasPrefix(line, "diff --"):
		p.endSection()
		p.section = section{name: nameIn(line)}
	case p.section.isHunk:
		p.section.add(line)
	case strings.HasPrefix(line, "rename from "):
		p.section.from = unquote(strings.TrimPrefix(line, "rename from "))
	case strings.HasPrefix(line, "rename to "):
		p.section.name = unquote(strings.TrimPrefix(line, "rename to "))
	case strings.HasPrefix(line, "@@"):
		p.section.isHunk = true
		p.section.file = p.fileToDate(p.section.name)
		p.section.add(line)
	}
}

func (p *pass) endSection() {
	s := p.section
	if s.file != "" && isSubstantive(strings.Join(s.lines, "\n")) {
		p.edits[s.file] = append(p.edits[s.file], p.years...)
	}
	if s.from != "" {
		p.rename(s.name, s.from)
	}
	p.section = section{}
}

func (p *pass) rename(name, from string) {
	file, isFile := p.files[name]
	delete(p.files, name)
	if isFile {
		p.files[from] = file
	}
}

func (p *pass) fileToDate(name string) paths.Path {
	file := p.files[name]

	if slices.ContainsFunc(p.years, func(year int) bool { return !isWithin(p.edits[file], year) }) {
		return file
	} else {
		return ""
	}
}

func isWithin(years []int, year int) bool {
	return len(years) > 0 && slices.Min(years) <= year && year <= slices.Max(years)
}

func (s *section) add(line string) {
	if s.file != "" {
		s.lines = append(s.lines, line)
	}
}

func nameIn(header string) string {
	names, isPair := strings.CutPrefix(header, "diff --git ")
	half := len(names) / 2

	switch {
	case !isPair:
		_, name, _ := strings.Cut(strings.TrimPrefix(header, "diff --"), " ")
		return unquote(name)
	case len(names)%2 == 1 && names[:half] == names[half+1:]:
		return unquote(names[:half])
	default:
		return ""
	}
}

func unquote(name string) string {
	if unquoted, err := strconv.Unquote(name); err == nil && strings.HasPrefix(name, `"`) {
		return unquoted
	} else {
		return name
	}
}
