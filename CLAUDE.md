# go-screen-burn-in-fixer：實作規格（給 Claude Code）

一個**即時全螢幕播放**螢幕修復畫面（burn-in fix）的工具：快速閃爍的雜訊、條紋、純色輪播、移動色條，用來運動面板上每個子像素，減輕暫時性殘影或卡住的像素。另有節奏緩慢的螢幕保護模式。

目標：**單一 exe，放到任何 Windows 電腦點兩下就能執行**，不需要安裝 Go、ffmpeg 或任何 runtime。不產生影片檔，畫面由 GPU 即時算出，所以沒有轉檔時間、沒有壓縮失真，解析度自動跟螢幕一致。

> 所有文件、註解、commit 訊息一律使用台灣繁體中文與台灣用語。
>
> **開工前先讀 [STATUS.md](STATUS.md)**：目前做到哪裡、哪些功能還需要使用者實機確認。開始新工作前先提醒使用者；工作告一段落時更新它。

---

## 1. 背景（為什麼這樣做）

- 原本的做法是下載 YouTube 上的 burn-in fix 影片再轉檔。問題：影片是固定解析度、壓縮後雜訊畫面嚴重失真，換一台電腦或換一種螢幕就要重新轉檔（1080p60 雜訊畫面在 CPU 上轉一次要 1–2 小時）。
- 改成即時產生畫面：每個像素由 GPU shader 用 hash 函式算出，任何解析度、任何更新率都一樣快、一樣清楚。
- 選 Go + [Ebitengine](https://ebitengine.org/)：Windows 上不需要 cgo，`go build` 就能產生單一 exe；Ebitengine 跨平台，之後要支援 macOS / Linux 時，只有 EDID 讀取與電源控制要另外寫。
- **誠實說明**：真正的 OLED 烙印是永久性的面板老化，這類畫面無法修復；對暫時性殘影（image retention）或卡住的像素可能有幫助。README 與程式內都要這樣寫，不可宣稱能「修復烙印」。

---

## 2. 目錄結構

```
main.go                    參數解析、啟動 Ebitengine
console_windows.go         -H windowsgui 建置時接上主控台輸出（-list 等）、錯誤訊息視窗
app/app.go                 App（ebiten.Game）與場景切換：視窗 / 全螢幕、防睡眠
app/scenes.go              警告、Burn-In 播放、倒數、螢幕保護、訊息等場景
app/spot.go                局部修復進行中（黑底小方塊、拖曳／新增／移除，改寫標記）
app/check.go               檢查進行中（依序顯示各階、手動 / 自動、標記、十字游標）
app/infobar.go             資訊列顯示邏輯（不顯示 / N 秒 / 一直顯示、按住 S、H），Burn-In 與檢查共用
app/menu.go                設定選單（四種模式；版面以 1000×720 邏輯座標描述）
app/menu_widgets.go        選單小元件（selector、radio、checkbox、button）
app/config.go              設定檔：exe 旁邊的 go-screen-burn-in-fixer.json
app/multi.go               多螢幕：主程式啟動子程式、以標準輸入／輸出傳送指令（見第 12 節）
app/snapshot.go            開發用：-snapshot 把各畫面存成 PNG（不操作桌面；每種內建語言一份）
internal/gfx/              Kage shader 共用函式（common.kage）、延遲編譯、繪製
internal/i18n/             介面語言：包裝 go-desktop-kit 的 desktop/i18n；語言包 locales/*.json（見第 13 節）
internal/ui/               字型（Noto Sans TC、JP 子集）、顏色、繪圖輔助
patterns/registry.go       Burn-In 圖樣介面 + Register()
patterns/builtin.go        內建圖樣註冊與預設參數；shader 在 patterns/*.kage
screensaver/registry.go    螢幕保護畫面介面 + Register()
screensaver/builtin.go     內建螢幕保護畫面；shader 在 screensaver/*.kage
checks/registry.go         檢查項目介面（Check、可選的 Statuser）+ Register()
checks/builtin.go          內建檢查項目；shader 在 checks/*.kage
program/program.go         節目表（圖樣:秒數序列、總長度、循環）
program/shuffle.go         洗牌：每個圖樣切成小段打散，總時間不變
actions/actions.go         後續動作：quit / shutdown / sleep / screensaver
actions/power_windows.go   防睡眠（SetThreadExecutionState）、關機、睡眠
actions/power_other.go     其他平台：回傳不支援
display/display.go         使用中的顯示器列表
display/display_windows.go QueryDisplayConfig + 登錄檔 EDID（只讀使用中的顯示器）
display/display_other.go   其他平台：回傳不支援
display/edid.go            EDID 解析（與平台無關，有單元測試）
cmd/preview/main.go        開發用：產生 previews/*.mp4（需要 ffmpeg，不會打包進 exe）
tools/fontsubset/subset.py 開發用：產生字型子集（需要 fonttools）
previews/                  預覽影片 + README.md（納入版本控制）
```

相依套件：`github.com/hajimehoshi/ebiten/v2`、`golang.org/x/sys`、`golang.org/x/image`（字型）、`github.com/The78estHerry/go-desktop-kit`（`desktop/i18n`，2026-12-09 使用者同意）。不要再加其他相依套件，除非先和使用者確認。

### 字型

- 內建字型 `internal/ui/NotoSansTC-Subset.otf`、`NotoSansJP-Subset.otf`：Noto Sans TC／JP 子集（SIL OFL 1.1，授權檔 `internal/ui/NotoSansTC-LICENSE.txt`、`NotoSansJP-LICENSE.txt` 必須一起保留）。不可改用微軟正黑體等系統字型（授權不允許再發布）。
- TC 收錄 Big5 常用字 + 專案 `.go` 檔與 en／zh-TW 語言包裡的所有非 ASCII 字元；JP 收錄假名 + ja 語言包裡的字。介面是日文時 `ui.Face` 用 MultiFace（JP 優先，漢字用日文字形，缺的再用 TC）。
- `go test ./internal/ui` 會檢查畫面用到的字串（`cmd/` 除外）與內建語言包是否都有字形；缺字時執行 `python -P tools/fontsubset/subset.py tc <NotoSansTC-Regular.otf> internal/ui/NotoSansTC-Subset.otf`（日文用 `jp <NotoSansJP-Regular.otf> internal/ui/NotoSansJP-Subset.otf`；來源字型在 noto-cjk 的 `Sans/SubsetOTF/`）。

---

## 3. Burn-In 圖樣

### 3.1 介面

```go
type State struct {
    Frame int     // 從 0 開始的影格編號（決定隨機雜訊）
    Time  float64 // 秒（決定移動與輪播）
}

type Pattern interface {
    Name() string        // 參數與檔名使用的名稱，小寫加連字號
    Description() string // 選單與 README 使用的一句說明
    Draw(dst *ebiten.Image, st State)
}
```

- 每個圖樣在 `init()` 呼叫 `patterns.Register(p)`；`patterns.All()` 依註冊順序回傳。
- 畫面必須**只由 (像素座標, Frame, Time, 參數) 決定**，不依賴實際 FPS 或亂數狀態。這樣預覽影片與實際播放完全一致，也能重現。

### 3.2 圖樣清單

| 名稱 | 畫面 |
|---|---|
| `gray-noise` | 每格重新產生的隨機灰階雜訊（1 像素，以中灰為中心，對比 0.8） |
| `rgb-noise` | 每個 R / G / B 子像素各自隨機全開或全關（比灰階雜訊更細） |
| `vstripes` / `vstripes-fine` | 隨機顏色的直條紋，每格重新排列（寬 4 / 1 像素） |
| `hstripes` / `hstripes-fine` | 隨機顏色的橫條紋，每格重新排列（寬 4 / 1 像素） |
| `cross` / `cross-fine` | 直條紋 XOR 橫條紋，形成十字格紋（寬 4 / 1 像素） |
| `solid-cycle` | 全螢幕紅 → 綠 → 藍 → 白 → 黑輪播 |
| `solid-flash` | 每格依序切換紅 → 綠 → 藍 → 白 → 黑（60Hz 時每種顏色 1/60 秒） |
| `moving-bar` | 黑底白色色條，先水平掃過、再垂直掃過，交替進行 |

- 條紋顏色從 8 種「子像素全開 / 全關」組合中隨機選（黑、紅、綠、藍、青、洋紅、黃、白），讓每個 R / G / B 子像素都在全亮與全暗之間切換。
- hash 函式用 Dave Hoskins 的 “hash without sine”（只用 `fract` 與 `dot`，GPU 間結果穩定）；影格編號先取模（避免浮點精度問題）。

### 3.3 新增圖樣的步驟

1. 新增 `patterns/<name>.kage`（`//kage:unit pixels`，`Fragment` 只使用 `dstPos` 與 uniform）。
2. 新增 `patterns/<name>.go`：`//go:embed`、在 `init()` 用 `gfx` 輔助函式建立並 `Register`。
3. `go run ./cmd/preview -only <name>` 產生預覽，更新 `previews/README.md`。

---

## 4. 螢幕保護模式

- 原則：**暗、持續移動、沒有長時間靜止的亮點**（避免造成新的烙印），不可快速閃爍。亮度上限 30%。
- 動畫速度倍率 `screensaver.Speed = 5`（使用者確認過：太慢的畫面停留太久，同樣可能留下殘影）。
- 介面與擴充方式同第 3 節（`screensaver.Register`），`State` 另含 `Now time.Time` 供時鐘使用。

| 名稱 | 畫面 |
|---|---|
| `drift-clock` | 黑底低亮度時鐘，在整個螢幕範圍內漂移（距邊緣保留 2%），顏色緩慢變換 |
| `aurora` | 深色漸層色帶流動（domain warp 的 fbm） |

---

## 5. 定時與後續動作

- 定時：播放時間（預設等於節目總長度）。時間到執行後續動作。
- 後續動作：

| 動作 | 做法 |
|---|---|
| `quit` | 結束程式 |
| `shutdown` | 全螢幕倒數 60 秒（任意鍵取消）→ `AdjustTokenPrivileges` 取得 `SeShutdownPrivilege` → `ExitWindowsEx(EWX_SHUTDOWN\|EWX_POWEROFF)` |
| `sleep` | 倒數 60 秒 → 解除防睡眠 → `powrprof.dll` `SetSuspendState(false, false, false)` |
| `screensaver` | 切換成螢幕保護畫面，按鍵或移動滑鼠結束（之後回到選單或關閉程式，可設定） |

- 倒數秒數可設定；取消後回到設定選單。
- **停留在畫面上的文字都要「呼吸」**（使用者指定，怕烙印）：倒數、警告、訊息畫面與資訊列的文字亮度以 6 秒為週期在 100% 與 45% 之間起伏（`app/scenes.go` 的 `breath`、`breathNow`、`dimmed`）。新增會長時間顯示文字的畫面時也要套用。
- `-dry-run`：倒數結束時只顯示「將會關機 / 睡眠」，不真的執行。**測試時一律使用 `-dry-run`，真的關機 / 睡眠必須先取得使用者同意。**

---

## 6. 設定選單與參數

- 「播放時間」：以秒儲存（`timerSeconds`；舊設定檔的 `timerMinutes` 讀取時轉換）。◀▶ 切換常用值（10 秒、30 秒、1 分鐘、5 分鐘–24 小時），焦點在這一列時可直接輸入（`90` 沒有單位是分鐘、`10s`、`3m`、`3h`、`2:30`（時:分）、`2h30m`、`1m30s`，最長 72 小時，`MaxTimerSeconds`）。可直接輸入的列用 `item.edit`（`numEdit`）描述，灰階分階的階數也是。
- 點兩下 exe：警告畫面（「內含快速閃爍畫面，光敏性癲癇患者請勿觀看」，按任意鍵繼續）→ 設定選單（一般視窗）：模式（Burn-In 修復 / 局部修復 / 檢查畫面 / 只播螢幕保護）、螢幕（可多選）、圖樣（可多選）、依序 / 洗牌與每段秒數、播放時間、時間到後的動作、螢幕保護畫面、結束螢幕保護後（回到選單 / 關閉程式）。滑鼠指到或焦點所在的圖樣會在右側預覽框即時播放。設定在開始播放與結束程式時存到 exe 旁邊的 `go-screen-burn-in-fixer.json`。
- 選單按鍵：↑↓（Tab）選擇、←→ 調整、空白鍵勾選 / 按下按鈕、Enter 開始播放、Esc 結束。
- 帶參數時跳過警告與選單直接播放（給排程使用；參數不會寫回設定檔）：

| 參數 | 說明 |
|---|---|
| `-program "gray-noise:600,vstripes:300"` | 節目表（預設：全部圖樣輪流，總長 50 分鐘） |
| `-timer 30m` | 定時 |
| `-after quit\|shutdown\|sleep\|screensaver` | 後續動作 |
| `-screensaver drift-clock` | 螢幕保護畫面 |
| `-monitor 1,2` | 使用的螢幕（從 1 開始；多個用逗號分隔，`all` 代表全部） |
| `-shuffle` / `-shuffle-slice N` | 洗牌播放；每段 N 秒，0 代表隨機 15–60 秒 |
| `-seed N` | 洗牌的亂數種子（預設每次隨機） |
| `-spot <圖樣>`、`-spot-size N` | 直接開始局部修復（見第 14 節）；播放時間用 `-timer`，省略時用選單設定 |
| `-child <模式>`、`-info-bar` | 內部使用：多螢幕的子程式 |
| `-list` / `-list-monitors` | 列出圖樣 / 螢幕（目前解析度與 EDID 原生解析度） |
| `-windowed` | 視窗模式（開發測試用） |
| `-dry-run` | 不真的關機 / 睡眠 |
| `-countdown 60s` | 關機 / 睡眠前的倒數時間 |
| `-lang en\|zh-TW\|ja` | 介面語言，也可以是外掛語言包的代碼（預設用選單設定；設定檔沒有時跟著系統語言） |
| `-snapshot <資料夾>` | 開發用：把各畫面存成 PNG 後結束（每種內建語言一個資料夾：`en/`、`zh-TW/`、`ja/`） |

- 播放按鍵：Esc 回到設定選單（帶參數執行時直接結束）、空白鍵暫停、← / → 切換圖樣、H 顯示 / 隱藏資訊列（圖樣、剩餘時間、FPS；移動滑鼠也會顯示 3 秒）。播放時隱藏滑鼠游標。
- `ebiten.SetTPS(ebiten.SyncWithFPS)`：每次畫面更新換一格雜訊，配合螢幕更新率（120Hz 螢幕就是每秒 120 格）。
- 解析度：全螢幕，以裝置像素繪製（`Layout` 回傳 `外框大小 × DeviceScaleFactor()`），避免 Windows 縮放造成模糊。

---

## 7. 預覽影片

- `go run ./cmd/preview`：用與正式程式**相同的 shader**，把每個圖樣畫到 640x480 離屏影像，固定每格 1/60 秒，`ReadPixels` 後透過 stdin 送給 ffmpeg 編碼。
- 輸出：`previews/<name>.mp4`、`previews/screensaver-<name>.mp4`（640x480、60fps、3 秒，實際速度）。預覽是 1:1 的局部畫面，不是縮小版。
- 雜訊類（`gray-noise`、`rgb-noise`、`cross`、`cross-fine`）幾乎無法壓縮，預覽縮短成 0.5 秒（畫質不變），清單在 `cmd/preview` 的 `shortSeconds`。全部預覽合計約 65 MB；新增圖樣時若單支超過約 5 MB，也加進這份清單。
- 1 像素彩色圖樣（`rgb-noise`、`*-fine`）用 yuv444p 編碼（yuv420p 會讓色度糊掉），清單在 `cmd/preview` 的 `fullChroma`。Windows 內建播放器不支援 H.264 yuv444p，所以同時輸出 `<name>-2x.mp4`（1280x960、yuv420p、nearest-neighbor 放大，2×2 區塊對齊色度取樣，顏色不會糊）。兩種都要保留（使用者指定）。
- 參數：`-out previews -size 640x480 -fps 60 -seconds 3 -only <name>`。
- 圖樣或參數有改動時，重新產生對應預覽並更新 `previews/README.md`。

---

## 8. 建置

```
go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/go-screen-burn-in-fixer.exe .
```

`CGO_ENABLED=0` 也可以建置。

- **全部平台**：`python tools/release/build.py` → `dist/release/`：Windows exe、macOS `.app`（arm64 / amd64 各一個 zip，zip 內設定 Unix 執行權限）、Linux amd64 tar.gz。全部 `CGO_ENABLED=0` 交叉編譯：Ebitengine 2.10 在 macOS 用 purego、在 Linux 用純 Go 的 X11 GLFW（執行時 dlopen libX11 / libGL），都不需要 cgo。darwin/arm64 由 Go 連結器自動加 ad-hoc 簽章（沒有簽章無法執行）。
- **macOS**：沒有 Apple 開發者簽章與公證，使用者第一次開啟要「強制打開」或 `xattr -cr`（README 有說明）。`.app` 裡執行時設定檔改存 `~/Library/Application Support/go-screen-burn-in-fixer/`（`app.ConfigPath`）。
- **電源（`actions/power_*.go`）**：macOS 用 `caffeinate -d -i -w <pid>` 防睡眠、`osascript` 關機、`pmset sleepnow` 睡眠；Linux 用 `systemd-inhibit --what=idle:sleep` + 每 30 秒 `xdg-screensaver reset` 防止螢幕關閉、`systemctl poweroff` / `suspend`。
- **macOS、Linux 尚未實機測試**；`display`（螢幕名稱、EDID）目前只有 Windows 實作，其他平台回傳不支援，選單只顯示編號與解析度。

- **GitHub 決定**（2026-11-04）：公開。GitHub `The78estHerry/go-screen-burn-in-fixer` 是主要位置（`github` remote），Gitea `The78estWorld/go-screen-burn-in-fixer`（`origin`，私人）同步一份；兩邊都推、都發 Release（`RELEASING.md`）。module 路徑是 `github.com/The78estHerry/go-screen-burn-in-fixer`（0.3.2 起）。README、程式裡給使用者看的連結一律指向 GitHub。macOS bundle ID `work.littleherry.go-screen-burn-in-fixer` 不改。經驗整理在 `C:/WorkapceAI/gitea-to-github`。
- **commit 信箱**（2026-11-04 使用者指定）：claude-bot 用 `littleherry@gmail.com`，後來全域也改成這個，所有專案都一樣（舊的網域信箱是敏感字眼，見 gitea-to-github 的 rules.md 第 5 節）。`.claude/settings.local.json` 的 `env` 也設了同樣的值（不進版本控制）。歷史已用 `git filter-branch` 全部改寫並 force push 到兩邊，內容（tree）與改寫前完全相同。
- README 有繁中（正式版）、英文、日文三份（`README.md`、`README.en.md`、`README.ja.md`），改內容時三份一起改；最上方顯示 `winres/icon.png`。
- 圖示、版本資訊、manifest：`winres/winres.json` + `winres/icon.png`、`icon16.png`（由 `go run ./tools/icon` 繪製），用 `go-winres make --arch amd64,arm64` 產生根目錄的 `rsrc_windows_*.syso`（納入版本控制，`go build` 自動連結）。go-winres 是建置工具，不在 `go.mod` 裡。
- **發新版時**：同時更新 `winres/winres.json` 中所有版本號（`identity.version`、`file_version`、`product_version`、各語言的 `FileVersion`、`ProductVersion`），重新 `go-winres make`。
- manifest 的 DPI 設定是 per monitor v2，與 Ebitengine 自己設定的相同。
- SmartScreen「Windows 已保護您的電腦」是因為沒有程式碼簽章；使用者目前不打算購買簽章（README 有說明如何略過）。

---

## 9. 驗證

1. `go vet ./...`、`go test ./...`（EDID 解析、節目表、字型缺字檢查、實際查詢顯示器）。
2. `-list`、`-list-monitors` 輸出正確。以 windowsgui 建置的 exe 在 PowerShell 中不會等它結束，測試時用 `Start-Process -Wait -RedirectStandardOutput <檔案>`。
3. 版面：`go run . -snapshot <資料夾>` 產生 PNG 檢查，**英文、中文、日文都要看**（英文通常最寬）。**不要用 SendKeys 之類的方式操作桌面**（按鍵可能送到使用者其他視窗）。
4. 流程：`-windowed -program moving-bar:3 -timer 4s -after quit`（應自行結束）、`-after shutdown -dry-run -countdown 3s`（記錄應顯示「略過關機」）。自動測試優先用 `moving-bar`，避免在使用者面前突然出現快速閃爍的畫面。
5. 多螢幕的流程可以在單一螢幕上測：`-windowed -monitor 1,1 ...` 會在同一個螢幕開兩個視窗（子程式也是視窗模式）。確認子程式跟著主程式結束（`Get-Process` 沒有殘留）、主程式被強制結束時子程式也會結束。
6. 全螢幕、實際多螢幕、實際按鍵操作、真的關機 / 睡眠：請使用者手動測試，或先取得同意。
7. exe 複製到空資料夾單獨執行，不需要其他檔案。

---

## 13. 介面語言（0.4.0；0.5.0 改成語言包）

- 介面有英文、繁體中文、日文（全域慣例：預設三種、用語言包擴充）。**預設跟著系統語言**（2026-12-09 使用者決定，取代 0.4.0 的「預設英文」）：中文（含簡中）用繁中，其他對不上的用英文。設定檔 `lang` 空字串＝跟著系統；舊設定檔的 `zh` 讀取時轉成 `zh-TW`。
- 警告畫面與選單右上角的語言切換列出 `i18n.Languages()`（內建三種在前，外掛的依代碼排序），名稱來自各語言包的 `lang.name`；警告畫面底下固定寫「← →  Language / 語言 / 言語」（各語言包的 `lang.word`，看不懂目前語言的人也能先切換，使用者指定）。命令列 `-lang` 優先；多螢幕的子程式由主程式傳 `-lang`。
- 實作：`internal/i18n` 包裝 go-desktop-kit 的 `desktop/i18n`（2026-12-09 使用者選擇改用 kit，不自己寫）。
  - 語言包 `internal/i18n/locales/<語言>.json` 內嵌在 exe（`en`、`zh-TW`、`ja`），格式 `{"代碼": "文字"}`，只收純文字，參數寫成 `{名稱}`。
  - 外掛語言包：設定檔旁邊的 `lang/<語言>.json`（`app.LangDir()`），可新增語言或覆蓋內建文字；被拒絕的內容寫進記錄。
  - 缺的字串依序用英文、繁中（基準語言）補上。
- **畫面上的文字一律寫成 `i18n.T("代碼", "名稱", 值, …)`**，在繪製當下才取，所以切換後立刻生效。`init()` 時建立的資料用 `i18n.Text("代碼")`（`.String()` 時才翻譯）；套件層級的錯誤值用 `i18n.Error("代碼")`，包住其他錯誤用 `i18n.Errorf("代碼", "err", err)`（`errors.Is` 可用）。不要在啟動時把文字算好存起來。
  - 圖樣、螢幕保護、檢查項目的說明用組出來的代碼：`pattern.<名稱>`、`saver.<名稱>`、`check.<名稱>.desc`／`.hint`。新增項目時三個語言包都要加。
- **記錄（log）也翻譯**（使用者指定）；`panic` 給開發者看，維持中文。
- 新增或修改文字：三個語言包一起改（en、zh-TW、ja），代碼依英文意思命名。`go test ./internal/i18n` 會檢查：每種內建語言的代碼與 `{名稱}` 參數一致（`Lint`）、沒有 fmt 格式動詞、程式裡用到的代碼都存在；各套件另有測試檢查組出來的代碼都有翻譯。
- 版面：英文最寬，日文的片假名也偏長。位置盡量依 `ui.Measure` 計算；清單說明用 `fitText` 截斷（`shortDesc` 認得「寬 4 像素」「4 px wide」「幅 4 px」）；資訊列太長時自動換行（有全形空白的文字只在全形空白與標點斷開，按鍵和動作不會被拆開）。新增文字後三種語言都要用 `-snapshot` 看過。日文標籤放不下時用較短的說法（例如「セーバー」）。
- 英文用語：Burn-in repair、Spot repair、Test screens、Screensaver only、Play time、When done、Info bar、Gray field、Gray steps、Marks、Manual、Slice。日文用語：焼き付き修復、部分修復、チェック画面、スクリーンセーバーのみ、再生時間、終了後、情報バー、グレー全画面、グレー階調、マーク、手動、区間。README 各語言版引用介面文字時用該語言的介面原文。
- 外掛語言包的限制：內建字型只有中日英文的字，其他文字系統（韓文、西里爾字母等）可能顯示成方框（README 有說明）。

## 14. 局部修復（2026-12-09）

- 使用者看了 JScreenFix（網頁上可拖曳的小方塊閃爍）後要求加入。選單「模式」第二個是「局部修復」（英文 Spot repair）。
- 黑底上只在小方塊裡播放一個 Burn-In 圖樣（選單單選，預設 `rgb-noise`），方塊外全黑（使用者選擇）。同時新增圖樣 `solid-flash`（每格切換紅綠藍白黑），Burn-In 也能用。
- **JScreenFix 的實際做法**（2026-12-09 讀 `jscreenfix.com/js/jscreenfix-vanilla.js` 查證）：256×256 CSS px 的畫布，每 10 ms 用 xorshift 亂數讓每個像素在 8 種「子像素全開／全關」顏色中隨機選一種（128×128 圖塊重複鋪滿），等同我們的 `rgb-noise`。`solid-flash` 是當初誤以為它是整塊輪流變色而加的，不是 JScreenFix 的做法；使用者決定保留，並從原名 `color-flash` 改成 `solid-flash`（名稱表明是整塊單色閃爍）。
- 方塊放在這個螢幕的標記位置（`MonitorMarks`），每個標記一個；沒有標記時放在畫面中央。**播放時拖曳、點空白處新增、右鍵移除都直接改寫標記並存檔**（標記＝有問題的位置）；全部移除後不畫方塊（中央的預設方塊也不出現），資訊列提示點一下新增。
- 設定：`spotPattern`、`spotSize`（16–512，選項 `spotSizeChoices`，預設 128）、`spotTimerSeconds`（預設 20 分鐘，與 Burn-In 的播放時間分開）；時間到後的動作、螢幕保護與 Burn-In 共用。選單下方三列由 `bottomItems` 共用。
- 按鍵：Esc、空白鍵暫停、← → 切換圖樣、滾輪或 + / - 改大小、H、按住 S。游標移動或拖曳時顯示，停 3 秒後隱藏（`-windowed` 一直顯示）。
- 多螢幕：子程式 `-child spot -spot <圖樣> -spot-size N -timer`；主程式送 `spot <圖樣> <暫停> <大小> <已播放 ns>`，子程式送按鍵與 `size N`；標記各螢幕分開，照舊用 `marks` 指令送給主程式存檔。
- 方塊用離屏影像（`size × size`）畫圖樣再貼上，shader 的 `pixelPos` 在小影像上也正確。選單預覽以實際像素大小畫在預覽框中央（影像存在 `menuScene.spotImg`，不要每格重新配置）。
- 圖樣變成 11 個，清單列高改成 28（`rowHeight`），最後一列才不會壓到分隔線。

## 11. 檢查模式（已實作）

- 選單「模式」：Burn-In 修復／局部修復（第 14 節）／檢查畫面／只播螢幕保護。檢查畫面的選單版面與操作和 Burn-In 一致，「圖樣」換成「檢查項目」。
- 檢查項目（`checks/`，介面 `checks.Check`，可擴充）：`gray-field`（見下方「灰階全畫面」）、`gray-steps`（階數 2–256 可自訂，預設 32；◀▶ 切換 8/16/32/64/128/256，選到該列時可直接輸入數字）、`color-field`、`retention-test`、`black`、`white`、`near-black`、`gradient`。有多「階」的項目，秒數指每一階。
- 每個項目的秒數選項：手動、5、10、15、20、30、45、60、120 秒（手動在最左邊）。上方「全部設為」(•) 自動 10 秒 ( ) 手動：選了就套用到全部項目；項目各自不同時兩者都不選取（代表自訂）。預設全部自動 10 秒。
- 檢查進行中：Enter／空白鍵 下一階（手動必須按；自動可提早跳過）、← 上一階、Esc 取消回到檢查選單、H 顯示／隱藏資訊列。全部完成後回到檢查選單。注意：Burn-In 播放時空白鍵是暫停，檢查時是下一個（使用者指定）。
- **檢查畫面上不放任何文字**（會擋住檢查區域，也可能自己留下殘影）。狀態文字（例如殘影測試倒數）由可選介面 `checks.Statuser` 提供，只顯示在資訊列。
- 標記：滑鼠移動時顯示十字游標與像素座標，點一下標記可疑位置（小圓圈），切換項目時保留；存檔到 exe 旁邊，下次開啟保留；選單可清除，檢查中按 C 清除。
- 命令列：`-check "gray-field:10,gray-steps:manual,white"`（依參數順序；秒數或 manual，省略用選單設定）、`-gray-levels N`、`-gray-min N`、`-gray-max N`、`-gray-field-steps N`。帶 `-check` 時跳過選單，完成或 Esc 後結束程式。
- shader 一律用 `pixelPos(dstPos)` 取得像素座標（見 `internal/gfx/common.kage`）；直接用 `dstPos` 在小影像（例如選單預覽框）上會因 atlas 位移而錯位。
- **資訊列顯示設定（Burn-In 與檢查模式共用）**：不顯示／3／5／10 秒（切換階或項目、移動滑鼠時顯示 N 秒，預設 5 秒）／一直顯示。
  - **按住 S**：資訊列顯示，放開即隱藏（使用者指定，主要給「不顯示」使用；其他設定下同樣有效）。
  - H：切換顯示／隱藏（任何設定下都有效）。

### 灰階全畫面（`checks.GrayField`）
- 設定 `grayMin`、`grayMax`（0–255，預設 13、191，約 5–75%）與 `grayFieldSteps`（階數 4–15，預設 7）。選單在「灰階全畫面」列，三個欄位都可 ◀▶ 或直接輸入；調整最暗超過最亮時另一個跟著推（`ClampGrayField` 讀檔時則交換）。
- `Levels()` 平均分成 n 階，但不超過 max−min+1（3–4 只有 2 階）。**自動與手動都是分階前進**（使用者試過連續漸進後，改回與舊版相同的分階）：自動時秒數是每一階的時間；Enter 跳到下一個比目前亮的階，← 跳到比目前暗的階，到頭時換項目。
- 序列（`CheckSequence`）中灰階全畫面只佔 1 個 `CheckStep`，各階由 checkScene 的 `grayState` 管理；選單與 `checkSummary` 的階數用 `Config.stepCount`。
- **右鍵拖曳**：整個螢幕寬度 = 最暗到最亮；一拖曳就切換成手動（使用者指定）。狀態在 `app/check.go` 的 `grayState`，畫之前寫入 `GrayField.Value`。多螢幕用 `gray <值> <0|1 手動>` 指令同步。
- 資訊列：`灰階 128（50.2%）　項目 1/8，第 4/7 階`（拖曳到兩階之間顯示「第 3–4/7 階之間」）。百分比是訊號值 ÷ 255，不是亮度。

## 12. 多螢幕與洗牌播放（已實作）

### 多螢幕
- 選單「螢幕」：只有一個螢幕時顯示它的說明；多個螢幕時每個螢幕一個勾選框（至少保留一個），←→ 選擇、空白鍵勾選。設定存在 `monitors`（從 0 開始、依編號排序）。舊設定檔的 `monitor`、`marks` 讀取時自動轉換。
- Ebitengine 一個程式只能有一個視窗，所以**編號最小的螢幕由主程式播放，其他每個螢幕各啟動一個子程式**（同一個 exe 加 `-child <模式>`，播放內容全部用參數傳入）。不用「一個大視窗蓋住所有螢幕」：解析度、縮放、更新率不同時會出問題。
- 主程式與子程式以標準輸入／輸出傳送文字指令（協定寫在 `app/multi.go` 開頭）。**計時、換階、後續動作都只由主程式決定**；子程式只顯示並回報按鍵，主程式執行後再把狀態送回所有子程式，另外每 2 秒同步一次播放位置。
- 任何一個螢幕按 Esc：全部停止、回到選單。暫停、切換圖樣、檢查換階同步到所有螢幕（使用者選擇「同步」）。
- 後續動作：關閉程式全部結束；關機／睡眠只在主程式倒數，子程式顯示全黑，任何螢幕按鍵都會取消；螢幕保護則每個螢幕都播。
- 標記依螢幕分開存（`monitorMarks`，鍵是作業系統的裝置名稱 + 螢幕名稱）。子程式把標記送給主程式，由主程式存檔。
- 主程式結束時子程式的標準輸入關閉，子程式也跟著結束（被強制結束也一樣）。

### 洗牌
- 選單「圖樣」旁的「依序／洗牌」與「每段」（15–60 秒隨機（預設）、10、20、30、60 秒）。洗牌時清單的秒數是**每個圖樣一輪的總時間**。
- `program.Shuffle`：每個圖樣切成小段後打散，同一個圖樣不連續出現（跨輪也是）；每個圖樣一輪的總時間不變，每一輪重新洗牌。某個圖樣佔一輪一半以上時，它的每一段會變長，才能和其他圖樣交錯。
- 結果由種子決定，多螢幕時子程式用同一個種子產生相同的節目表。資訊列顯示「本輪 已播放 / 總時間」。

### 灰階階數的上限
- Ebitengine 的輸出是 8 位元 SDR，每個顏色 256 階，所以 `gray-steps` 最多 256 階。10 位元（1024 階）或 HDR 的測試必須自己建立 10 位元／HDR10 的 DXGI swap chain，Ebitengine 做不到；使用者已知道，目前不做。

## 10. 開發進度

- [x] 專案建立、文件
- [x] shader 與預覽影片（使用者已確認全部畫面）
- [x] 主程式（選單、定時、後續動作、螢幕偵測、EDID、字型）
- [x] 上傳 Gitea
- [x] 準備公開到 GitHub（0.3.2：module 路徑、三語 README、FUNDING.yml、RELEASING.md）
- [x] 贊助只用 PayPal（2026-11-04：README 三語、FUNDING.yml、RELEASING.md、STATUS.md、v0.3.2 的 Release 說明兩邊；樣式見 gitea-to-github 的 readme-style.md。不要用 GitHub Sponsors：不支援台灣）
- [x] 加上 Ko-fi（2026-11-04：`https://ko-fi.com/the78ester`，README 三語的徽章與贊助句、FUNDING.yml 的 `ko_fi`；v0.3.2 的 Release 說明兩邊三語也加上）
- [x] 檢查模式（預覽已確認、選單、手動 / 自動、灰階分階、標記、資訊列設定）
- [x] v0.1.0 Release（附 exe）
- [x] 多螢幕同時播放、洗牌播放（第 12 節）
- [x] 播放時間可直接輸入（90、3h、2:30、2h30m，最長 72 小時）；exe 加上圖示與版本資訊（go-winres）
- [x] macOS（Apple Silicon / Intel）與 Linux x64 版本（`tools/release/build.py`）；播放結束後設定選單回到原本的螢幕與位置
- [ ] macOS、Linux 實機測試
- [x] 英文介面（0.4.0）：預設英文，選單右上角切換英文／中文（第 13 節）
- [x] EDID 原生解析度：也讀 CTA-861 與 DisplayID（Type I / VII）擴充區塊，取像素最多的詳細時序（超寬螢幕常把原生模式放在擴充區塊）
- [x] 使用者手動測試（Windows）：全螢幕、選單操作、螢幕保護、檢查模式、多螢幕、真的關機 / 睡眠
- [x] 局部修復模式與 `solid-flash` 圖樣（第 14 節，2026-12-09）
- [x] 局部修復的實機確認（Windows，2026-12-09 使用者確認）
- [x] 語言包（0.5.0，2026-12-09）：改用 go-desktop-kit 的 `desktop/i18n`、加入日文、預設跟著系統語言、記錄也翻譯（第 13 節）
- [x] 語言包的實機確認（Windows，2026-12-09 使用者確認）
