// go-ast emits source ranges for Go declarations without building the package.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
)

type declaration struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Start int    `json:"start_line"`
	End   int    `json:"end_line"`
}

func declarations(source io.Reader, filename string) ([]declaration, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, filename, source, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	results := make([]declaration, 0, len(file.Decls))
	add := func(kind, name string, node ast.Node) {
		results = append(results, declaration{
			Kind:  kind,
			Name:  name,
			Start: files.PositionFor(node.Pos(), false).Line,
			End:   files.PositionFor(node.End(), false).Line,
		})
	}
	for _, node := range file.Decls {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Recv == nil || len(node.Recv.List) == 0 {
				add("function", node.Name.Name, node)
				continue
			}
			receiver := receiverName(node.Recv.List[0].Type)
			add("method", receiver+"."+node.Name.Name, node)
		case *ast.GenDecl:
			for _, spec := range node.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					add("type", spec.Name.Name, spec)
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						add(node.Tok.String(), name.Name, spec)
					}
				}
			}
		}
	}
	return results, nil
}

func receiverName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.StarExpr:
		return receiverName(expr.X)
	case *ast.IndexExpr:
		return receiverName(expr.X)
	case *ast.IndexListExpr:
		return receiverName(expr.X)
	case *ast.ParenExpr:
		return receiverName(expr.X)
	default:
		return "<unresolved>"
	}
}

func main() {
	result, err := declarations(os.Stdin, "input.go")
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
