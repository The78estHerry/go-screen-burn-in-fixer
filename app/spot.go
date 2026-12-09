package app

import (
	"fmt"
	"image/color"
	"log"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/The78estHerry/go-screen-burn-in-fixer/internal/i18n"
	"github.com/The78estHerry/go-screen-burn-in-fixer/patterns"
)

// 局部修復：黑底上只在小方塊裡播放 Burn-In 圖樣，用來喚醒少數卡住的像素，
// 畫面其他地方保持全黑（不刺眼，OLED 也不會額外老化）。
//
// 方塊放在這個螢幕的標記位置（檢查模式點一下標記的地方），每個標記一個；沒有標記時放在畫面中央。
// 拖曳方塊、點空白處新增、右鍵移除都會直接改寫標記：標記代表「有問題的位置」，
// 下次檢查或局部修復都會用到。

// 游標停止移動後保持顯示的時間（之後隱藏，避免游標一直停在畫面上）。
const spotCursorDuration = 3 * time.Second

type spotScene struct {
	pats  []patterns.Pattern
	pat   int // 目前的圖樣（pats 的索引）
	size  int // 方塊邊長（螢幕像素）
	timer time.Duration

	start       time.Time
	paused      bool
	pausedAt    time.Time
	pausedTotal time.Duration
	frame       int

	spots  []Mark // 方塊中心；edited 為 false 且沒有標記時，畫在畫面中央
	edited bool   // 使用者移動、新增或移除過方塊

	drag       int // 拖曳中的方塊（-1 代表沒有）
	dragDX     int
	dragDY     int
	dragMoved  bool
	lastCursor [2]int
	cursorOn   bool
	cursorTill time.Time

	info *infoBar
	img  *ebiten.Image // 繪製方塊用的離屏影像（size × size）
}

func newSpotScene(a *App, pattern string, size int, timer time.Duration) *spotScene {
	cx, cy := ebiten.CursorPosition()
	s := &spotScene{
		pats: patterns.All(), size: ClampSpotSize(size), timer: timer, start: time.Now(), drag: -1,
		info: newInfoBar(a.cfg.InfoBar), lastCursor: [2]int{cx, cy},
		spots: append([]Mark(nil), a.marks()...),
	}
	for i, p := range s.pats {
		if p.Name() == pattern {
			s.pat = i
		}
	}
	return s
}

// elapsed 回傳實際播放的時間（不含暫停）。
func (s *spotScene) elapsed() time.Duration {
	now := time.Now()
	if s.paused {
		now = s.pausedAt
	}
	return now.Sub(s.start) - s.pausedTotal
}

func (s *spotScene) setPaused(p bool) {
	if p == s.paused {
		return
	}
	if p {
		s.pausedAt = time.Now()
	} else {
		s.pausedTotal += time.Since(s.pausedAt)
	}
	s.paused = p
}

// positions 回傳要畫的方塊中心：還沒編輯過、也沒有標記時是畫面中央。
func (s *spotScene) positions(w, h int) []Mark {
	if len(s.spots) == 0 && !s.edited {
		return []Mark{{X: w / 2, Y: h / 2}}
	}
	return s.spots
}

// hit 回傳 (x, y) 所在的方塊（重疊時取最上面的，也就是最後畫的）；沒有時回傳 -1。
func (s *spotScene) hit(x, y int, ps []Mark) int {
	half := s.size / 2
	for i := len(ps) - 1; i >= 0; i-- {
		if x >= ps[i].X-half && x < ps[i].X-half+s.size && y >= ps[i].Y-half && y < ps[i].Y-half+s.size {
			return i
		}
	}
	return -1
}

