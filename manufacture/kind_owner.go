package manufacture

import (
	"reflect"
	"runtime"
	"strings"
)

// owned is a maker that is built by a package other than manufacture. It
// answers with that package's import path. The row is a few lines that call
// the package and wrap what it makes, and it is the row that says whose it
// is, so the answer cannot drift from the code.
type owned interface {
	owner() string
}

// packagePath is the import path of the package that declares a type. A row
// gives it the type of the package that builds its kind, so that a rename or
// a move of the package changes the answer with it.
func packagePath[T any]() string { return reflect.TypeFor[T]().PkgPath() }

// packageOfFunc is the import path of the package that declares a function,
// for the packages that offer functions and no types. The function is the
// one the row calls, so the answer moves with it.
func packageOfFunc(function any) string {
	name := runtime.FuncForPC(reflect.ValueOf(function).Pointer()).Name()
	return name[:strings.LastIndex(name, ".")]
}

// ownerOf is the package that builds what a maker makes: the one the maker
// names, and for a maker that names none, the package that declares it.
func ownerOf(how maker) string {
	if named, ok := how.(owned); ok {
		return named.owner()
	}
	return reflect.Indirect(reflect.ValueOf(how)).Type().PkgPath()
}

// Owner is the import path of the package that builds the kind, said by its
// own row. The kinds of an animal book are made by their family's package.
// A kind with no row, as the zero Kind is, has none.
func (row kind) Owner() string {
	if row.how == nil {
		return ""
	}
	return ownerOf(row.how)
}

// KindOwners gives the owner of every registered kind in a fresh map.
func KindOwners() map[string]string {
	rows := table()
	owners := make(map[string]string, len(rows))
	for name, how := range rows {
		owners[name] = ownerOf(how)
	}
	return owners
}

// KindOwner is the import path of the package that builds a kind, said from
// the kind's own row in the table, and whether the table has the kind. A
// kind with no family of its own is built by manufacture.
func KindOwner(name string) (pkg string, ok bool) {
	how, known := table()[name]
	if !known {
		return "", false
	}
	return ownerOf(how), true
}
