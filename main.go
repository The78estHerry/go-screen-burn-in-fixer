// go-screen-burn-in-fixer：即時全螢幕播放螢幕修復畫面（burn-in fix）與螢幕保護畫面。
//
// 不帶參數執行時顯示警告畫面與設定選單；帶播放相關參數時跳過選單直接播放。
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/The78estHerry/go-screen-burn-in-fixer/actions"
	"github.com/The78estHerry/go-screen-burn-in-fixer/app"
	"github.com/The78estHerry/go-screen-burn-in-fixer/checks"
	"github.com/The78estHerry/go-screen-burn-in-fixer/display"
	"github.com/The78estHerry/go-screen-burn-in-fixer/internal/i18n"
	"github.com/The78estHerry/go-screen-burn-in-fixer/patterns"
	"github.com/The78estHerry/go-screen-burn-in-fixer/program"
	"github.com/The78estHerry/go-screen-burn-in-fixer/screensaver"
)

// 這些參數代表「直接播放」：有任何一個時跳過警告畫面與設定選單。
var playFlags = map[string]bool{"program": true, "timer": true, "after": true, "screensaver": true, "monitor": true,
	"check": true, "shuffle": true, "shuffle-slice": true, "child": true, "spot": true}

// initLang 在定義參數之前決定介面語言（參數說明也要翻譯）：先載入外掛語言包（設定檔旁邊的 lang/），
// 命令列的 -lang 優先，其次是設定檔，都沒有時跟著系統語言。
func initLang() {
	for _, p := range i18n.LoadDir(app.LangDir()) {
		log.Print(i18n.T("log.language_pack_skipped", "problem", p))
	}
	args := os.Args[1:]
	for i, arg := range args {
		name, val, hasVal := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if !strings.HasPrefix(arg, "-") || name != "lang" {
			continue
		}
		if !hasVal && i+1 < len(args) {
			val = args[i+1]
		}
		if l, ok := i18n.Parse(val); ok {
			i18n.Set(l)
			return
		}
	}
	cfg, _ := app.LoadConfig(app.ConfigPath())
	i18n.Set(cfg.UILang())
}

