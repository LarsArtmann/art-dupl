package golang

import (
	"context"
	"encoding/json"
	"go/ast"
	"slices"
	"time"

	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
)

// CachedTypes holds what a later run needs in place of a file's type
// information: everything the transformer and the generic-declaration index
// read from go/types, keyed by byte offset in the file, plus the package
// path and the file's generic declarations. A run that loads type information
// records it (PreloadedAST.Record); a later run reads it (PreloadedAST.Cached)
// and produces the same token stream without loading anything.
//
// Positions are offsets, not token.Pos values, so they survive the different
// file set a cached run parses the file with.
type CachedTypes struct {
	// PkgPath is the import path of the file's package; it qualifies the
	// names in GenericDecls.
	PkgPath string `json:"pkg_path"`
	// IdentTypes maps the offset of a local identifier to the type string
	// appended to its hash and stored on Node.VarType.
	IdentTypes map[uint32]string `json:"ident_types"`
	// InstanceTypes maps the offset of an instantiated generic identifier
	// (Box in Box[int], or Sel in pkg.Box[int]) to the instantiated type.
	InstanceTypes map[uint32]string `json:"instance_types"`
	// InterfaceMethods lists the offsets of the function declarations that
	// satisfy a same-package interface.
	InterfaceMethods []uint32 `json:"interface_methods"`
	// GenericDecls maps each generic declaration of the file, qualified by
	// PkgPath, to its number of type parameters.
	GenericDecls map[string]int `json:"generic_decls"`
}

// RecordIdentType notes the type string of the identifier at offset.
func (c *CachedTypes) RecordIdentType(offset uint32, typeStr string) {
	if c.IdentTypes == nil {
		c.IdentTypes = make(map[uint32]string)
	}

	c.IdentTypes[offset] = typeStr
}

// RecordInstanceType notes the instantiated type of the generic identifier
// at offset.
func (c *CachedTypes) RecordInstanceType(offset uint32, typeStr string) {
	if c.InstanceTypes == nil {
		c.InstanceTypes = make(map[uint32]string)
	}

	c.InstanceTypes[offset] = typeStr
}

// RecordInterfaceMethod notes that the function declaration at offset
// satisfies a same-package interface.
func (c *CachedTypes) RecordInterfaceMethod(offset uint32) {
	c.InterfaceMethods = append(c.InterfaceMethods, offset)
}

// IdentTypeAt returns the recorded type string of the identifier at offset.
func (c *CachedTypes) IdentTypeAt(offset uint32) (string, bool) {
	typeStr, ok := c.IdentTypes[offset]

	return typeStr, ok
}

// InstanceTypeAt returns the recorded instantiated type of the generic
// identifier at offset.
func (c *CachedTypes) InstanceTypeAt(offset uint32) (string, bool) {
	typeStr, ok := c.InstanceTypes[offset]

	return typeStr, ok
}

// IsInterfaceMethodAt reports whether the function declaration at offset was
// recorded as satisfying a same-package interface.
func (c *CachedTypes) IsInterfaceMethodAt(offset uint32) bool {
	return slices.Contains(c.InterfaceMethods, offset)
}

// genericDeclsOfFile returns the generic declarations of a preloaded file:
// qualified name to number of type parameters, the per-file share of
// CollectGenericDecls. A nil entry or one without an AST yields nil.
func genericDeclsOfFile(pre *PreloadedAST) map[string]int {
	if pre == nil || pre.File == nil {
		return nil
	}

	var decls map[string]int

	for _, decl := range pre.File.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Type == nil || d.Type.TypeParams == nil {
				continue
			}

			if count := typeParamCount(d.Type.TypeParams); count > 0 {
				decls = setDeclCount(decls, qualifiedDeclName(pre.PkgPath, d.Name.Name), count)
			}

		case *ast.GenDecl:
			for _, spec := range d.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.TypeParams == nil {
					continue
				}

				if count := typeParamCount(typeSpec.TypeParams); count > 0 {
					decls = setDeclCount(decls, qualifiedDeclName(pre.PkgPath, typeSpec.Name.Name), count)
				}
			}
		}
	}

	return decls
}

func setDeclCount(decls map[string]int, name string, count int) map[string]int {
	if decls == nil {
		decls = make(map[string]int)
	}

	decls[name] = count

	return decls
}

// NewCachedTypes builds the cache entry of a preloaded file from what the
// transformer recorded into record. It returns nil when record is nil, so a
// run that recorded nothing writes nothing.
func NewCachedTypes(record *CachedTypes, pre *PreloadedAST) *CachedTypes {
	if record == nil {
		return nil
	}

	record.PkgPath = pre.PkgPath
	record.GenericDecls = genericDeclsOfFile(pre)

	return record
}

