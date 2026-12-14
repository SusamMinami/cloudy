package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// drawQueries are the element questions answered from a node of the pass
// that built it. Asked from inside a painter they answer about a pass that
// is over, which mygo stops with "element from pass N used in pass M" and
// takes the app down. Such a query belongs in the build, its answer kept.
var drawQueries = map[string]bool{
	"Hovered": true, "Dragged": true, "Pressed": true, "Clicked": true,
	"Released": true, "Bounds": true, "Focused": true, "ScrollY": true,
	"DoubleClicked": true,
}

// drawImpurities lists the queries an element's painter asks: "line: name".
func drawImpurities(src string) (out []string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		return []string{"parse: " + err.Error()}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Draw" {
			return true
		}
		lit, ok := call.Args[0].(*ast.FuncLit)
		if !ok {
			return true
		}
		ast.Inspect(lit.Body, func(m ast.Node) bool {
			inner, ok := m.(*ast.CallExpr)
			if !ok {
				return true
			}
			if s, ok := inner.Fun.(*ast.SelectorExpr); ok && drawQueries[s.Sel.Name] {
				if id, ok := s.X.(*ast.Ident); ok && id.Name != "p" && id.Name != "r" {
					out = append(out, "line: "+s.Sel.Name)
				}
			}
			return true
		})
		return true
	})
	return out
}

// No painter in the package asks after the pass its element was built in.
func TestPaintersAskTheBuild(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if bad := drawImpurities(string(src)); len(bad) > 0 {
			t.Errorf("%s asks from a painter: %v", filepath.Base(name), bad)
		}
	}
}

// A painter's own code is allowed: only the elements are not.
func TestDrawImpuritiesBites(t *testing.T) {
	bad := `package x
func f(grab ui.Element) {
	grab.Draw(func(p *ui.Painter, r ui.Rect) {
		if grab.Hovered() {
			p.Fill(r, ui.RGBA(255, 255, 255, 0.8), 2)
		}
	})
}`
	if got := drawImpurities(bad); len(got) != 1 {
		t.Fatalf("the bad sample gave %v, want one", got)
	}
	good := `package x
func f(grab ui.Element) {
	hover := grab.Hovered()
	grab.Draw(func(p *ui.Painter, r ui.Rect) {
		_ = hover
		p.Fill(r, ui.RGBA(255, 255, 255, 0.8), 2)
	})
}`
	if got := drawImpurities(good); len(got) != 0 {
		t.Fatalf("the good sample gave %v, want none", got)
	}
}