func main() {
	initLang()
	langFlag := flag.String("lang", "", i18n.T("cli.interface_language_en_english_or_zh"))
	progFlag := flag.String("program", "", i18n.T("cli.program_list_e_g_gray_noise"))
	timerFlag := flag.Duration("timer", 0, i18n.T("cli.play_time_e_g_30m_1h"))
	afterFlag := flag.String("after", "", i18n.T("cli.action_when_time_is_up_quit"))
	saverFlag := flag.String("screensaver", "", i18n.T("cli.screensaver_name"))
	monitorFlag := flag.String("monitor", "1", i18n.T("cli.monitors_to_use_from_1_comma"))
	listFlag := flag.Bool("list", false, i18n.T("cli.list_all_patterns_screensavers_and_test"))
	listMonitorsFlag := flag.Bool("list-monitors", false, i18n.T("cli.list_monitors"))
	windowedFlag := flag.Bool("windowed", false, i18n.T("cli.play_in_a_window_for_development"))
	dryRunFlag := flag.Bool("dry-run", false, i18n.T("cli.for_testing_do_not_actually_shut"))
	countdownFlag := flag.Duration("countdown", 60*time.Second, i18n.T("cli.countdown_before_shutdown_sleep"))
	snapshotFlag := flag.String("snapshot", "", i18n.T("cli.for_development_save_each_screen_as"))
	checkFlag := flag.String("check", "", i18n.T("cli.start_testing_right_away_e_g"))
	grayLevelsFlag := flag.Int("gray-levels", 0, i18n.T("cli.number_of_gray_steps_2_256"))
	grayMinFlag := flag.Int("gray-min", -1, i18n.T("cli.darkest_value_of_gray_field_0"))
	grayMaxFlag := flag.Int("gray-max", -1, i18n.T("cli.brightest_value_of_gray_field_0"))
	grayFieldStepsFlag := flag.Int("gray-field-steps", 0, i18n.T("cli.number_of_gray_field_steps_4"))
	shuffleFlag := flag.Bool("shuffle", false, i18n.T("cli.shuffle_burn_in_patterns_cut_each"))
	sliceFlag := flag.Int("shuffle-slice", -1, i18n.T("cli.seconds_per_slice_when_shuffling_0"))
	seedFlag := flag.Uint64("seed", 0, i18n.T("cli.random_seed_for_shuffling_default_random"))
	spotFlag := flag.String("spot", "", i18n.T("cli.start_spot_repair_right_away_play"))
	spotSizeFlag := flag.Int("spot-size", 0, i18n.T("cli.spot_repair_square_size_pixels_16"))
	childFlag := flag.String("child", "", i18n.T("cli.internal_child_process_for_multi_monitor"))
	infoBarFlag := flag.Int("info-bar", -2, i18n.T("cli.internal_info_bar_setting"))
	flag.CommandLine.SetOutput(os.Stderr)
	flag.Usage = func() {
		attachConsole()
		fmt.Fprintln(os.Stderr, i18n.T("cli.usage_go_screen_burn_in_fixer"))
		flag.PrintDefaults()
	}
	flag.Parse()

	langArg := ""
	if *langFlag != "" {
		l, ok := i18n.Parse(*langFlag)
		if !ok {
			fatal(i18n.T("cli.invalid_lang_value", "value", fmt.Sprintf("%q", *langFlag), "langs", strings.Join(i18n.Languages(), ", ")))
		}
		langArg = l
	}

	if *listFlag || *listMonitorsFlag {
		attachConsole()
		if *listFlag {
			printList()
		}
		if *listMonitorsFlag {
			printMonitors()
		}
		return
	}

	cfgPath := app.ConfigPath()
	cfg, err := app.LoadConfig(cfgPath)
	if err != nil {
		log.Print(i18n.T("log.invalid_settings_file_using_defaults", "err", err))
	}
	if *langFlag != "" {
		cfg.Lang = langArg
	}
	i18n.Set(cfg.UILang())
	opts := app.Options{
		ConfigPath: cfgPath,
		Windowed:   *windowedFlag,
		DryRun:     *dryRunFlag,
		Countdown:  *countdownFlag,
		Seed:       *seedFlag,
		Child:      *childFlag != "",
	}

	flag.Visit(func(f *flag.Flag) {
		if playFlags[f.Name] {
			opts.SkipMenu = true
		}
	})
	if opts.SkipMenu {
		// 直接播放：參數只用於這次執行，不會寫回設定檔。
		opts.Program = cfg.Program()
		if *progFlag != "" {
			if opts.Program, err = program.Parse(*progFlag); err != nil {
				fatal(err.Error())
			}
		}
		if len(opts.Program) == 0 {
			opts.Program = program.Default()
		}
		switch {
		case *timerFlag > 0:
			opts.Timer = *timerFlag
		case *progFlag != "":
			opts.Timer = opts.Program.Total()
		default:
			opts.Timer = cfg.Timer()
		}
		if *afterFlag != "" {
			if cfg.After, err = actions.ParseAfter(*afterFlag); err != nil {
				fatal(err.Error())
			}
		}
		if *saverFlag != "" {
			if _, ok := screensaver.Get(*saverFlag); !ok {
				fatal(i18n.T("cli.no_screensaver_named", "name", fmt.Sprintf("%q", *saverFlag)))
			}
			cfg.Screensaver = *saverFlag
		}
		cfg.Mode = app.ModeBurnIn
		if cfg.Monitors, err = parseMonitors(*monitorFlag); err != nil {
			fatal(err.Error())
		}
		if *shuffleFlag {
			cfg.Shuffle = true
		}
		if *sliceFlag >= 0 {
			cfg.Shuffle = true
			cfg.ShuffleSlice = *sliceFlag
		}
		if *infoBarFlag != -2 {
			cfg.InfoBar = *infoBarFlag
		}
		if *checkFlag != "" {
			if err := applyCheckFlag(&cfg, *checkFlag); err != nil {
				fatal(err.Error())
			}
			cfg.Mode = app.ModeCheck
		}
		if *grayLevelsFlag != 0 {
			cfg.GrayLevels = checks.ClampGrayLevels(*grayLevelsFlag)
		}
		if *grayMinFlag >= 0 {
			cfg.GrayMin = *grayMinFlag
		}
		if *grayMaxFlag >= 0 {
			cfg.GrayMax = *grayMaxFlag
		}
		if *grayFieldStepsFlag != 0 {
			cfg.GrayFieldN = *grayFieldStepsFlag
		}
		cfg.GrayMin, cfg.GrayMax, cfg.GrayFieldN = checks.ClampGrayField(cfg.GrayMin, cfg.GrayMax, cfg.GrayFieldN)
		if *spotFlag != "" {
			if _, ok := patterns.Get(*spotFlag); !ok {
				fatal(i18n.T("cli.no_pattern_named", "name", fmt.Sprintf("%q", *spotFlag)))
			}
			cfg.SpotPattern = *spotFlag
			cfg.Mode = app.ModeSpot
		}
		if *spotSizeFlag != 0 {
			cfg.SpotSize = app.ClampSpotSize(*spotSizeFlag)
		}
		switch *childFlag {
		case "":
		case string(app.ModeBurnIn), string(app.ModeCheck), string(app.ModeScreensaver), string(app.ModeSpot):
			cfg.Mode = app.Mode(*childFlag)
		default:
			fatal(i18n.T("cli.invalid_child_value", "value", fmt.Sprintf("%q", *childFlag)))
		}
		if cfg.Mode == app.ModeSpot && *timerFlag <= 0 {
			opts.Timer = cfg.SpotTimer()
		}
	}
	opts.Config = cfg

	if *snapshotFlag != "" {
		attachConsole()
		ebiten.SetWindowSize(320, 240)
		if err := app.Snapshot(opts, *snapshotFlag); err != nil {
			fatal(err.Error())
		}
		return
	}

	ebiten.SetWindowTitle("go-screen-burn-in-fixer")
	ebiten.SetWindowSize(app.WindowWidth, app.WindowHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(ebiten.SyncWithFPS) // 每次畫面更新都換一格雜訊，配合螢幕的更新率
	a := app.New(opts)
	err = ebiten.RunGame(a)
	a.Close()
	if err != nil {
		fatal(err.Error())
	}
	actions.KeepAwake(false)
	if !opts.SkipMenu {
		if err := a.Config().Save(cfgPath); err != nil {
			log.Print(i18n.T("log.cannot_save_settings", "err", err))
		}
	}
}

// parseMonitors 解析 -monitor 參數："1"、"1,2"、"all"（從 1 開始），回傳從 0 開始的編號。
func parseMonitors(s string) ([]int, error) {
	if strings.EqualFold(strings.TrimSpace(s), "all") {
		var ms []int
		for i := range ebiten.AppendMonitors(nil) {
			ms = append(ms, i)
		}
		return ms, nil
	}
	var ms []int
	for _, part := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 1 {
			return nil, i18n.Errorf("cli.invalid_monitor_value_e_g_1", "value", fmt.Sprintf("%q", s))
		}
		ms = append(ms, n-1)
	}
	return ms, nil
}

