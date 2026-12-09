# 工作狀態

> 最後更新：2026-12-09。下次開工時先讀這份檔案，提醒使用者做到哪裡、哪些還需要確認。

## 目前進度

最新版本 **v0.5.0**，Release 附 Windows / macOS（Apple Silicon、Intel）/ Linux x64 四個檔案。

**0.3.2 起主要放在 GitHub**（公開）：https://github.com/The78estHerry/go-screen-burn-in-fixer ；Gitea（私人）同步一份，兩邊都推、都發 Release（步驟見 [RELEASING.md](RELEASING.md)，`tools/release/publish.py` 一次完成）。v0.1.0～v0.3.1 的 Release 只在 Gitea。

| 版本 | 內容 |
|---|---|
| v0.1.0 | Burn-In 圖樣、定時與後續動作、螢幕保護、檢查模式（烙印 / 殘影 / 壞點）、設定選單 |
| v0.2.0 | 多螢幕同時播放、洗牌播放、播放時間直接輸入、EDID 擴充區塊、exe 圖示與版本資訊、選單反白修正 |
| v0.2.1 | macOS 與 Linux 版本、播放結束後選單回到原本的螢幕 |
| v0.3.0 | 灰階全畫面：可設定最暗／最亮／階數、右鍵拖曳調整灰階、資訊列顯示數值與百分比 |
| v0.3.1 | 播放時間可選 10 秒–1 分鐘並可輸入秒數（`10s`、`3m`、`3h`）、倒數與提示文字呼吸效果、選單提示自動換行 |
| v0.3.2 | 第一次在 GitHub 發佈：module 路徑、三語 README 與圖示、著作權人 The78ester、PayPal 與 Ko-fi 贊助；功能同 v0.3.1 |
| v0.4.0 | 英文介面：預設英文，警告畫面與選單右上角切換英文／中文、`-lang`；警告畫面與 README 加上使用風險自負的免責說明 |
| v0.5.0 | 局部修復模式、`solid-flash` 圖樣、日文介面、語言包（go-desktop-kit `desktop/i18n`，預設跟著系統語言、外掛 `lang/`） |

**v0.5.0（2026-12-09）**：局部修復（CLAUDE.md 第 14 節）、`solid-flash`、語言包與日文（第 13 節），使用者都已實機確認（Windows）。

### 2026-12-09 工作紀錄
- 使用者問到 JScreenFix（網頁上拖曳小方塊閃爍、修亮的卡住像素），要求加入類似功能。使用者的決定：新增第四種模式；方塊裡的圖樣可選、預設 `rgb-noise`，並另外新增整塊快速變色的圖樣 `solid-flash`（Burn-In 也能用）。之後查證 JScreenFix 的原始碼，它其實是每個像素隨機 8 色，等同 `rgb-noise`（見 CLAUDE.md 第 14 節）；方塊外全黑；沿用播放時間與時間到後的動作。
- 使用者問 JScreenFix 對應哪個圖樣：查證後是 `rgb-noise`（我原本誤以為是整塊變色）；原本的 `color-flash` 保留並改名 `solid-flash`。
- **語言包**：使用者要求照全域慣例（預設三種、用語言包擴充）。使用者決定：改用 go-desktop-kit 的 `desktop/i18n`（不自己寫）、預設跟著系統語言、記錄（log）也放進語言包。
  - 約 220 個字串從 `T("中文", "English")` 轉成代碼＋`locales/en.json`、`zh-TW.json`、`ja.json`；日文是新翻譯。外掛語言包放在設定檔旁的 `lang/`。
  - 日文字型：加入 Noto Sans JP 子集（約 300 KB），日文介面優先用它；`subset.py` 改成 `tc`／`jp` 兩種。
  - 日文版面調整：灰階全畫面的欄位用「最小／最大／段階」、方塊大小用「サイズ」、螢幕保護列用「セーバー」；資訊列換行不再拆開「S 長押しで表示」這類按鍵說明（中文也一樣）。
  - `-lang` 的值無效時，`-list` 也會報錯（以前直接忽略）。
- 我另外決定（可再調整）：方塊放在檢查模式的標記位置，播放時移動／新增／移除方塊直接改寫標記；局部修復的播放時間另外存（預設 20 分鐘）；方塊大小 16–512 px（預設 128），滾輪或 + / - 調整；游標停 3 秒後隱藏。

