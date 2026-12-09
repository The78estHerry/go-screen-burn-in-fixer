// Package i18n 是介面語言：文字放在語言包（locales/<語言>.json），程式只用代碼取字串。
//
// 實作用 go-desktop-kit 的 desktop/i18n：
//   - 內建英文、繁體中文、日文三個語言包（嵌入 exe）；另外可以把 <語言>.json 放進外掛資料夾
//     （exe 旁邊的 lang/，見 app.LangDir）新增語言或覆蓋內建文字。語言包只收純文字。
//   - 缺的字串依序用英文、繁體中文（文字最初以繁中撰寫）補上，都沒有時顯示代碼。
//   - 預設跟著系統語言：中文（含簡中）用繁中，日文用日文，其他用英文；選單可以手動切換並記住。
//
// 文字在繪製（或輸出）的當下才用 T 取得，所以切換語言會立刻生效。參數寫成 {名稱}，
// 翻譯時可以依語法調整順序：T("menu.marks", "n", 3) → "標記 3 個"。
package i18n

import (
	"embed"
	"fmt"
	"slices"
	"sort"

	kit "github.com/The78estHerry/go-desktop-kit/desktop/i18n"
)

// 內建語言。
const (
	EN = "en"    // 英文：缺字時第一個後備
	ZH = "zh-TW" // 繁體中文：基準語言（第二個後備）
	JA = "ja"    // 日文
)

// Builtin 是內建語言，依選單上的順序。
var Builtin = []string{EN, ZH, JA}

//go:embed locales/*.json
var locales embed.FS

var (
	cat   = kit.New(EN)
	names = map[string]string{} // 各語言自己的名稱（lang.name），例如 "日本語"
	words = map[string]string{} // 各語言的「語言」一詞（lang.word）
)

func init() {
	cat.SetBase(ZH)
	if p := cat.LoadFS(locales, "locales"); len(p) > 0 {
		// 內建語言包是程式的一部分，有問題代表開發錯誤。
		panic(fmt.Sprintf("內建語言包有問題: %v", p))
	}
	refresh()
}

// LoadDir 載入外掛資料夾裡的語言包（資料夾不存在不算錯誤）。回傳沒有載入的檔案或字串，
// 其餘照常使用。
func LoadDir(dir string) []kit.Problem {
	p := cat.LoadDir(dir)
	refresh()
	return p
}

// refresh 重新整理各語言的名稱（只在載入語言包時執行，不在繪製時切換語言）。
func refresh() {
	cur := cat.Language()
	for _, l := range cat.Languages() {
		cat.SetLanguage(l)
		names[l], words[l] = cat.T("lang.name"), cat.T("lang.word")
	}
	cat.SetLanguage(cur)
}

// Languages 回傳所有語言：內建語言在前（英文、繁中、日文），外掛語言依代碼排序。
func Languages() []string {
	all := cat.Languages()
	out := slices.Clone(Builtin)
	var extra []string
	for _, l := range all {
		if !slices.Contains(out, l) {
			extra = append(extra, l)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// Name 回傳語言自己的名稱，例如 ja → "日本語"；沒有 lang.name 的外掛語言用代碼。
func Name(lang string) string {
	if n, ok := names[lang]; ok && n != "lang.name" {
		return n
	}
	return lang
}

// Words 回傳每種語言的「語言」一詞（去掉重複），給還看不懂目前語言的人找到切換的地方。
func Words() []string {
	var out []string
	for _, l := range Languages() {
		if w := words[l]; w != "" && w != "lang.word" && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// Set 切換語言；沒有語言包的語言對應到最接近的一個（例如 zh-CN → zh-TW），回傳實際使用的語言。
func Set(lang string) string { return cat.SetLanguage(lang) }

// Current 回傳目前的語言。
func Current() string { return cat.Language() }

// Parse 解析設定檔或命令列的語言（en、zh、zh-TW、ja、外掛語言的代碼…）。
// 舊版設定檔的 "zh" 對應到 zh-TW。沒有對應的語言包時回傳 false。
func Parse(s string) (string, bool) {
	l := kit.Match([]string{s}, Languages(), "")
	return l, l != ""
}

// System 回傳依系統語言選出的語言：中文（含簡中）用繁中，其他對不上的用英文。
func System() string { return kit.Match(kit.SystemLanguages(), Languages(), EN) }

// T 回傳 key 在目前語言的文字。args 是名稱與值輪流排列，取代文字裡的 {名稱}；
// 值用 fmt.Sprint 轉成文字（需要特定格式時先自己格式化，例如 fmt.Sprintf("%.1f", v)）。
func T(key string, args ...any) string {
	if len(args) < 2 {
		return cat.T(key)
	}
	pairs := make([]string, 0, len(args))
	for i := 0; i+1 < len(args); i += 2 {
		pairs = append(pairs, fmt.Sprint(args[i]), fmt.Sprint(args[i+1]))
	}
	return cat.TNamed(key, pairs...)
}

// Errorf 是 T 的錯誤版本。args 中的 error 值會被包起來（errors.Is／As 照樣可用）。
func Errorf(key string, args ...any) error {
	e := &wrapped{msg: T(key, args...)}
	for i := 1; i < len(args); i += 2 {
		if err, ok := args[i].(error); ok {
			e.err = err
			break
		}
	}
	return e
}

type wrapped struct {
	msg string
	err error
}

func (e *wrapped) Error() string { return e.msg }
func (e *wrapped) Unwrap() error { return e.err }

// Text 是一段文字的代碼，給 init() 時就建立的資料（圖樣、檢查項目的說明）使用：
// 存代碼，顯示時才用 String() 依目前語言取得文字。
type Text string

// String 回傳目前語言的文字。
func (t Text) String() string { return T(string(t)) }

// Error 是套件層級的錯誤值（errors.Is 比對用）：存代碼，Error() 被呼叫時才依目前語言決定訊息。
type Error string

func (e Error) Error() string { return T(string(e)) }

// Lint 檢查 lang 和基準語言（繁中）比較，缺少、多出或 {名稱} 不一致的字串（測試用）。
func Lint(lang string) []string { return cat.Lint(lang) }

// Has 回傳基準語言是否有 key（測試用：確認程式用到的代碼都存在）。
func Has(key string) bool {
	cur := cat.Language()
	defer cat.SetLanguage(cur)
	cat.SetLanguage(ZH)
	return cat.T(key) != key
}
