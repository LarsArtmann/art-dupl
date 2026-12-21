package golang

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	"github.com/LarsArtmann/art-dupl/syntax"
)

// cachedTypesSource exercises every read of type information the transformer
// makes: a method that satisfies a same-package interface, locals of three
// different types, an instantiation of a generic declared in the file.
const cachedTypesSource = `package sample

import "time"

type Shape interface {
	Area() float64
}

type Box[T any] struct {
	Value T
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 { return s.Side * s.Side }

func Measure(shapes []Shape, at time.Time) float64 {
	total := 0.0
	box := Box[float64]{Value: 2}

	for _, shape := range shapes {
		total += shape.Area() + box.Value
	}

	if at.IsZero() {
		return total
	}

	return total * 2
}
`

// TestCachedTypesReplayMatchesFreshTransform records the type-derived data
// of a type-aware parse and replays it in a parse that loads nothing: every
// node must come out the same, in both hash dispositions.
func TestCachedTypesReplayMatchesFreshTransform(t *testing.T) {
	for _, eraseHash := range []bool{false, true} {
		t.Run(fmt.Sprintf("erase-hash %t", eraseHash), func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "sample.go")
			writeFile(t, file, cachedTypesSource)

			typeData, err := LoadTypeAwareData(context.Background(), []string{file}, eraseHash)
			if err != nil {
				t.Fatalf("LoadTypeAwareData(%s) failed: %v", file, err)
			}

			pre := typeData.LookupPreloaded(file)
			if pre == nil {
				t.Fatalf("LookupPreloaded(%s) returned nil", file)
			}

			record := &CachedTypes{}
			pre.Record = record

			fresh := transformWithPreloaded(t, file, pre)
			entry := NewCachedTypes(record, pre)

			if len(entry.IdentTypes) == 0 || len(entry.InstanceTypes) == 0 ||
				len(entry.InterfaceMethods) == 0 || len(entry.GenericDecls) == 0 {
				t.Fatalf("the record is incomplete: %s", describeRecord(entry))
			}

			typed, interfaceMethods := countTypeReads(fresh)
			if typed == 0 || interfaceMethods == 0 {
				t.Fatalf(
					"the fresh tree carries %d typed nodes and %d interface-method nodes, so the fixture proves nothing",
					typed,
					interfaceMethods,
				)
			}

			replay := transformWithPreloaded(t, file, &PreloadedAST{Cached: entry, EraseHash: eraseHash})

			assertSameTree(t, fresh, replay, "root")

			freshIndex := CollectGenericDecls(TypeAwareData{file: pre})
			cachedIndex := CollectGenericDecls(TypeAwareData{file: {Cached: entry}})

			if !reflect.DeepEqual(freshIndex, cachedIndex) {
				t.Fatalf("the generic-declaration index differs: %v against %v", freshIndex, cachedIndex)
			}
		})
	}
}

// TestCachedTypesJSONRoundTrip keeps an entry intact through the form the
// type-load cache stores it in.
func TestCachedTypesJSONRoundTrip(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.go")
	writeFile(t, file, cachedTypesSource)

	typeData, err := LoadTypeAwareData(context.Background(), []string{file}, false)
	if err != nil {
		t.Fatalf("LoadTypeAwareData(%s) failed: %v", file, err)
	}

	pre := typeData.LookupPreloaded(file)
	record := &CachedTypes{}
	pre.Record = record

	transformWithPreloaded(t, file, pre)

	entry := NewCachedTypes(record, pre)

	encoded, err := jsonutil.Marshal(entry)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded CachedTypes

	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !reflect.DeepEqual(*entry, decoded) {
		t.Fatalf("the entry changed in the round trip:\n%#v\nagainst\n%#v", *entry, decoded)
	}
}

// transformWithPreloaded parses file through the given preloaded entry.
func transformWithPreloaded(t *testing.T, file string, pre *PreloadedAST) *syntax.Node {
	t.Helper()

	cfg := DefaultParseConfig()
	cfg.Preloaded = pre

	node, _, err := ParseWithLineCountConfig(file, cfg)
	if err != nil {
		t.Fatalf("ParseWithLineCountConfig(%s) failed: %v", file, err)
	}

	return node
}

// countTypeReads counts the nodes that carry a type string and the nodes
// flagged as interface methods.
func countTypeReads(root *syntax.Node) (int, int) {
	if root == nil {
		return 0, 0
	}

	typed := 0
	interfaceMethods := 0

	if root.VarType != "" {
		typed++
	}

	if root.InterfaceMethod {
		interfaceMethods++
	}

	for _, child := range root.Children {
		childTyped, childInterfaceMethods := countTypeReads(child)

		typed += childTyped
		interfaceMethods += childInterfaceMethods
	}

	return typed, interfaceMethods
}

// describeRecord renders the sizes of an entry's parts, for failure messages.
func describeRecord(entry *CachedTypes) string {
	return fmt.Sprintf("%d ident types, %d instance types, %d interface methods, %d generic declarations",
		len(entry.IdentTypes), len(entry.InstanceTypes), len(entry.InterfaceMethods), len(entry.GenericDecls))
}

// assertSameTree fails the test at the first node where the two trees differ
// in any field the transformer writes.
func assertSameTree(t *testing.T, fresh, replay *syntax.Node, path string) {
	t.Helper()

	if fresh == nil || replay == nil {
		if fresh != replay {
			t.Fatalf("%s: one tree ends here and the other does not", path)
		}

		return
	}

	if fresh.Type != replay.Type || fresh.Name != replay.Name || fresh.VarType != replay.VarType ||
		fresh.Fingerprint != replay.Fingerprint || fresh.EnclosingReturnArity != replay.EnclosingReturnArity ||
		fresh.Statement != replay.Statement || fresh.InterfaceMethod != replay.InterfaceMethod ||
		len(fresh.Children) != len(replay.Children) {
		t.Fatalf("%s: type %d against %d, name %q against %q, var type %q against %q, fingerprint %d against %d, "+
			"return arity %d against %d, statement %t against %t, interface method %t against %t, children %d against %d",
			path, fresh.Type, replay.Type, fresh.Name, replay.Name, fresh.VarType, replay.VarType,
			fresh.Fingerprint, replay.Fingerprint, fresh.EnclosingReturnArity, replay.EnclosingReturnArity,
			fresh.Statement, replay.Statement, fresh.InterfaceMethod, replay.InterfaceMethod,
			len(fresh.Children), len(replay.Children))
	}

	for i, child := range fresh.Children {
		assertSameTree(t, child, replay.Children[i], fmt.Sprintf("%s/child %d", path, i))
	}
}
