package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "generate" {
		fmt.Fprintf(os.Stderr, "usage: %s generate <templates-dir>\n", os.Args[0])
		os.Exit(1)
	}
	dir := os.Args[2]
	files := []string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".tmpl") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed reading templates: %v\n", err)
		os.Exit(1)
	}
	sort.Strings(files)
	builder := strings.Builder{}
	builder.WriteString("package main\n\nimport \"html/template\"\n\nvar pageTemplates = template.Must(template.New(\"pages\").Parse(`")
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to read template %s: %v\n", file, err)
			os.Exit(1)
		}
		builder.WriteString("\n")
		builder.WriteString(string(data))
		builder.WriteString("\n")
	}
	builder.WriteString("`))\n")
	if err := os.WriteFile("templ_gen.go", []byte(builder.String()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write templ_gen.go: %v\n", err)
		os.Exit(1)
	}
}
