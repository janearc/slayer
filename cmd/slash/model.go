package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// manufactureLabel is what the manufactory's own package is called in
// the answer; the packages below it are named relative to it.
const manufactureLabel = "manufacture"

// manufactureFolder and testdataFolder are the folders models looks in,
// and the one it never does.
const (
	manufactureFolder = "manufacture"
	testdataFolder    = "testdata"
)

// profileBooks is what a package's profile books are called, by the glob
// that finds them. Each holds a "profiles:" list whose rows say "kind:".
const profileBooks = "*profiles.yaml"

// models is the manufactory's answer to term. A package answers when its
// PACKAGE.md title or search terms hold the term, with every kind its
// profile books hold; or when one of those kinds holds it, with just
// those.
//
// The manufactory's own package answers with the kind names that
// hold the term, which names is the list of. Ownership is read from the
// profile books and nowhere else: a kind in names that no book holds is
// the manufactory's, as far as the code says.
func models(root, term string, names []string) ([]section, error) {
	search := &finder{folder: filepath.Join(root, manufactureFolder),
		term: term, names: names}
	err := filepath.WalkDir(search.folder, search.visit)
	return search.found, err
}

// finder is a walk through the manufactory's folders collecting the
// packages that answer for a term.
type finder struct {
	folder string
	term   string
	names  []string
	found  []section
}

// visit is filepath.WalkDir's step: it asks each folder but testdata's.
func (search *finder) visit(path string, entry fs.DirEntry,
	err error) error {
	switch {
	case err != nil:
		return err
	case !entry.IsDir():
		return nil
	case entry.Name() == testdataFolder:
		return filepath.SkipDir
	}
	answer, answers, err := search.ask(path)
	if answers {
		search.found = append(search.found, answer)
	}
	return err
}

// ask is what the package in dir answers, and whether it does.
func (search *finder) ask(dir string) (section, bool, error) {
	doc, err := readDocument(filepath.Dir(search.folder), dir)
	if dir == search.folder {
		kinds := matching(search.names, search.term)
		return section{manufactureLabel, kinds},
			search.hits(doc) || len(kinds) > nothing, nil
	}
	if err != nil {
		return section{}, false, nil
	}
	kinds, err := profileKinds(dir)
	label, _ := filepath.Rel(search.folder, dir)
	chosen := matching(kinds, search.term)
	if search.hits(doc) {
		return section{filepath.ToSlash(label), kinds}, true, err
	}
	return section{filepath.ToSlash(label), chosen},
		len(chosen) > nothing, err
}

// hits is whether a document's title or search terms hold the term.
func (search *finder) hits(doc document) bool {
	return contains(doc.title, search.term) ||
		contains(doc.terms, search.term)
}

// profileBook is the part of a profile book slash reads: the kind of each
// of its rows.
type profileBook struct {
	Profiles []struct {
		Kind string `yaml:"kind"`
	} `yaml:"profiles"`
}

// profileKinds is the kinds the profile books in dir hold, in the order
// the books give them, or why a book could not be read.
func profileKinds(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, profileBooks))
	if err != nil {
		return nil, err
	}
	var kinds []string
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var book profileBook
		if err := yaml.Unmarshal(raw, &book); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		for _, row := range book.Profiles {
			if row.Kind != "" {
				kinds = append(kinds, row.Kind)
			}
		}
	}
	return kinds, nil
}
