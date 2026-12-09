package app

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/The78estHerry/go-screen-burn-in-fixer/actions"
	"github.com/The78estHerry/go-screen-burn-in-fixer/internal/i18n"
	"github.com/The78estHerry/go-screen-burn-in-fixer/internal/ui"
	"github.com/The78estHerry/go-screen-burn-in-fixer/patterns"
	"github.com/The78estHerry/go-screen-burn-in-fixer/program"
	"github.com/The78estHerry/go-screen-burn-in-fixer/screensaver"
)

// uiScale 回傳把邏輯座標（WindowWidth × WindowHeight）放進畫面的縮放比例與左上角位移。
func uiScale(screen *ebiten.Image) (s, ox, oy float64) {
	b := screen.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	s = math.Min(w/WindowWidth, h/WindowHeight)
	return s, (w - WindowWidth*s) / 2, (h - WindowHeight*s) / 2
}

// ── 警告畫面 ─────────────────────────────────────────────

// 警告畫面右上角也有語言切換（使用者指定）：第一次開啟時還沒辦法到選單切換，看不懂英文的人
// 也要能先切成中文再讀警告。點語言、按 ← → 只切換語言，不會離開警告畫面。
type warningScene struct{}

func (warningScene) Update(a *App) error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	lang := langSwitch(&a.cfg, nil)
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) || inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		lang.left()
		return nil
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		s, ox, oy := scaleFor(a.screenW, a.screenH)
		cx, cy := ebiten.CursorPosition()
		mx, my := (float64(cx)-ox)/s, (float64(cy)-oy)/s
		if lang.row.Contains(mx, my) {
			for _, c := range lang.clicks {
				if c.r.Contains(mx, my) {
					c.fn()
				}
			}
			return nil
		}
	}
	if anyInput() {
		a.goMenu()
	}
	return nil
}

func (warningScene) Draw(a *App, screen *ebiten.Image) {
	screen.Fill(ui.ColorBackground)
	s, ox, oy := uiScale(screen)
	cx := ox + WindowWidth/2*s
	f := breathNow()
	langSwitch(&a.cfg, nil).draw(&painter{dst: screen, s: s, ox: ox, oy: oy}, false, false)
	ui.Text(screen, i18n.T("scene.warning"), cx, oy+150*s, 44*s, dimmed(ui.ColorWarning, f), ui.Center)
	// 警告內文在語言包的 scene.warning.body，一行一句（空行分段）。
	lines := strings.Split(i18n.T("scene.warning.body"), "\n")
	const top, lineH = 240.0, 36.0
	for i, l := range lines {
		ui.Text(screen, l, cx, oy+(top+float64(i)*lineH)*s, 22*s, dimmed(ui.ColorText, f), ui.Center)
	}
	// 「按任意鍵」放在說明下方（行數多的語言跟著往下）。
	hintY := max(560, top+float64(len(lines)-1)*lineH+62)
	ui.Text(screen, i18n.T("scene.press_any_key_or_click_to"), cx, oy+hintY*s, 20*s, dimmed(ui.ColorDim, f), ui.Center)
	// 語言切換的說明用每種語言的「語言」一詞並列，看不懂目前語言的人也知道怎麼切換。
	ui.Text(screen, "← →  "+strings.Join(i18n.Words(), " / "), cx, oy+(hintY+36)*s, 16*s, dimmed(ui.ColorDim, f), ui.Center)
}

// ── 播放 Burn-In ─────────────────────────────────────────

type playScene struct {
	prog  program.Program
	timer time.Duration

	start       time.Time
	paused      bool
	pausedAt    time.Time
	pausedTotal time.Duration
	shift       time.Duration // ←/→ 切換圖樣造成的節目時間位移
	frame       int

	info       *infoBar
	lastIdx    int
	lastCursor [2]int
}

func newPlayScene(p program.Program, timer time.Duration, infoSetting int) *playScene {
	cx, cy := ebiten.CursorPosition()
	return &playScene{prog: p, timer: timer, start: time.Now(), info: newInfoBar(infoSetting), lastCursor: [2]int{cx, cy}}
}

// elapsed 回傳實際播放的時間（不含暫停）。
func (s *playScene) elapsed() time.Duration {
	now := time.Now()
	if s.paused {
		now = s.pausedAt
	}
	return now.Sub(s.start) - s.pausedTotal
}

// position 回傳目前的段落與段落內的時間。
func (s *playScene) position() (int, time.Duration) {
	t := s.elapsed() + s.shift
	if total := s.prog.Total(); t < 0 {
		t = t%total + total
	}
	return s.prog.At(t)
}

func (s *playScene) Update(a *App) error {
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
	}
	if err != nil || a.scene != s {
		return err
	}
	if cx, cy := ebiten.CursorPosition(); cx != s.lastCursor[0] || cy != s.lastCursor[1] {
		s.lastCursor = [2]int{cx, cy}
		s.info.flash()
	}
	if idx, _ := s.position(); idx != s.lastIdx { // 換圖樣時顯示資訊列
		s.lastIdx = idx
		s.info.flash()
	}
	if !s.paused {
		s.frame++
	}
	if a.up == nil && s.elapsed() >= s.timer { // 多螢幕時只由主程式計時
		return a.finishPlay()
	}
	return nil
}