### 2026-11-04 工作紀錄
- **公開到 GitHub**（比照 go-virtual-display）：檢查歷史沒有機密 → 使用者決定歷史原封不動推上去；module 路徑改成 `github.com/The78estHerry/go-screen-burn-in-fixer`、README 加英文／日文版與圖示、贊助徽章放在 README 最前面、LICENSE 著作權人改 The78ester、新增 `.github/FUNDING.yml` 與 `RELEASING.md`。
- 第一次推 GitHub 403：新 repo 要加進 fine-grained token 的 Repository access（使用者已加）。
- **v0.3.2**（GitHub id 433618822、Gitea id 19）：功能同 v0.3.1，第一次在 GitHub 發佈。
- **v0.4.0**（GitHub id 433649310、Gitea id 20）：英文介面，預設英文。
  - `internal/i18n`：畫面文字寫成 `T("中文", "English")`，約 180 個字串；`log` 維持中文。規則見 CLAUDE.md 第 13 節。
  - 英文版面：圖樣列與「全部設為」依文字寬度排列、清單說明依寬度截斷、資訊列自動換行；中文版面不變。`-snapshot` 輸出 en／zh 兩份。
  - 使用者追加：警告畫面與 README 加上「使用風險自負」的免責說明；警告畫面右上角也能切換語言（← → 也可以），底下用兩種語言寫「← →  Language / 語言」。
- 這次的經驗整理在 `C:/WorkapceAI/gitea-to-github`（Gitea 私人 repo），全域 CLAUDE.md 也加了指向它的規則：`rules.md`（開工提醒、一開始就支援英文、語言切換要從第一個畫面就能用）、`checklist.md`、`pitfalls.md`、`readme-style.md`（README 統一樣式、免責說明）。

### 2026-10-29 工作紀錄
- 使用者在 Windows 實機確認 v0.2.1 的全部項目（全螢幕、多螢幕、EDID、選單、洗牌、真的關機／睡眠）。
- **v0.3.0**：灰階全畫面改成可設定最暗／最亮（0–255）與階數（4–15）、右鍵拖曳調整（拖曳後切換成手動）、資訊列顯示「灰階 128（50.2%）　第 4/7 階」。曾試過自動模式連續漸進，使用者試用後要求改回分階前進。
- **v0.3.1**：播放時間可選 10 秒／30 秒／1 分鐘並可輸入秒數；倒數與提示文字加上呼吸效果（使用者很在意烙印，之後新增會停留的文字也要套用）；選單提示自動換行。

### 下次可以做
- macOS（Apple Silicon、Intel）、Ubuntu（X11、Wayland）實機測試，見下方清單。
- macOS／Linux 讀取螢幕名稱與 EDID；兩台相同解析度螢幕的對應問題（見「已知限制」）。
- GitHub repo 頁面的 About（2026-12-09 使用者決定先不設定）。內容已擬好、使用者選過：
  - Description：`Reduce temporary image retention and stuck pixels with real-time full-screen repair patterns, spot repair squares and display test screens. Single executable for Windows, macOS and Linux, GPU-rendered at native resolution.`
  - Website：`https://github.com/The78estHerry/go-screen-burn-in-fixer/releases/latest`
  - Topics：image-retention、stuck-pixels、dead-pixels、burn-in、oled、screen-test、monitor-test、go、golang、ebitengine、gpu、shader、windows、macos、linux、cross-platform
  - 用 API 改要 fine-grained token 的 Administration（write）權限，目前的 token 沒有（403）；建議使用者在網頁上自己填。
- `-dry-run` 倒數結束後，即使是帶參數執行也會回到選單（不會自動結束）；是 0.4.0 以前就有的行為，要不要改成直接結束可以問使用者。

## 需要使用者實機確認

自動測試只能用視窗模式、單一螢幕、不閃爍的畫面，下面未勾選的項目還沒實際確認過：

### Windows（0.5.0 語言包，2026-12-09 使用者確認）
- [x] 第一次開啟（刪掉設定檔的 `lang` 或用新資料夾）時跟著系統語言。
- [x] 警告畫面與選單右上角「English | 中文 | 日本語」切換、← → 切換；重新開啟後保留選擇。
- [x] 日文介面：選單四種模式、局部修復、檢查畫面、播放與檢查的資訊列、倒數畫面的文字與字形。
- [x] 外掛語言包：exe 旁邊 `lang/fr.json` 之類的檔案會出現在切換列，缺的字串用英文。
- [x] 多螢幕：子程式和主程式用同一種語言（包括日文）。

### Windows（局部修復與 solid-flash，2026-12-09 使用者確認）
- [x] 選單切到「局部修復」：圖樣單選、預覽框以實際大小顯示方塊、方塊大小 ◀▶、標記數與清除；英文與中文版面。
- [x] 全螢幕播放：方塊出現在標記位置（沒有標記時在中央），方塊外全黑；← → 切換圖樣、空白鍵暫停。
- [x] 拖曳移動、點空白處新增、右鍵移除；滾輪與 + / - 改大小；回到選單後標記數正確，下次開啟保留。
- [x] 游標移動時出現、停 3 秒後隱藏。
- [x] 時間到後的動作（關閉、螢幕保護、`-dry-run` 的關機倒數）。
- [x] 多螢幕：各螢幕用自己的標記，圖樣／暫停／大小同步，Esc 全部停止、沒有殘留程序。
- [x] `solid-flash` 在 Burn-In 與局部修復中的實際效果（60Hz 與高更新率螢幕）。

