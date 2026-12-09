package i18n

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]string{"en": EN, "EN": EN, "en-US": EN, "zh": ZH, "zh-TW": ZH, "zh_Hant": ZH,
		"zh-CN": ZH, "ja": JA, "ja-JP": JA} {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v，預期 %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "fr", "english"} {
		if got, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %q，預期不認得", in, got)
		}
	}
}

func TestT(t *testing.T) {
	defer Set(Current())
	for l, want := range map[string]string{ZH: "標記 3 個", EN: "3 marks", JA: "マーク 3 個"} {
		Set(l)
		if got := T("menu.marks_count", "n", 3); got != want {
			t.Errorf("%s：T = %q，預期 %q", l, got, want)
		}
		if got := Text("menu.mode").String(); got == "menu.mode" {
			t.Errorf("%s：Text 沒有翻譯", l)
		}
	}
	if got := T("no.such.key"); got != "no.such.key" {
		t.Errorf("沒有的代碼應顯示代碼本身，得到 %q", got)
	}
	if got := Set("zh-CN"); got != ZH {
		t.Errorf("簡體中文應使用繁中，得到 %q", got)
	}
	if got := Set("fr"); got != EN {
		t.Errorf("沒有語言包的語言應使用英文，得到 %q", got)
	}
}

func TestErrorf(t *testing.T) {
	defer Set(Current())
	Set(EN)
	base := errors.New("boom")
	err := Errorf("power.shutdown_failed", "err", base)
	if !errors.Is(err, base) || err.Error() != "shutdown failed: boom" {
		t.Errorf("Errorf = %q, Is = %v", err, errors.Is(err, base))
	}
	if got := Error("action.unsupported_platform").Error(); strings.HasPrefix(got, "action.") {
		t.Errorf("Error 沒有翻譯：%q", got)
	}
}

func TestNames(t *testing.T) {
	if !slices.Equal(Languages()[:3], Builtin) {
		t.Errorf("Languages = %v，內建語言應在前面", Languages())
	}
	for l, want := range map[string]string{EN: "English", ZH: "中文", JA: "日本語"} {
		if got := Name(l); got != want {
			t.Errorf("Name(%s) = %q，預期 %q", l, got, want)
		}
	}
	if got := strings.Join(Words(), " / "); got != "Language / 語言 / 言語" {
		t.Errorf("Words = %q", got)
	}
}

// 每種內建語言的字串和基準語言（繁中）一樣多，{名稱} 參數也一致。
func TestPacksComplete(t *testing.T) {
	for _, l := range Builtin {
		if p := Lint(l); len(p) > 0 {
			t.Errorf("%s：\n%s", l, strings.Join(p, "\n"))
		}
	}
}

// 語言包裡不可以留下 fmt 的格式動詞（參數一律寫成 {名稱}）。
func TestNoFmtVerbs(t *testing.T) {
	verb := regexp.MustCompile(`%[-+#0]*\d*(?:\.\d+)?[dsvqwfx]`)
	err := fs.WalkDir(locales, "locales", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := locales.ReadFile(path)
		if err != nil {
			return err
		}
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			return err
		}
		for k, v := range m {
			if verb.MatchString(v) {
				t.Errorf("%s：%s 有格式動詞：%q", path, k, v)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// 程式裡用到的代碼（i18n.T("…")、Errorf、Text、Error）都要在語言包裡。
// 用字串組出來的代碼（例如 "pattern." + 名稱）由各套件的測試檢查。
func TestKeysUsedExist(t *testing.T) {
	re := regexp.MustCompile(`i18n\.(?:T|Errorf|Text|Error)\("([^"]+)"`)
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "dist") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !strings.HasSuffix(m[1], ".") && !Has(m[1]) {
				t.Errorf("%s：語言包沒有 %q", path, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// 外掛語言包：新增語言、覆蓋內建文字；HTML 之類的內容不會被載入。
func TestLoadDir(t *testing.T) {
	defer Set(Current())
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "fr.json"), []byte(`{"lang.name": "Français", "menu.mode": "Mode", "menu.monitors": "<b>Écrans</b>"}`), 0o644)
	if p := LoadDir(dir); len(p) != 1 || p[0].Key != "menu.monitors" {
		t.Errorf("問題 = %v，預期只拒絕 menu.monitors", p)
	}
	if !slices.Contains(Languages(), "fr") || Name("fr") != "Français" {
		t.Errorf("外掛語言沒有加入：%v %q", Languages(), Name("fr"))
	}
	Set("fr")
	if got := T("menu.monitors"); got != "Monitors" { // 被拒絕的字串用英文補上
		t.Errorf("被拒絕的字串應使用英文，得到 %q", got)
	}
	if got := T("menu.select_all"); got != "Select all" { // 缺的字串用英文補上
		t.Errorf("缺的字串應使用英文，得到 %q", got)
	}
}