// command 執行按鍵指令。子程式把指令交給主程式；主程式執行後把播放位置送給所有子程式。
func (s *playScene) command(a *App, cmd string) error {
	if a.up != nil {
		a.up.send(cmd)
		return nil
	}
	switch cmd {
	case "esc":
		if a.opts.SkipMenu {
			return ebiten.Termination
		}
		a.leave()
		return nil
	case "pause":
		s.setPaused(!s.paused)
	case "next":
		idx, off := s.position()
		s.shift += s.prog[idx].Duration - off
	case "prev":
		idx, off := s.position()
		if off < time.Second { // 段落剛開始時，跳到上一段；否則回到這一段的開頭
			prev := (idx - 1 + len(s.prog)) % len(s.prog)
			off += s.prog[prev].Duration
		}
		s.shift -= off
		s.lastIdx = -1 // 回到同一段的開頭也顯示資訊列
	default:
		return nil
	}
	s.sync(a)
	return nil
}

func (s *playScene) setPaused(p bool) {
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

// sync 把播放位置送給所有子程式。
func (s *playScene) sync(a *App) {
	paused := 0
	if s.paused {
		paused = 1
	}
	a.broadcast("pos %d %d", int64(s.elapsed()+s.shift), paused)
}

func (s *playScene) remote(a *App, cmd string, args []string) error {
	if a.up == nil { // 主程式：子程式回報的按鍵
		return s.command(a, cmd)
	}
	if cmd == "pos" && len(args) == 2 {
		t, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return nil
		}
		s.setPaused(args[1] == "1")
		s.shift = time.Duration(t) - s.elapsed()
	}
	return nil
}

func (s *playScene) Draw(a *App, screen *ebiten.Image) {
	idx, off := s.position()
	if p, ok := patterns.Get(s.prog[idx].Pattern); ok {
		p.Draw(screen, patterns.State{Frame: s.frame, Time: off.Seconds()})
	}
	state := ""
	if s.paused {
		state = i18n.T("scene.paused")
	}
	seg := s.prog[idx]
	where := i18n.T("scene.segment_of", "n", idx+1, "total", len(s.prog))
	if seg.PatternTotal > 0 { // 洗牌：顯示這個圖樣在這一輪已播放的時間
		where = i18n.T("scene.this_round", "played", formatDuration(seg.Played+off), "total", formatDuration(seg.PatternTotal))
	}
	line1 := i18n.T("scene.left_fps", "pattern", seg.Pattern, "where", where, "time", formatDuration(s.timer-s.elapsed()), "fps", fmt.Sprintf("%.0f", ebiten.ActualFPS()), "state", state)
	s.info.draw(screen, line1, i18n.T("scene.esc_menu_space_pause_change_pattern"))
}

// formatDuration 把時間格式化成 h:mm:ss 或 m:ss。
func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Round(time.Second).Seconds())
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec/60%60, sec%60)
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

// ── 關機 / 睡眠前倒數 ────────────────────────────────────

type countdownScene struct {
	action     actions.After
	duration   time.Duration
	start      time.Time
	lastCursor [2]int
}

func newCountdownScene(action actions.After, d time.Duration) *countdownScene {
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
	cx, cy := ebiten.CursorPosition()
	return &countdownScene{action: action, duration: d, start: time.Now(), lastCursor: [2]int{cx, cy}}
}

func (s *countdownScene) Update(a *App) error {
	cx, cy := ebiten.CursorPosition()
	moved := math.Hypot(float64(cx-s.lastCursor[0]), float64(cy-s.lastCursor[1])) > 10
	if anyInput() || moved { // 取消
		a.leave()
		return nil
	}
	if time.Since(s.start) < s.duration {
		return nil
	}
	if a.opts.DryRun {
		log.Print(i18n.T("log.test_mode_countdown_finished_skipped", "action", s.action.Label()))
		a.showMessage(i18n.T("scene.test_mode_dry_run_would_now", "action", s.action.Verb()), 10*time.Second, func() error {
			a.goMenu()
			return nil
		})
		return nil
	}
	if err := actions.Execute(s.action); err != nil {
		a.showMessage(i18n.T("scene.could_not", "action", s.action.Verb(), "err", err), time.Minute, func() error {
			a.goMenu()
			return nil
		})
		return nil
	}
	if s.action == actions.Shutdown {
		return ebiten.Termination
	}
	// 從睡眠喚醒後回到選單；帶參數執行時直接結束。
	if a.opts.SkipMenu {
		return ebiten.Termination
	}
	a.goMenu()
	return nil
}

func (s *countdownScene) remote(a *App, cmd string, _ []string) error {
	if cmd == "esc" { // 在其他螢幕上按了鍵：取消
		a.leave()
	}
	return nil
}

