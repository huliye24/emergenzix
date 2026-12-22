package strategy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/ioutil"
	"path/filepath"
)

// Conflict represents a package level symbol defined in both baseline and candidate
// files with the same package but different file paths.
type Conflict struct {
	Name          string
	BaselineFile  string
	CandidateFile string
	PackageName   string
}

// CheckConflicts analyzes the provided baseline and candidate Go source files and
// returns a slice of conflicts. The function parses each Go file, extracts the
// top‑level symbols defined in package scope (excluding methods and init
// functions), and compares symbols across the two sets.
//
// If a symbol with the same name exists in the same package but in a different
// file between baseline and candidate, it is considered a conflict.
func CheckConflicts(baselineFiles, candidateFiles []string) ([]Conflict, error) {
	baselineSymbols, err := collectSymbols(baselineFiles)
	if err != nil {
		return nil, err
	}
	candidateSymbols, err := collectSymbols(candidateFiles)
	if err != nil {
		return nil, err
	}

	var conflicts []Conflict
	for pkg, candMap := range candidateSymbols {
		baseMap, ok := baselineSymbols[pkg]
		if !ok {
			continue
		}
		for name, bFiles := range baseMap {
			cFiles, ok := candMap[name]
			if !ok {
				continue
			}
			for _, cFile := range cFiles {
				sameFile := false
				for _, bFile := range bFiles {
					if bFile == cFile {
						sameFile = true
						break
					}
				}
				if !sameFile && len(bFiles) > 0 {
					conflicts = append(conflicts, Conflict{Name: name, BaselineFile: bFiles[0], CandidateFile: cFile, PackageName: pkg})
					break
				}
			}
		}
	}
	return conflicts, nil
}

// collectSymbols parses the provided Go file paths and returns a map of package
// name to a map of symbol name to file path. Only top‑level package declarations
// are considered; methods and init functions are ignored.
func collectSymbols(files []string) (map[string]map[string][]string, error) {
	sym := make(map[string]map[string][]string)
	fset := token.NewFileSet()
	for _, fpath := range files {
		src, err := ioutil.ReadFile(fpath)
		if err != nil {
			return nil, err
		}
		node, err := parser.ParseFile(fset, fpath, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		pkg := node.Name.Name
		if sym[pkg] == nil {
			sym[pkg] = make(map[string][]string)
		}
		// GenDecl: const, var, type
		for _, decl := range node.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						sym[pkg][s.Name.Name] = append(sym[pkg][s.Name.Name], fpath)
					case *ast.ValueSpec:
						for _, id := range s.Names {
							sym[pkg][id.Name] = append(sym[pkg][id.Name], fpath)
						}
					}
				}
			case *ast.FuncDecl:
				// ignore method if Recv != nil
				if d.Recv != nil {
					continue
				}
				if d.Name.Name == "init" {
					continue
				}
				sym[pkg][d.Name.Name] = append(sym[pkg][d.Name.Name], fpath)
			}
		}
	}
	return sym, nil
}

// SubPackage returns the directory name as a package name for a given file path.
func SubPackage(fpath string) string {
	return filepath.Base(filepath.Dir(fpath))
}