### Windows（0.4.0 英文介面，2026-11-04 使用者確認）
- [x] 第一次開啟（或設定檔沒有 `lang`）是英文；警告畫面、選單、播放、檢查、倒數、螢幕保護的文字都是英文。
- [x] 右上角點「中文」／「English」立刻切換，關掉再開保留；鍵盤 ↑ 移到最上面後 ←→ 也能切換。
- [x] 警告畫面右上角也能切換語言（點一下或 ← →），切換時不會離開警告畫面；其他鍵照常繼續。
- [x] 英文版面沒有文字重疊或超出（圖樣列、全部設為、灰階全畫面列、資訊列）。
- [x] 多螢幕時其他螢幕也是同一種語言。

### Windows
- [x] 全螢幕播放：Burn-In、檢查畫面、螢幕保護，解析度正確、沒有模糊。（2026-10-29 使用者確認）
- [x] **多螢幕**：同時播放、Esc 全部停止、同步換階、分開標記、關機／睡眠倒數、沒有殘留程序、全螢幕在正確的螢幕上。（2026-10-29 使用者確認）
- [x] 播放結束後設定選單回到原本的螢幕與位置。（2026-10-29 使用者確認）
- [x] **EDID**：Odyssey G91F 的「EDID 原生」顯示 5120×1440。（2026-10-29 使用者確認）
- [x] 選單：播放時間直接輸入、灰階分階直接輸入、「全部設為」反白不再蓋住文字。（2026-10-29 使用者確認）
- [x] **灰階全畫面改版**（v0.3.0）：最暗／最亮／階數設定與直接輸入、手動 n 階、右鍵拖曳、多螢幕同步。（2026-10-29 使用者確認）
- [x] 灰階全畫面自動模式改回分階前進（每階 N 秒），多螢幕時各台一起換階。（2026-10-29 使用者確認）
- [x] 洗牌播放：資訊列「本輪 已播放 / 總時間」、圖樣交錯是否符合預期。（2026-10-29 使用者確認）
- [x] 真的關機 / 睡眠（先用 `-dry-run` 測，再實際試）。（2026-10-29 使用者確認）
- [x] 播放時間：◀ 可選到 1 分鐘、30 秒、10 秒；直接輸入 `10s`、`3m`、`3h`、`1m30s`；提示太長時換行（v0.3.1）。（2026-10-29 使用者確認）
- [x] 倒數（關機／睡眠）、警告、訊息畫面與資訊列的文字呼吸效果（v0.3.1）。（2026-10-29 使用者確認）

### macOS（完全沒有實測，只確認能編譯、檔案格式正確）
- [ ] Apple Silicon 與 Intel 各自能開啟；「強制打開」或 `xattr -cr` 的流程與 README 說的一致。
- [ ] 全螢幕播放、選單操作、Retina 解析度是否清楚。
- [ ] 播放中螢幕不會關閉（`caffeinate`）；關機（第一次會詢問控制「系統事件」）、睡眠（`pmset sleepnow`）。
- [ ] 設定檔存在 `~/Library/Application Support/go-screen-burn-in-fixer/`。

### Ubuntu（完全沒有實測）
- [ ] 解壓縮後能執行；X11 與 Wayland（XWayland）工作階段都試。
- [ ] 播放中螢幕不會關閉：GNOME 是否接受 `systemd-inhibit --what=idle` 與 `xdg-screensaver reset`（**最不確定的一項**）。
- [ ] `systemctl poweroff` / `suspend` 不需要密碼即可執行。

## 已知限制與可能的後續工作

- **macOS / Linux 沒有螢幕名稱與 EDID**：`display` 只有 Windows 實作。Linux 可讀 `/sys/class/drm/*/edid`，macOS 需要 IOKit。
- **同解析度的多台螢幕**：Ebitengine 的螢幕和作業系統的顯示器是用解析度對應的，兩台相同解析度時名稱與標記的對應可能互換。
- **10 位元 / HDR 灰階**：目前輸出 8 位元 SDR，灰階最多 256 階。要支援需自己建立 10 位元 / HDR10 swap chain，使用者決定目前不做。
- **程式碼簽章**：Windows（SmartScreen）與 macOS（Gatekeeper）都沒有簽章，使用者目前不打算購買。
- **Gitea 是私人的**：外人只能從 GitHub 下載；給使用者看的連結一律指向 GitHub。

## 發新版的步驟

見 [RELEASING.md](RELEASING.md)（GitHub 與 Gitea 兩邊都推、都發 Release）。
