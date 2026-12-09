package screensaver

import (
	"strings"
	"testing"

	"github.com/The78estHerry/go-screen-burn-in-fixer/internal/i18n"
)

// 每個項目的說明在每種內建語言下都有翻譯（不是顯示代碼）。
func TestDescriptionsTranslated(t *testing.T) {
	defer i18n.Set(i18n.Current())
	for _, l := range i18n.Builtin {
		i18n.Set(l)
		for _, p := range All() {
			if d := p.Description(); d == "" || strings.HasSuffix(d, "."+p.Name()) {
				t.Errorf("%s／%s：沒有翻譯 %q", l, p.Name(), d)
			}
		}
	}
}