func (s *countdownScene) Draw(a *App, screen *ebiten.Image) {
	screen.Fill(ui.ColorBackground)
	sc, ox, oy := uiScale(screen)
	cx := ox + WindowWidth/2*sc
	elapsed := time.Since(s.start)
	left := s.duration - elapsed
	f := breath(elapsed) // 從最亮開始呼吸
	ui.Text(screen, s.action.CountdownTitle(), cx, oy+200*sc, 40*sc, dimmed(ui.ColorText, f), ui.Center)
	ui.Text(screen, fmt.Sprintf("%d", int(math.Ceil(left.Seconds()))), cx, oy+280*sc, 120*sc, dimmed(ui.ColorWarning, f), ui.Center)
	ui.Text(screen, i18n.T("scene.press_any_key_click_or_move"), cx, oy+480*sc, 24*sc, dimmed(ui.ColorDim, f), ui.Center)
	if a.opts.DryRun {
		ui.Text(screen, i18n.T("scene.test_mode_nothing_will_actually_happen"), cx, oy+530*sc, 20*sc, dimmed(ui.ColorDim, f), ui.Center)
	}
}

// 呼吸效果：停留在畫面上的文字（倒數、警告、訊息、資訊列）亮度在 100% 與 breathMin 之間
// 以餘弦曲線緩慢起伏，一個循環 breathPeriod，避免同樣亮度的文字一直停在同一個位置造成烙印。
const (
	breathPeriod = 6 * time.Second
	breathMin    = 0.45
)

var breathStart = time.Now()

// breathNow 回傳目前的亮度倍率（所有畫面共用同一個節奏）。
func breathNow() float64 { return breath(time.Since(breathStart)) }

// breath 回傳經過 t 時的亮度倍率（從 100% 開始）。
func breath(t time.Duration) float64 {
	phase := 2 * math.Pi * float64(t) / float64(breathPeriod)
	return breathMin + (1-breathMin)*(0.5+0.5*math.Cos(phase))
}

// dimmed 把顏色朝背景色調暗：f = 1 是原色，f = 0 是背景色。
func dimmed(c color.Color, f float64) color.Color {
	r, g, b, _ := c.RGBA()
	br, bg, bb, _ := ui.ColorBackground.RGBA()
	mix := func(v, base uint32) uint8 { return uint8((float64(base) + (float64(v)-float64(base))*f) / 257) }
	return color.RGBA{mix(r, br), mix(g, bg), mix(b, bb), 0xff}
}

// ── 螢幕保護 ─────────────────────────────────────────────

// 螢幕保護開始後這段時間內不理會滑鼠移動，避免切換畫面時的微小移動直接結束。
const saverGrace = time.Second

type saverScene struct {
	saver      screensaver.Saver
	start      time.Time
	lastCursor [2]int
	sent       bool
}

func newSaverScene(name string) *saverScene {
	sv, ok := screensaver.Get(name)
	if !ok {
		sv = screensaver.All()[0]
	}
	return &saverScene{saver: sv, start: time.Now()}
}

func (s *saverScene) Update(a *App) error {
	cx, cy := ebiten.CursorPosition()
	if time.Since(s.start) < saverGrace {
		s.lastCursor = [2]int{cx, cy}
		return nil
	}
	moved := math.Hypot(float64(cx-s.lastCursor[0]), float64(cy-s.lastCursor[1])) > 20
	if anyInput() || moved {
		if a.up != nil { // 子程式：交給主程式結束所有螢幕
			if !s.sent {
				a.up.send("esc")
				s.sent = true
			}
			return nil
		}
		return s.exit(a)
	}
	return nil
}

func (s *saverScene) exit(a *App) error {
	if a.cfg.SaverExit == SaverExitQuit {
		return ebiten.Termination
	}
	a.leave()
	return nil
}

func (s *saverScene) remote(a *App, cmd string, _ []string) error {
	if cmd == "esc" && a.up == nil {
		return s.exit(a)
	}
	return nil
}

func (s *saverScene) Draw(a *App, screen *ebiten.Image) {
	s.saver.Draw(screen, screensaver.State{Time: time.Since(s.start).Seconds(), Now: time.Now()})
}

// ── 訊息 ─────────────────────────────────────────────────

type messageScene struct {
	msg   string
	until time.Time
	next  func() error
}

func (s *messageScene) Update(a *App) error {
	if anyInput() || time.Now().After(s.until) {
		return s.next()
	}
	return nil
}

func (s *messageScene) Draw(a *App, screen *ebiten.Image) {
	screen.Fill(ui.ColorBackground)
	sc, ox, oy := uiScale(screen)
	cx := ox + WindowWidth/2*sc
	f := breathNow()
	ui.Text(screen, s.msg, cx, oy+300*sc, 24*sc, dimmed(ui.ColorText, f), ui.Center)
	ui.Text(screen, i18n.T("scene.press_any_key_to_continue"), cx, oy+400*sc, 20*sc, dimmed(ui.ColorDim, f), ui.Center)
}
