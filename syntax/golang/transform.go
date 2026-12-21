package golang

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/LarsArtmann/art-dupl/syntax"
)

// trans transforms given golang AST to uniform tree structure.
//
//nolint:funlen,maintidx,nonamedreturns,gocognit // High complexity is inherent to AST transformation
func (t *transformer) trans(
	node ast.Node,
) (o *syntax.Node) {
	o = syntax.NewNode()
	o.Filename = t.filename
	o.EnclosingReturnArity = t.enclosingReturnArity
	o.InterfaceMethod = t.enclosingInterfaceMethod
	st, end := node.Pos(), node.End()
	o.Pos, o.End = int32(
		t.fileset.File(st).Offset(st),
	), int32(
		t.fileset.File(end).Offset(end),
	) // #nosec G115 -- File offsets bounded by int32 in practice

	switch n := node.(type) {
	case *ast.ArrayType:
		o.Type = ArrayType
		t.addWithNilCheck(o, n.Len)
		o.AddChildren(t.trans(n.Elt))

	case *ast.AssignStmt:
		o.Type = encodeSemanticType(AssignStmt, n.Tok.String(), t.config.Mode.HashesIdentifiers())
		for _, e := range n.Rhs {
			o.AddChildren(t.trans(e))
		}

		for _, e := range n.Lhs {
			o.AddChildren(t.trans(e))
		}

	case *ast.BasicLit:
		o.Name = n.Value
		if t.config.Mode.NormalizesLiterals() {
			o.Type = encodeSemanticType(BasicLit, n.Kind.String(), true)
		} else {
			o.Type = encodeSemanticType(BasicLit, n.Value, t.config.Mode.HashesIdentifiers())
		}

	case *ast.BinaryExpr:
		o.Type = encodeSemanticType(BinaryExpr, n.Op.String(), t.config.Mode.HashesIdentifiers())
		o.AddChildren(t.trans(n.X), t.trans(n.Y))

	case *ast.BlockStmt:
		o.Type = BlockStmt

		for _, stmt := range n.List {
			child := t.trans(stmt)
			//art-dupl:accept flag/accumulator assignment idiom (2026-10-16 self-scan)
			child.Statement = true
			o.AddChildren(child)
		}

	case *ast.BranchStmt:
		o.Type = encodeSemanticType(BranchStmt, n.Tok.String(), t.config.Mode.HashesIdentifiers())
		t.addWithNilCheck(o, n.Label)

	case *ast.CallExpr:
		o.Type = CallExpr
		o.AddChildren(t.trans(n.Fun))

		for _, arg := range n.Args {
			o.AddChildren(t.trans(arg))
		}

	case *ast.CaseClause:
		o.Type = CaseClause
		for _, e := range n.List {
			o.AddChildren(t.trans(e))
		}

		t.addBodyStatements(o, n.Body)

	case *ast.ChanType:
		o.Type = encodeSemanticType(ChanType, chanDirString(n.Dir), t.config.Mode.HashesIdentifiers())
		o.AddChildren(t.trans(n.Value))

	case *ast.CommClause:
		o.Type = CommClause
		t.addWithNilCheck(o, n.Comm)

		t.addBodyStatements(o, n.Body)

	case *ast.CompositeLit:
		o.Type = CompositeLit
		t.addWithNilCheck(o, n.Type)

		for _, e := range n.Elts {
			o.AddChildren(t.trans(e))
		}

	case *ast.DeclStmt:
		o.Type = DeclStmt
		o.AddChildren(t.trans(n.Decl))

	case *ast.DeferStmt:
		o.Type = DeferStmt
		o.AddChildren(t.trans(n.Call))

	case *ast.Ellipsis:
		o.Type = Ellipsis
		t.addWithNilCheck(o, n.Elt)

	case *ast.EmptyStmt:
		o.Type = EmptyStmt

	case *ast.ExprStmt:
		o.Type = ExprStmt
		o.AddChildren(t.trans(n.X))

	case *ast.Field:
		if t.config.Mode.HashesIdentifiers() && t.inInterface {
			o.Type = encodeSemanticType(Field, "~interface~", true)
		} else {
			o.Type = Field
		}

		t.addIdentifierNames(o, n.Names)
		o.AddChildren(t.trans(n.Type))

	case *ast.FieldList:
		o.Type = FieldList
		for _, field := range n.List {
			o.AddChildren(t.trans(field))
		}

	case *ast.File:
		o.Type = File

		for _, decl := range n.Decls {
			if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.IMPORT {
				// skip import declarations
				continue
			}

			o.AddChildren(t.trans(decl))
		}

	case *ast.ForStmt:
		o.Type = ForStmt
		t.addWithNilCheck(o, n.Init)
		t.addWithNilCheck(o, n.Cond)
		t.addWithNilCheck(o, n.Post)
		o.AddChildren(t.trans(n.Body))

	case *ast.FuncDecl:
		// Alpha-normalization: build the per-function symbol table before
		// transforming the body so every Ident resolves to its canonical name.
		t.norm.beginFunction()
		t.norm.collectFunctionLocals(n)

		// Semantic hashing: combine receiver type and function name
		// This makes methods on different types semantically distinct,
		// reducing false positives for template patterns like enums.
		receiverType := extractReceiverTypeName(n.Recv)
		funcName := n.Name.Name
		o.Name = funcName
		o.Type = encodeSemanticTypeMulti(
			FuncDecl,
			t.config.Mode.HashesIdentifiers(),
			receiverType,
			funcName,
		)

		// Type-aware interface method detection: when go/types info is
		// available, check if this method satisfies a same-package interface.
		// The flag flows to the actionability layer to suppress
		// interface-contract boilerplate beyond the static stdlib name list.
		switch {
		case t.cached != nil:
			o.InterfaceMethod = t.cached.IsInterfaceMethodAt(t.offset(n.Pos()))
		case t.typeInfo != nil:
			o.InterfaceMethod = IsInterfaceMethod(t.typeInfo, n)

			if o.InterfaceMethod && t.record != nil {
				t.record.RecordInterfaceMethod(t.offset(n.Pos()))
			}
		}

		t.addWithNilCheck(o, n.Recv)
		o.AddChildren(t.trans(n.Name), t.trans(n.Type))

		// Track enclosing return arity for property engine
		//art-dupl:accept transformer state save/restore prologue; FuncDecl/FuncLit symmetry is the point (2026-10-16 self-scan)
		savedArity := t.enclosingReturnArity
		t.enclosingReturnArity = funcReturnArity(n.Type)

		// Propagate InterfaceMethod to body statement nodes so the
		// actionability layer can match interface-method boilerplate at
		// the statement level (FuncDecl nodes are never clone roots in Go
		// files due to the structural filter in FindSyntaxUnits).
		savedIM := t.enclosingInterfaceMethod
		t.enclosingInterfaceMethod = o.InterfaceMethod
		t.addWithNilCheck(o, n.Body)
		t.enclosingInterfaceMethod = savedIM

		t.enclosingReturnArity = savedArity

	case *ast.FuncLit:
		o.Type = FuncLit
		savedArity := t.enclosingReturnArity
		t.enclosingReturnArity = funcReturnArity(n.Type)
		savedIM := t.enclosingInterfaceMethod
		t.enclosingInterfaceMethod = false
		o.AddChildren(t.trans(n.Type), t.trans(n.Body))
		t.enclosingInterfaceMethod = savedIM
		t.enclosingReturnArity = savedArity

	case *ast.FuncType:
		if t.config.Mode.HashesIdentifiers() && t.inInterface {
			o.Type = encodeSemanticType(FuncType, "~interface~", true)
		} else {
			o.Type = FuncType
		}

		t.addWithNilCheck(o, n.TypeParams)
		o.AddChildren(t.trans(n.Params))
		t.addWithNilCheck(o, n.Results)

	case *ast.GenDecl:
		o.Type = encodeSemanticType(GenDecl, n.Tok.String(), t.config.Mode.HashesIdentifiers())
		for _, spec := range n.Specs {
			child := t.trans(spec)
			child.Statement = true
			o.AddChildren(child)
		}

	case *ast.GoStmt:
		o.Type = GoStmt
		o.AddChildren(t.trans(n.Call))

	case *ast.Ident:
		o.Name = n.Name
		// Alpha-normalize the name used for hashing (Semantic mode only).
		// o.Name keeps the original identifier so clone-type classification
		// can still distinguish Type 1 (same names) from Type 2 (renamed).
		nameForHash := n.Name
		if t.config.Mode.NormalizesLocals() {
			nameForHash = t.norm.resolve(n.Name)
			nameForHash = t.encodeTypeIfAware(nameForHash, n, o)
		}

		o.Type = encodeSemanticType(Ident, nameForHash, t.config.Mode.HashesIdentifiers())

	case *ast.IfStmt:
		o.Type = IfStmt
		t.addWithNilCheck(o, n.Init)
		t.addWithNilCheck(o, n.Cond)
		t.addWithNilCheck(o, n.Body)
		// An else-if chain link is itself an if statement: mark it as a
		// statement atom so the serializer emits it as its own token (plus
		// its nested blocks). Without the flag, `else if` bodies were only
		// reachable through the outer composite fingerprint and divergent
		// else-if interiors masked the whole chain (loop-skeleton
		// false-negative class). Plain else blocks stay unflagged; they are
		// reached through the BlockStmt container descent instead.
		if elseIf, ok := n.Else.(*ast.IfStmt); ok {
			elseNode := t.trans(elseIf)
			elseNode.Statement = true
			o.AddChildren(elseNode)
		} else {
			t.addWithNilCheck(o, n.Else)
		}

	case *ast.IncDecStmt:
		o.Type = encodeSemanticType(IncDecStmt, n.Tok.String(), t.config.Mode.HashesIdentifiers())
		o.AddChildren(t.trans(n.X))

	case *ast.IndexExpr:
		o.Type = IndexExpr
		// When go/types data is loaded (--type-aware / --suggest-generics),
		// types.Info.Instances disambiguates generic instantiation
		// (Box[int], f[T](x)) from slice/map indexing (xs[i]). The marker is
		// encoded into the node type so the two no longer hash identically;
		// the instantiated type string lands on VarType for classification
		// and the reuse-existing-generic verdict. Without type info the node
		// type stays plain — the parser cannot make this distinction (plan Q2
		// decision, generics-precision cluster T7).
		if instType, ok := t.instantiationType(n.X); ok {
			o.Type = encodeSemanticType(IndexExpr, instantiationMarker, t.config.Mode.HashesIdentifiers())
			o.VarType = instType
		}

		o.AddChildren(t.trans(n.X), t.trans(n.Index))

	case *ast.IndexListExpr:
		o.Type = IndexListExpr
		if instType, ok := t.instantiationType(n.X); ok {
			o.Type = encodeSemanticType(IndexListExpr, instantiationMarker, t.config.Mode.HashesIdentifiers())
			o.VarType = instType
		}

		o.AddChildren(t.trans(n.X))

		for _, idx := range n.Indices {
			o.AddChildren(t.trans(idx))
		}

	case *ast.InterfaceType:
		o.Type = InterfaceType
		prev := t.inInterface
		t.inInterface = true
		o.AddChildren(t.trans(n.Methods))
		t.inInterface = prev

	case *ast.KeyValueExpr:
		if keyName, ok := structLiteralKeyName(n.Key); ok {
			o.Type = encodeSemanticType(KeyValueExpr, keyName, t.config.Mode.HashesIdentifiers())
		} else {
			o.Type = KeyValueExpr
		}

		t.addKeyValue(o, n.Key, n.Value)

	case *ast.LabeledStmt:
		o.Type = LabeledStmt
		o.AddChildren(t.trans(n.Label), t.trans(n.Stmt))

	case *ast.MapType:
		o.Type = MapType
		t.addKeyValue(o, n.Key, n.Value)

	case *ast.ParenExpr:
		o.Type = ParenExpr
		o.AddChildren(t.trans(n.X))

	case *ast.RangeStmt:
		o.Type = RangeStmt
		t.addWithNilCheck(o, n.Key)
		t.addWithNilCheck(o, n.Value)
		o.AddChildren(t.trans(n.X), t.trans(n.Body))

	case *ast.ReturnStmt:
		o.Type = ReturnStmt
		for _, e := range n.Results {
			o.AddChildren(t.trans(e))
		}

	case *ast.SelectStmt:
		o.Type = SelectStmt
		o.AddChildren(t.trans(n.Body))

	case *ast.SelectorExpr:
		o.Name = n.Sel.Name
		o.Type = encodeSemanticType(SelectorExpr, n.Sel.Name, t.config.Mode.HashesIdentifiers())
		o.AddChildren(t.trans(n.X), t.trans(n.Sel))

	case *ast.SendStmt:
		o.Type = SendStmt
		o.AddChildren(t.trans(n.Chan), t.trans(n.Value))

	case *ast.SliceExpr:
		o.Type = SliceExpr
		o.AddChildren(t.trans(n.X))
		t.addWithNilCheck(o, n.Low)
		t.addWithNilCheck(o, n.High)
		t.addWithNilCheck(o, n.Max)

	case *ast.StarExpr:
		o.Type = StarExpr
		o.AddChildren(t.trans(n.X))

	case *ast.StructType:
		o.Type = StructType
		o.AddChildren(t.trans(n.Fields))

	case *ast.SwitchStmt:
		o.Type = SwitchStmt
		t.addWithNilCheck(o, n.Init)
		t.addWithNilCheck(o, n.Tag)
		o.AddChildren(t.trans(n.Body))

	case *ast.TypeAssertExpr:
		o.Type = TypeAssertExpr
		o.AddChildren(t.trans(n.X))
		t.addWithNilCheck(o, n.Type)

	case *ast.TypeSpec:
		o.Name = n.Name.Name
		o.Type = encodeSemanticType(TypeSpec, n.Name.Name, t.config.Mode.HashesIdentifiers())
		o.IsAlias = n.Assign != token.NoPos
		o.AddChildren(t.trans(n.Name))
		t.addWithNilCheck(o, n.TypeParams)
		o.AddChildren(t.trans(n.Type))

	case *ast.TypeSwitchStmt:
		o.Type = TypeSwitchStmt
		t.addWithNilCheck(o, n.Init)
		o.AddChildren(t.trans(n.Assign), t.trans(n.Body))

	case *ast.UnaryExpr:
		o.Type = encodeSemanticType(UnaryExpr, n.Op.String(), t.config.Mode.HashesIdentifiers())
		o.AddChildren(t.trans(n.X))

	case *ast.ValueSpec:
		o.Type = ValueSpec
		t.addIdentifierNames(o, n.Names)

		t.addWithNilCheck(o, n.Type)

		for _, val := range n.Values {
			o.AddChildren(t.trans(val))
		}

	default:
		o.Type = BadNode
	}

	return o
}