func (s *spotScene) Update(a *App) error {
	s.info.update()
	var err error
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		return s.command(a, "esc")
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		err = s.command(a, "pause")
	case inpututil.IsKeyJustPressed(ebiten.KeyRight):
		err = s.command(a, "next")
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft):
		err = s.command(a, "prev")
	case inpututil.IsKeyJustPressed(ebiten.KeyEqual), inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd):
		err = s.resize(a, 1)
	case inpututil.IsKeyJustPressed(ebiten.KeyMinus), inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract):
		err = s.resize(a, -1)
	}
	if err != nil || a.scene != s {
		return err
	}
	if _, wy := ebiten.Wheel(); wy > 0 {
		err = s.resize(a, 1)
	} else if wy < 0 {
		err = s.resize(a, -1)
	}
	if err != nil {
		return err
	}

	s.updateMouse(a)
	if !s.paused {
		s.frame++
	}
	if a.up == nil && s.elapsed() >= s.timer { // 多螢幕時只由主程式計時
		a.saveConfig()
		return a.finishPlay()
	}
	return nil
}

// updateMouse 處理拖曳、新增、移除方塊，以及游標的顯示與隱藏。
func (s *spotScene) updateMouse(a *App) {
	cx, cy := ebiten.CursorPosition()
	if cx != s.lastCursor[0] || cy != s.lastCursor[1] {
		s.lastCursor = [2]int{cx, cy}
		s.cursorTill = time.Now().Add(spotCursorDuration)
		s.info.flash()
	}

	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		s.spots = append([]Mark(nil), s.positions(a.screenW, a.screenH)...)
		i := s.hit(cx, cy, s.spots)
		if i < 0 { // 點在空白處：新增一個方塊，並且可以直接拖曳
			s.spots = append(s.spots, Mark{X: cx, Y: cy})
			i = len(s.spots) - 1
			s.dragMoved = true
		} else {
			s.dragMoved = false
		}
		s.drag, s.dragDX, s.dragDY = i, s.spots[i].X-cx, s.spots[i].Y-cy
		s.edited = true
		s.cursorTill = time.Now().Add(spotCursorDuration)
	case s.drag >= 0 && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft):
		if s.dragMoved {
			s.commit(a)
		}
		s.drag = -1
	case s.drag >= 0:
		x := min(max(cx+s.dragDX, 0), a.screenW-1)
		y := min(max(cy+s.dragDY, 0), a.screenH-1)
		if x != s.spots[s.drag].X || y != s.spots[s.drag].Y {
			s.spots[s.drag] = Mark{X: x, Y: y}
			s.dragMoved = true
		}
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
		ps := s.positions(a.screenW, a.screenH)
		if i := s.hit(cx, cy, ps); i >= 0 {
			s.spots = append(append([]Mark(nil), ps[:i]...), ps[i+1:]...)
			s.edited = true
			s.commit(a)
			s.info.flash()
		}
	}

	// 視窗模式（開發測試）一直顯示游標；全螢幕時移動滑鼠或拖曳中才顯示。
	if a.opts.Windowed {
		return
	}
	on := s.drag >= 0 || time.Now().Before(s.cursorTill)
	if on != s.cursorOn {
		s.cursorOn = on
		if on {
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
		} else {
			ebiten.SetCursorMode(ebiten.CursorModeHidden)
		}
	}
}

// commit 把方塊的位置存成這個螢幕的標記（子程式會送給主程式）。
func (s *spotScene) commit(a *App) {
	a.setMarks(append([]Mark(nil), s.spots...))
	a.saveConfig()
}

// resize 放大（dir > 0）或縮小方塊；多螢幕時所有螢幕一起改變。
func (s *spotScene) resize(a *App, dir int) error {
	n := step(spotSizeChoices, nearest(spotSizeChoices, s.size), dir)
	if n == s.size {
		return nil
	}
	s.info.flash()
	return s.command(a, "size", strconv.Itoa(n))
}

