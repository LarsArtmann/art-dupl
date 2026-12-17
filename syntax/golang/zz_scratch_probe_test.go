package golang

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestZZScratchProbe(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module fixture\n\ngo 1.27\n")

	validPath := filepath.Join(dir, "valid.go")
	writeFile(t, validPath, "package fixture\n\nfunc Valid() int { return 1 }\n")

	emptyPath := filepath.Join(dir, "empty.go")
	writeFile(t, emptyPath, "")

	wsPath := filepath.Join(dir, "ws.go")
	writeFile(t, wsPath, "\n\n\t\n")

	commentPath := filepath.Join(dir, "comment.go")
	writeFile(t, commentPath, "// only a comment\n")

	vanishedPath := filepath.Join(dir, "vanished.go")

	brokenPath := filepath.Join(dir, "broken.go")
	writeFile(t, brokenPath, "package fixture\n\nfunc Broken( {\n")

	junkPath := filepath.Join(dir, "junk.go")
	writeFile(t, junkPath, "this is not go source at all\n")

	files := []string{validPath, emptyPath, wsPath, commentPath, vanishedPath, brokenPath, junkPath}
	patterns := make([]string, len(files))
	for i, f := range files {
		patterns[i] = "file=" + f
	}

	cfg := &packages.Config{
		Context: context.Background(),
		Dir:     dir,
		Mode:    packages.NeedName | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedFiles,
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	for _, pkg := range pkgs {
		fmt.Printf("pkg id=%q path=%q typesInfo=%v\n", pkg.ID, pkg.PkgPath, pkg.TypesInfo != nil)
		fmt.Printf("  GoFiles=%v\n", pkg.GoFiles)
		fmt.Printf("  CompiledGoFiles=%v\n", pkg.CompiledGoFiles)

		for _, e := range pkg.Errors {
			fmt.Printf("  err kind=%v pos=%q msg=%q\n", e.Kind, e.Pos, e.Msg)
		}

		for _, f := range pkg.Syntax {
			tf := pkg.Fset.File(f.Pos())
			name := "<nil tokfile>"
			if tf != nil {
				name = tf.Name()
			}

			fmt.Printf("  syntax file pos=%v name=%s decls=%d\n", f.Pos(), name, len(f.Decls))
		}
	}
}