// encodeTypeIfAware appends the variable's type to the hash input when
// type-aware mode is active. This prevents false positives like
// time.Time.String matching *big.Int.String.
//
// When typeEraseHash is true (--suggest-generics), VarType is still populated
// on the node for post-detection classification, but the type is NOT encoded
// into the hash so that clones with different concrete types still match —
// enabling generics-extraction candidate detection.
//
// A cached transformer reads the recorded type by offset; a recording one
// writes down what it read, so the next run can.
func (t *transformer) encodeTypeIfAware(nameForHash string, n *ast.Ident, o *syntax.Node) string {
	if !t.norm.isLocal(n.Name) {
		return nameForHash
	}

	if t.cached != nil {
		typeStr, ok := t.cached.IdentTypeAt(t.offset(n.Pos()))
		if !ok {
			return nameForHash
		}

		return t.applyType(nameForHash, typeStr, o)
	}

	if t.typeInfo == nil {
		return nameForHash
	}

	typeStr := identTypeString(t.typeInfo, n)
	if typeStr == "" {
		return nameForHash
	}

	if t.record != nil {
		t.record.RecordIdentType(t.offset(n.Pos()), typeStr)
	}

	return t.applyType(nameForHash, typeStr, o)
}

// applyType stores the type string on the node and appends it to the hash
// input unless the hash is erased.
func (t *transformer) applyType(nameForHash, typeStr string, o *syntax.Node) string {
	o.VarType = typeStr
	if !t.typeEraseHash {
		return nameForHash + "\x00" + typeStr
	}

	return nameForHash
}

