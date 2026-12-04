package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type finding struct {
	pos  token.Position
	text string
}

func checkPath(root string) ([]finding, error) {
	root = filepath.Clean(root)
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if absRoot != wd && !strings.HasPrefix(absRoot, wd+string(os.PathSeparator)) {
		return nil, fmt.Errorf("root %q is outside working directory", root)
	}

	fset := token.NewFileSet()
	var findings []finding

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error { //nolint:gosec // G703: absRoot is cleaned and required to stay under the process working directory
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules":
				return fs.SkipDir
			default:
				return nil
			}
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		fileFindings, err := checkFile(fset, path)
		if err != nil {
			return err
		}
		findings = append(findings, fileFindings...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return findings, nil
}

func checkFile(fset *token.FileSet, path string) ([]finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if isGeneratedFile(file) {
		return nil, nil
	}

	var findings []finding
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if allowedComment(comment.Text) {
				continue
			}
			findings = append(findings, finding{
				pos:  fset.Position(comment.Pos()),
				text: comment.Text,
			})
		}
	}
	return findings, nil
}

func isGeneratedFile(file *ast.File) bool {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if isGeneratedMarker(comment.Text) {
				return true
			}
		}
	}
	return false
}

func isGeneratedMarker(text string) bool {
	body := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text, "//"), "/*"))
	body = strings.TrimSuffix(body, "*/")
	body = strings.TrimSpace(body)
	return strings.HasPrefix(body, "Code generated") && strings.Contains(body, "DO NOT EDIT")
}

func allowedComment(text string) bool {
	if isGeneratedMarker(text) {
		return true
	}
	if strings.HasPrefix(text, "/*") {
		return false
	}
	if !strings.HasPrefix(text, "//") {
		return false
	}

	body := strings.TrimPrefix(text, "//")
	if isBuildConstraint(body) {
		return true
	}
	if isDirective(body) {
		return true
	}
	if strings.HasPrefix(body, "#nosec") {
		return true
	}
	return false
}

func isBuildConstraint(body string) bool {
	return strings.HasPrefix(body, "go:build") || strings.HasPrefix(body, " +build ") || body == " +build"
}

func isDirective(body string) bool {
	if strings.HasPrefix(body, "line ") || strings.HasPrefix(body, "extern ") || strings.HasPrefix(body, "export ") {
		return true
	}

	colon := strings.Index(body, ":")
	if colon <= 0 || colon+1 >= len(body) {
		return false
	}
	for i := 0; i <= colon+1; i++ {
		if i == colon {
			continue
		}
		b := body[i]
		if ('a' <= b && b <= 'z') || ('0' <= b && b <= '9') {
			continue
		}
		return false
	}
	return true
}
