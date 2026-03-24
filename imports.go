package analyzer

import (
	"bytes"
	"go/ast"
	"go/token"
	"sort"

	"golang.org/x/tools/go/analysis"
)

// importEdits returns TextEdits to remove the pkg/errors import and add
// any needed stdlib imports ("errors" and/or "fmt").
func importEdits(pass *analysis.Pass, file *ast.File, needsErrors, needsFmt bool) []analysis.TextEdit {
	var edits []analysis.TextEdit

	hasErrors, hasFmt, _ := analyzeImports(file)

	var newImports []string
	if needsErrors && !hasErrors {
		newImports = append(newImports, "errors")
	}
	if needsFmt && !hasFmt {
		newImports = append(newImports, "fmt")
	}

	edits = append(edits, rewriteImportDecl(pass, file, newImports)...)

	return edits
}

// analyzeImports checks which relevant imports a file already has.
func analyzeImports(file *ast.File) (hasErrors, hasFmt, hasPkgErrors bool) {
	for _, imp := range file.Imports {
		path := importPath(imp)
		switch path {
		case "errors":
			hasErrors = true
		case "fmt":
			hasFmt = true
		case pkgErrorsPath:
			hasPkgErrors = true
		}
	}
	return
}

// rewriteImportDecl removes pkg/errors and adds newImports to the file's
// import declaration. It rewrites the entire import block to get correct
// formatting and ordering.
func rewriteImportDecl(pass *analysis.Pass, file *ast.File, newImports []string) []analysis.TextEdit {
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.IMPORT {
			continue
		}

		// Collect the surviving imports (everything except pkg/errors).
		var surviving []importEntry
		for _, spec := range genDecl.Specs {
			imp := spec.(*ast.ImportSpec)
			if importPath(imp) == pkgErrorsPath {
				continue
			}
			e := importEntry{path: importPath(imp)}
			if imp.Name != nil {
				e.name = imp.Name.Name
			}
			surviving = append(surviving, e)
		}

		// Add the new stdlib imports.
		for _, p := range newImports {
			surviving = append(surviving, importEntry{path: p})
		}

		// Sort by path.
		sort.Slice(surviving, func(i, j int) bool {
			return surviving[i].path < surviving[j].path
		})

		// Build the replacement import block.
		var buf bytes.Buffer
		if len(surviving) == 0 {
			// No imports left — remove the entire decl.
			// Return an edit that removes from the decl start to its end (including trailing newline).
			start := genDecl.Pos()
			end := genDecl.End()
			tokFile := pass.Fset.File(start)
			if tokFile != nil {
				endOffset := tokFile.Offset(end)
				content, err := pass.ReadFile(tokFile.Name())
				if err == nil && endOffset < len(content) && content[endOffset] == '\n' {
					end = tokFile.Pos(endOffset + 1)
				}
			}
			return []analysis.TextEdit{{Pos: start, End: end}}
		} else if len(surviving) == 1 && surviving[0].name == "" {
			buf.WriteString("import \"")
			buf.WriteString(surviving[0].path)
			buf.WriteString("\"")
		} else {
			buf.WriteString("import (\n")
			for _, e := range surviving {
				buf.WriteByte('\t')
				if e.name != "" {
					buf.WriteString(e.name)
					buf.WriteByte(' ')
				}
				buf.WriteByte('"')
				buf.WriteString(e.path)
				buf.WriteString("\"\n")
			}
			buf.WriteByte(')')
		}

		return []analysis.TextEdit{{
			Pos:     genDecl.Pos(),
			End:     genDecl.End(),
			NewText: buf.Bytes(),
		}}
	}
	return nil
}

type importEntry struct {
	name string // local name, empty if default
	path string
}