// offset returns the byte offset of pos in the transformed file.
func (t *transformer) offset(pos token.Pos) uint32 {
	return uint32(t.fileset.File(pos).Offset(pos)) // #nosec G115 -- a source file is far below 4 GiB
}

// instantiationMarker is the semantic token that distinguishes a generic
// instantiation (Box[int], f[T](x)) from plain indexing (xs[i]) in the node
// type hash. Only applied when go/types data is available (types.Info.Instances).
const instantiationMarker = "instantiation"

// instantiationType resolves whether expr is the operand of a generic
// instantiation and returns the instantiated type string. Handles the bare
// identifier form (Box[int]) and the selector form (pkg.Box[int]) — go/types
// keys Instances by the identifier denoting the instantiated generic.
func (t *transformer) instantiationType(expr ast.Expr) (string, bool) {
	var genericIdent *ast.Ident

	switch x := expr.(type) {
	case *ast.Ident:
		genericIdent = x
	case *ast.SelectorExpr:
		genericIdent = x.Sel
	default:
		return "", false
	}

	if t.cached != nil {
		return t.cached.InstanceTypeAt(t.offset(genericIdent.Pos()))
	}

	if t.typeInfo == nil {
		return "", false
	}

	inst, ok := t.typeInfo.Instances[genericIdent]
	if !ok || inst.Type == nil {
		return "", false
	}

	typeStr := types.Unalias(inst.Type).String()
	if t.record != nil {
		t.record.RecordInstanceType(t.offset(genericIdent.Pos()), typeStr)
	}

	return typeStr, true
}

