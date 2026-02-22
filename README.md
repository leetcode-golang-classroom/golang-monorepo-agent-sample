# golang-monorepo-agent-sample

這個 repository 主要是用來建構 AI agent 的專案，採用 monorepo 架構，透過 Pants 框架使用 Go 建置。AI 工具以 Codex 為主，但盡可能使用通用的 Markdown workflow。

## 目錄結構
- `agents/` 放置 agent 的 Go 程式與其專屬文件。
- `services/` 共用程式碼（依功能分資料夾）。
- `libs/` 外部引用或第三方封裝程式碼。
- `tools/` 工具與內部開發支援。
- `docs/guidelines/` 編碼規範與 Codex 指引。
- `docs/workflows/` 可重用的工作流程。
- `skills/` Codex 使用的技能（skills）。

## 快速開始
- `pants run agents/$agent:bin -- "hello world"`
- `pants run agents/$agent:bin -- -h`
- `pants test ::`
- `go test ./...`

`$agent` 例如 `ai-agent-demo`。

## 建置 agent binary
- `pants package agents/$agent:bin`
- 輸出路徑請查看指令輸出（通常在 `dist/`）。

## 測試指令說明
- `pants test ::` 使用 Pants 管理所有測試與依賴，適合完整驗證與 CI。
- `go test ./...` 直接跑 Go 測試，適合在模組內快速驗證；結果應與 Pants 一致。

## 工作流程與規範
- `docs/guidelines/go-coding.md` Go 編碼規範（供 Codex 使用）。
- `docs/workflows/README.md` 工作流程索引。
- `docs/workflows/overview-diagram.md` 工作流程總覽圖。

## Codex Skills
- `skills/ai-agent-pants-go/` 建立 Go agent 與 Pants targets 的技能。
- `skills/code-review-commit-range/` 依 commit 範圍做 code review 的技能。

## 開發流程整理
以下整理「建立 AI agent」、「Pants + Go 建置」與 Codex 開發流程的整體順序與對應文件。

### 建立 AI agent
1. 建立 `agents/<agent-name>/`，新增 `README.md`（可加 `workflows.md`）。
2. 若需要範本或提示詞，新增 `prompts/` 或 `templates/`。
3. 實作可執行的 Go 入口與 Pants target（`go_package` + `go_binary`）。
4. 參考：`docs/workflows/agent-structure.md`。

### Pants + Go 建置流程
1. 選擇領域資料夾：`agents/`（可執行 agent）、`services/`（共用）、`libs/`（外部引用）、`tools/`。
2. 若需新模組，建立 `go.mod` 並在模組根目錄新增 `BUILD`（`go_mod`）。
3. 在 package 目錄新增 `go_package`，必要時加 `go_binary`/`go_test`。
4. 執行 `pants tailor ::` 檢查/補齊 targets。
5. 參考：`docs/workflows/pants-go-module.md`。

### Codex 開發流程
1. 先閱讀 `AGENTS.md` 與相關 workflow。
2. 若有適用 skill，先開啟對應 `SKILL.md` 並依流程執行。
3. 依多 agent 協作流程完成實作、驗證與文件更新。
4. 參考：`docs/workflows/skill-usage.md`、`docs/workflows/agent-collaboration.md`。

## Pants 設定
- `pants.toml` 定義 Pants 與 Go 的基本設定。
- `.envrc` 設定 Pants 快取與工作目錄，避免快取權限問題。
  - 若使用 direnv，執行 `direnv allow` 以啟用環境變數。
  - 若未使用 direnv，請手動 `source .envrc`。