// applyCheckFlag 依 -check 參數設定要進行的檢查項目與秒數（依參數中的順序）。
func applyCheckFlag(cfg *app.Config, s string) error {
	byName := map[string]app.CheckItemConfig{}
	for _, it := range cfg.CheckItems {
		byName[it.Check] = it
	}
	var items []app.CheckItemConfig
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, secs, hasSecs := strings.Cut(part, ":")
		it, ok := byName[name]
		if !ok {
			return i18n.Errorf("cli.no_test_item_named", "name", fmt.Sprintf("%q", name))
		}
		it.Enabled = true
		switch {
		case !hasSecs:
		case secs == "manual":
			it.Seconds = app.Manual
		default:
			n, err := strconv.Atoi(secs)
			if err != nil || n <= 0 {
				return i18n.Errorf("cli.invalid_seconds_for_test_item_use", "item", name, "value", fmt.Sprintf("%q", secs))
			}
			it.Seconds = n
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		return errors.New(i18n.T("cli.check_does_not_name_any_test"))
	}
	cfg.CheckItems = items
	return nil
}

func printList() {
	fmt.Println(i18n.T("cli.burn_in_patterns"))
	for _, p := range patterns.All() {
		fmt.Printf("  %-15s %s\n", p.Name(), p.Description())
	}
	fmt.Println(i18n.T("cli.screensavers"))
	for _, s := range screensaver.All() {
		fmt.Printf("  %-15s %s\n", s.Name(), s.Description())
	}
	fmt.Println(i18n.T("cli.test_items"))
	for _, c := range checks.All() {
		fmt.Printf("  %-15s %s\n", c.Name(), i18n.T("cli.test_item_steps", "desc", c.Description(), "n", len(c.Steps())))
	}
}

func printMonitors() {
	ds, err := display.Displays()
	if err != nil {
		fmt.Println(i18n.T("cli.cannot_get_monitor_information"), err)
		return
	}
	for i, d := range ds {
		fmt.Println(i18n.T("app.monitor_prefix", "n", i+1) + d.Label())
		if d.EDID != nil {
			fmt.Println("   " + i18n.T("cli.edid_manufacturer_native", "maker", d.EDID.Manufacturer, "native", d.EDID.Native))
		}
	}
}

// fatal 顯示錯誤並結束。以 GUI 程式執行（沒有主控台）時改用訊息視窗顯示。
func fatal(msg string) {
	if attachConsole() {
		fmt.Fprintln(os.Stderr, i18n.T("cli.error"), msg)
	} else {
		messageBox("go-screen-burn-in-fixer", msg)
	}
	os.Exit(1)
}