// extractReceiverTypeName extracts the type name from a method receiver.
// Returns empty string if there's no receiver or if the type cannot be determined.
// Handles both value receivers (t Type) and pointer receivers (t *Type).
func extractReceiverTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}

	// Get the first field in the receiver (there's typically only one)
	field := recv.List[0]
	if field.Type == nil {
		return ""
	}

	// Handle pointer receiver: *Type
	if starExpr, ok := field.Type.(*ast.StarExpr); ok {
		if ident, ok := starExpr.X.(*ast.Ident); ok {
			return ident.Name
		}

		return ""
	}

	// Handle value receiver: Type
	if ident, ok := field.Type.(*ast.Ident); ok {
		return ident.Name
	}

	return ""
}

// addBodyStatements transforms all statements in a body and adds them as children.
// Each statement is marked as a statement atom for statement-level tokenization.
func (t *transformer) addBodyStatements(o *syntax.Node, body []ast.Stmt) {
	for _, stmt := range body {
		child := t.trans(stmt)
		//art-dupl:accept flag/accumulator assignment idiom (2026-10-16 self-scan)
		child.Statement = true
		o.AddChildren(child)
	}
}

// addIdentifierNames transforms all identifier names and adds them as children.
func (t *transformer) addIdentifierNames(o *syntax.Node, names []*ast.Ident) {
	for _, name := range names {
		o.AddChildren(t.trans(name))
	}
}

