package patterns

import (
	_ "embed"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/The78estHerry/go-screen-burn-in-fixer/internal/i18n"
)

var (
	//go:embed gray_noise.kage
	grayNoiseSrc string
	//go:embed rgb_noise.kage
	rgbNoiseSrc string
	//go:embed stripes.kage
	stripesSrc string
	//go:embed moving_bar.kage
	movingBarSrc string
)

// 預設參數。
const (
	grayNoiseContrast  = 0.8
	grayNoisePixelSize = 1
	stripeWidth        = 4
	fineStripeWidth    = 1
	solidHoldSeconds   = 0.5
	movingBarPeriod    = 1.5
	movingBarFrac      = 0.125
)

// 說明文字在語言包的 pattern.<名稱>（見 shaderPattern.Description）。
func init() {
	Register(newShaderPattern("gray-noise", grayNoiseSrc, func() map[string]any {
		return map[string]any{"Contrast": float32(grayNoiseContrast), "PixelSize": float32(grayNoisePixelSize)}
	}))
	Register(newShaderPattern("rgb-noise", rgbNoiseSrc, nil))
	for i, name := range []string{"vstripes", "hstripes", "cross"} {
		mode := float32(i)
		for _, v := range []struct {
			suffix string
			width  float32
		}{{"", stripeWidth}, {"-fine", fineStripeWidth}} {
			width := v.width
			Register(newShaderPattern(name+v.suffix, stripesSrc, func() map[string]any {
				return map[string]any{"StripeWidth": width, "Mode": mode}
			}))
		}
	}
	Register(solidCycle{})
	Register(solidFlash{})
	Register(newShaderPattern("moving-bar", movingBarSrc, func() map[string]any {
		return map[string]any{"Period": float32(movingBarPeriod), "BarFrac": float32(movingBarFrac)}
	}))
}

// solidCycle：全螢幕紅 → 綠 → 藍 → 白 → 黑輪播。單色不需要 shader，直接 Fill。
type solidCycle struct{}

var solidColors = []color.RGBA{
	{0xff, 0, 0, 0xff},
	{0, 0xff, 0, 0xff},
	{0, 0, 0xff, 0xff},
	{0xff, 0xff, 0xff, 0xff},
	{0, 0, 0, 0xff},
}

func (solidCycle) Name() string { return "solid-cycle" }
func (solidCycle) Description() string {
	return i18n.T("pattern.solid-cycle")
}

func (solidCycle) Draw(dst *ebiten.Image, st State) {
	i := int(math.Floor(st.Time/solidHoldSeconds)) % len(solidColors)
	dst.Fill(solidColors[i])
}

// solidFlash：每一格依序切換紅 → 綠 → 藍 → 白 → 黑。
// （JScreenFix 的方塊其實是每個像素隨機 8 色、約每 10 ms 換一次，等同 rgb-noise；這個圖樣不是它的做法。）
// 和 solid-cycle 用同樣的顏色，但每格就換一次（60Hz 螢幕每種顏色只停 1/60 秒），
// 讓每個子像素以最快的速度在全亮與全暗之間切換。
type solidFlash struct{}

func (solidFlash) Name() string { return "solid-flash" }
func (solidFlash) Description() string {
	return i18n.T("pattern.solid-flash")
}

func (solidFlash) Draw(dst *ebiten.Image, st State) {
	dst.Fill(solidColors[st.Frame%len(solidColors)])
}