// command 執行按鍵指令。子程式把指令交給主程式；主程式執行後把狀態送給所有子程式。
func (s *spotScene) command(a *App, cmd string, args ...string) error {
	if a.up != nil {
		if len(args) > 0 {
			a.up.send("%s %s", cmd, args[0])
		} else {
			a.up.send(cmd)
		}
		if cmd == "size" { // 自己的螢幕先改，不用等主程式回送
			s.applySize(args)
		}
		return nil
	}
	switch cmd {
	case "esc":
		log.Printf("局部修復結束（已播放 %v）", s.elapsed().Round(time.Second))
		a.saveConfig()
		if a.opts.SkipMenu {
			return ebiten.Termination
		}
		a.leave()
		return nil
	case "pause":
		s.setPaused(!s.paused)
	case "next":
		s.pat = (s.pat + 1) % len(s.pats)
		s.info.flash()
	case "prev":
		s.pat = (s.pat - 1 + len(s.pats)) % len(s.pats)
		s.info.flash()
	case "size":
		s.applySize(args)
		a.cfg.SpotSize = s.size
	default:
		return nil
	}
	s.sync(a)
	return nil
}

func (s *spotScene) applySize(args []string) {
	if len(args) == 0 {
		return
	}
	if n, err := strconv.Atoi(args[0]); err == nil {
		s.size = ClampSpotSize(n)
	}
}

// sync 把圖樣、暫停、方塊大小與播放時間送給所有子程式。
func (s *spotScene) sync(a *App) {
	paused := 0
	if s.paused {
		paused = 1
	}
	a.broadcast("spot %s %d %d %d", s.pats[s.pat].Name(), paused, s.size, int64(s.elapsed()))
}

func (s *spotScene) remote(a *App, cmd string, args []string) error {
	if a.up == nil { // 主程式：子程式回報的按鍵
		return s.command(a, cmd, args...)
	}
	if cmd != "spot" || len(args) != 4 {
		return nil
	}
	for i, p := range s.pats {
		if p.Name() == args[0] && i != s.pat {
			s.pat = i
			s.info.flash()
		}
	}
	s.setPaused(args[1] == "1")
	s.applySize(args[2:3])
	if el, err := strconv.ParseInt(args[3], 10, 64); err == nil {
		s.start = time.Now().Add(-time.Duration(el) - s.pausedTotal)
		if s.paused {
			s.pausedAt = time.Now()
		}
	}
	return nil
}

func (s *spotScene) Draw(a *App, screen *ebiten.Image) {
	screen.Fill(color.Black)
	b := screen.Bounds()
	ps := s.positions(b.Dx(), b.Dy())
	if s.img == nil || s.img.Bounds().Dx() != s.size {
		if s.img != nil {
			s.img.Deallocate()
		}
		s.img = ebiten.NewImage(s.size, s.size)
	}
	pt := s.pats[s.pat]
	if len(ps) > 0 {
		s.img.Clear()
		pt.Draw(s.img, patterns.State{Frame: s.frame, Time: s.elapsed().Seconds()})
	}
	half := s.size / 2
	for _, p := range ps {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(p.X-half), float64(p.Y-half))
		screen.DrawImage(s.img, op)
	}

	state := ""
	if s.paused {
		state = i18n.T("　［暫停］", "   [paused]")
	}
	line1 := fmt.Sprintf(i18n.T("局部修復 %s　方塊 %d px × %d　剩餘 %s　%.0f FPS%s", "Spot repair %s   %d px squares × %d   %s left   %.0f FPS%s"),
		pt.Name(), s.size, len(ps), formatDuration(s.timer-s.elapsed()), ebiten.ActualFPS(), state)
	lines := []string{line1}
	if len(ps) == 0 {
		lines = append(lines, i18n.T("沒有方塊：在要修復的位置點一下新增", "No squares: click where you want one"))
	}
	lines = append(lines, i18n.T("Esc 回到選單　空白鍵 暫停　← → 切換圖樣　拖曳 移動方塊　點空白處 新增　右鍵 移除　滾輪／+ - 大小　H 資訊列　按住 S 顯示",
		"Esc menu   Space pause   ← → change pattern   drag move square   click empty area add   right-click remove   wheel / + - size   H info bar   hold S show"))
	s.info.draw(screen, lines...)
}