// addKeyValue adds transformed key and value nodes as children.
func (t *transformer) addKeyValue(o *syntax.Node, key, value ast.Expr) {
	o.AddChildren(t.trans(key), t.trans(value))
}

// structLiteralKeyName extracts the field-identity string from a
// composite-literal key: plain field names (ast.Ident) and — legal Go
// syntax since 1.27 — nested field selectors for embedded/promoted fields
// (ast.SelectorExpr, e.g. T{A.B: 1}, any depth). Field names are API
// surface and must participate in the semantic encoding so that
// T{A.B: 1} does not collapse into T{X.Y: 2}. Returns false for other
// expressions, leaving the KeyValueExpr unencoded as before.
func structLiteralKeyName(key ast.Expr) (string, bool) {
	switch k := key.(type) {
	case *ast.Ident:
		return k.Name, true
	case *ast.SelectorExpr:
		if base, ok := structLiteralKeyName(k.X); ok {
			return base + "." + k.Sel.Name, true
		}
	}

	return "", false
}

// chanDirString returns a stable string for an ast.ChanDir so that
// send-only, receive-only, and bidirectional channels encode distinctly.
func chanDirString(dir ast.ChanDir) string {
	switch dir {
	case ast.SEND:
		return "send"
	case ast.RECV:
		return "recv"
	default:
		return "both"
	}
}
