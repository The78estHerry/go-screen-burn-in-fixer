package ui

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/image/font/sfnt"
)

// TestFontCoversSourceStrings 檢查專案裡所有字串常值的字元都在內嵌字型中，
// 避免介面出現方框（缺字）。缺字時執行 tools/fontsubset/subset.py 重新產生字型。
func TestFontCoversSourceStrings(t *testing.T) {
	f, err := sfnt.Parse(fontData)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	missing := map[rune][]string{}

	root := filepath.Join("..", "..")
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// cmd/ 是開發工具，文字只輸出到終端機，不會畫在畫面上。
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "dist" || d.Name() == "previews" || d.Name() == "cmd") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			for _, r := range s {
				if r < 0x80 || unicode.IsControl(r) || unicode.IsSpace(r) {
					continue
				}
				if gi, err := f.GlyphIndex(&buf, r); err != nil || gi == 0 {
					missing[r] = append(missing[r], path)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for r, paths := range missing {
		t.Errorf("字型缺少 %q（U+%04X），用於 %s", r, r, paths[0])
	}
}

// TestFontCoversPacks 檢查內建語言包的字元都有字形：日文用 JP 子集，JP 沒有的再用 TC；其他語言用 TC。
func TestFontCoversPacks(t *testing.T) {
	tc, err := sfnt.Parse(fontData)
	if err != nil {
		t.Fatal(err)
	}
	jp, err := sfnt.Parse(fontDataJP)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	has := func(f *sfnt.Font, r rune) bool {
		gi, err := f.GlyphIndex(&buf, r)
		return err == nil && gi != 0
	}
	paths, err := filepath.Glob(filepath.Join("..", "i18n", "locales", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("找不到語言包：%v", err)
	}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		isJA := filepath.Base(path) == "ja.json"
		seen := map[rune]bool{}
		for k, v := range m {
			for _, r := range v {
				if r < 0x80 || unicode.IsControl(r) || unicode.IsSpace(r) || seen[r] {
					continue
				}
				seen[r] = true
				if isJA {
					if !has(jp, r) {
						t.Errorf("%s：日文字型缺少 %q（U+%04X），用於 %s", path, r, r, k)
					}
				} else if !has(tc, r) {
					t.Errorf("%s：字型缺少 %q（U+%04X），用於 %s", path, r, r, k)
				}
			}
		}
	}
}
