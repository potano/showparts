// Copyright © 2026 Michael Thompson
// SPDX-License-Identifier: GPL-2.0-or-later

// Patches partitions.go in the current directory

//go:build ignore
// +build ignore

package main

import (
	"os"
	"log"
	"go/ast"
	"go/token"
	"go/parser"
	"go/printer"
)


const targetFile = "partitions.go"
const partitionTypeDataVarName = "partitionTypeData"
const partitionTypeTypeName = "PartitionType"


var partitionTypes []string
var partitionTypeDeclared map[string]bool = map[string]bool{}


var pos2line func (pf func () token.Pos) int


func valueSpecVarName(vs *ast.ValueSpec) string {
	if len(vs.Names) > 0 {
		return vs.Names[0].Name
	}
	return ""
}


func valueSpecTypeName(vs *ast.ValueSpec) string {
	if vs.Type != nil {
		if t, is := vs.Type.(*ast.Ident); is {
			return t.Name
		}
	}
	return ""
}


func scanPartitionTypeData(td *ast.ValueSpec) {
	if _, is := td.Type.(*ast.ArrayType); !is {
		log.Fatalf("%s is not an array", partitionTypeDataVarName)
	}
	if len(td.Values) != 1 {
		log.Fatalf("%s is not a one-element array", partitionTypeDataVarName)
	}
	if cd, is := td.Values[0].(*ast.CompositeLit); !is {
		log.Fatal("expected to have composite literal")
	} else {
		for _, e := range cd.Elts {
			switch pte := e.(type) {
			case *ast.CompositeLit:
				processPartitionTypeEntry(pte)
			}
		}
	}
}


func processPartitionTypeEntry(pte *ast.CompositeLit) {
	var symbol string
	for _, e := range pte.Elts {
		if kv, is := e.(*ast.KeyValueExpr); !is {
			log.Fatalf("expecting key-value expression at line %d", pos2line(e.Pos))
		} else if k, is := kv.Key.(*ast.Ident); is && k.Name == "enum" {
			if v, is := kv.Value.(*ast.Ident); !is {
				log.Fatalf("enumeration is not a symbol (line %d)", pos2line(v.Pos))
			} else {
				symbol = v.Name
			}
			break
		}
	}
	if len(symbol) == 0 {
		log.Fatalf("no enum symbol given for definition at line %d", pos2line(pte.Pos))
	}
	if partitionTypeDeclared[symbol] {
		log.Fatalf("redefinition of enum constant at line %d", pos2line(pte.Pos))
	}
	partitionTypeDeclared[symbol] = true
	partitionTypes = append(partitionTypes, symbol)
}


func repopulatePartitionTypeEnumNode(node *ast.GenDecl) {
	node.Specs = nil
	for i, pt := range partitionTypes {
		vnode := &ast.ValueSpec{
			Names: []*ast.Ident{{Name: pt}},
		}
		if i == 0 {
			vnode.Type = &ast.Ident{Name: partitionTypeTypeName}
			vnode.Values = []ast.Expr{&ast.Ident{Name: "iota"}}
		}
		node.Specs = append(node.Specs, vnode)
	}
}


func main() {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, targetFile, nil, parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}
	pos2line = func (pf func () token.Pos) int { p := pf(); return fset.File(p).Line(p) }

	var partitionTypeEnumNode *ast.GenDecl

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.VAR:
				vv := d.Specs[0].(*ast.ValueSpec)
				switch valueSpecVarName(vv) {
				case partitionTypeDataVarName:
					scanPartitionTypeData(vv)
				}
			case token.CONST:
				cc := d.Specs[0].(*ast.ValueSpec)
				switch valueSpecTypeName(cc) {
				case partitionTypeTypeName:
					partitionTypeEnumNode = d
				}
			}
		}
	}

	if partitionTypeEnumNode == nil {
		partitionTypeEnumNode = &ast.GenDecl{Tok: token.CONST}
		file.Decls = append(file.Decls, partitionTypeEnumNode)
	}
	repopulatePartitionTypeEnumNode(partitionTypeEnumNode)

	fh, err := os.Create(targetFile)
	if err != nil {
		log.Fatal(err)
	}
	printer.Fprint(fh, fset, file)
	fh.Close()
}