// TypeCacheStats counts what the type-load cache did in one run.
type TypeCacheStats struct {
	// ModulesHit were served from the cache without a type-check.
	ModulesHit int
	// ModulesLoaded missed and were type-checked; their entries were then
	// written.
	ModulesLoaded int
	// FileHits and FileMisses count the requested files of the hit attempts.
	FileHits   int
	FileMisses int
	// WriteErrors counts entries the store refused; the analysis is not
	// affected.
	WriteErrors int
	// Listing is the wall time spent listing package graphs, which a hit
	// still pays.
	Listing time.Duration
}

// cachedModuleLoader returns a module load that serves a module from the
// cache when every requested file has an entry, and otherwise loads it as
// before and writes its entries. A module whose package graph cannot be
// listed is loaded without the cache, so a listing failure never costs a
// run its type information.
func cachedModuleLoader(store TypeCacheStore, next moduleLoadFunc, stats *TypeCacheStats) moduleLoadFunc {
	return func(ctx context.Context, moduleDir string, files []string, eraseHash bool, result TypeAwareData) error {
		keyer := newTypeCacheKeyer()

		start := time.Now()
		graph, err := listPackageGraph(ctx, moduleDir, files)
		addListing(stats, time.Since(start))

		if err != nil {
			return next(ctx, moduleDir, files, eraseHash, result)
		}

		if cached, complete := lookupModule(store, keyer, graph, files, eraseHash, stats); complete {
			for path, pre := range cached {
				result[path] = pre
			}

			if stats != nil {
				stats.ModulesHit++
			}

			return nil
		}

		if err := next(ctx, moduleDir, files, eraseHash, result); err != nil {
			return err
		}

		writeModule(store, keyer, graph, result, stats)

		if stats != nil {
			stats.ModulesLoaded++
		}

		return nil
	}
}

func addListing(stats *TypeCacheStats, spent time.Duration) {
	if stats != nil {
		stats.Listing += spent
	}
}

// lookupModule returns the cached entries of the requested files. complete
// is false when a requested file that belongs to a package has no readable
// entry: the module is then loaded as a whole. A requested file that belongs
// to no package gets no type information today either and is reported as
// skipped by the loader.
func lookupModule(
	store TypeCacheStore,
	keyer *typeCacheKeyer,
	graph *packageGraph,
	files []string,
	eraseHash bool,
	stats *TypeCacheStats,
) (TypeAwareData, bool) {
	cached := make(TypeAwareData, len(files))

	for _, file := range files {
		pkg := graph.byFile[file]
		if pkg == nil {
			continue
		}

		document, ok := store.Get(keyer.fileKey(file, pkg))

		var entry CachedTypes
		if !ok || json.Unmarshal(document, &entry) != nil {
			countHit(stats, false)

			return nil, false
		}

		countHit(stats, true)
		cached[file] = &PreloadedAST{Cached: &entry, EraseHash: eraseHash}
	}

	return cached, true
}

func countHit(stats *TypeCacheStats, hit bool) {
	if stats == nil {
		return
	}

	if hit {
		stats.FileHits++
	} else {
		stats.FileMisses++
	}
}

// writeModule stores an entry for every file of a loaded module that got
// type information. A store that refuses an entry costs the next run a load,
// nothing else.
func writeModule(
	store TypeCacheStore,
	keyer *typeCacheKeyer,
	graph *packageGraph,
	result TypeAwareData,
	stats *TypeCacheStats,
) {
	for path, pre := range result {
		if pre == nil || pre.File == nil {
			continue
		}

		pkg := graph.byFile[path]
		if pkg == nil {
			continue
		}

		document, err := jsonutil.Marshal(recordedEntry(pre))
		if err != nil || store.Put(keyer.fileKey(path, pkg), document) != nil {
			if stats != nil {
				stats.WriteErrors++
			}
		}
	}
}

// recordedEntry runs a recording transform over the preloaded file and
// returns its cache entry: the transform reads what the real one will read,
// and the record holds it by byte offset.
func recordedEntry(pre *PreloadedAST) *CachedTypes {
	record := &CachedTypes{}
	t := &transformer{
		fileset:  pre.Fset,
		filename: pre.File.Name.Name,
		config:   DefaultParseConfig(),
		norm:     newNormalizer(true),
		typeInfo: pre.TypeInfo,
		record:   record,
	}

	_ = t.trans(pre.File)

	return NewCachedTypes(record, pre)
}
