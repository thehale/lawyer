// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package lawyer

import (
	"bytes"
	"os"

	"github.com/thehale/lawyer/internal/files"
	"github.com/thehale/lawyer/internal/header"
	"github.com/thehale/lawyer/internal/syntax"
)

// A Licensable is a file whose header must carry a Declaration, such as a
// source file.
type Licensable struct {
	repository Repository
	path       Path
	content    string
	header     Header
}

// A Header is the copyright line and license identifier or notice at the top
// of a Licensable.
type Header = header.Header

const stranding = "left alone, since another owner's copyright line shares its license"

func licensableAt(repository Repository, path Path) (Licensable, bool, error) {
	content, language, err := readSource(path)

	if err == nil && language.HasHeader() {
		return Licensable{repository: repository, path: path, content: content, header: header.Read(language, content)}, true, nil
	} else {
		return Licensable{}, false, err
	}
}

// Path is where the licensable is.
func (l Licensable) Path() Path {
	return l.path
}

// Header is the licensable's header as it stands.
func (l Licensable) Header() Header {
	return l.header
}

// Violations are how the licensable's header falls short of declaration. A
// header that is someone else's falls short only of naming a license lawyer
// carries.
func (l Licensable) Violations(declaration Declaration) []Violation {
	_, licenseErr := l.header.License().Licenses()

	switch {
	case !l.header.IsOthers(declaration.Owner):
		return violationsAt(l.path, l.header.Violations(declaration.headerExpectation(l))...)
	case licenseErr != nil:
		return violationsAt(l.path, licenseErr.Error())
	default:
		return nil
	}
}

// ReplaceHeader writes replacement in place of the licensable's header.
func (l Licensable) ReplaceHeader(replacement Header) (Changes, error) {
	return fixOf(l.path, files.Replace(l.path, l.content, l.header.ContentWith(replacement)))
}

// Fix replaces the licensable's header with the one declaration calls for,
// unless that would leave another owner's copyright line under declaration's
// license.
func (l Licensable) Fix(declaration Declaration) (Changes, error) {
	if l.header.Strands(declaration.headerExpectation(l)) {
		return Changes{Unfixed: append(l.Violations(declaration), violationsAt(l.path, stranding)...)}, nil
	} else {
		return l.ReplaceHeader(declaration.HeaderFor(l))
	}
}

func readSource(path Path) (string, syntax.Language, error) {
	info, err := os.Lstat(string(path))

	if err == nil && info.Mode().IsRegular() && !isLicenseName(path.Base()) {
		return readText(path)
	} else {
		return "", syntax.Language{}, err
	}
}

func readText(path Path) (string, syntax.Language, error) {
	content, err := os.ReadFile(string(path))
	language, _ := syntax.LanguageOf(path.Base(), string(content))

	if err == nil && !isBinary(content) {
		return string(content), language, nil
	} else {
		return "", syntax.Language{}, err
	}
}

func isBinary(content []byte) bool {
	return bytes.IndexByte(content, 0) >= 0
}
