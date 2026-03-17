# Repository 指南

## 專案結構與模組組織
此 repository 是以 Pants 建置的 Go monorepo。頂層模組依領域分類：
- `agents/` 放置 agent 的 Go 程式與專屬文件。
- `services/` 共用程式碼（依功能分資料夾）。
- `libs/` 外部引用或第三方封裝程式碼。
- `tools/` 開發支援工具。
- `docs/guidelines/` 編碼規範。
- `docs/workflows/` 可重用的工作流程。
- `skills/` Codex 使用的技能（skills）。
新增其他頂層資料夾時，請在此補充說明。

## 建置、測試與開發指令
- `pants run agents/$agent:bin -- "hello world"`
- `pants run agents/$agent:bin -- -h`
- `pants package agents/$agent:bin`
- `pants tailor ::` 自動產生 BUILD targets。
- `pants test ::` 執行所有 Pants 管理的測試。
- `pants lint ::` 執行 Pants 管理的 lint（需已設定）。
- `go test ./...` 直接執行 Go 測試（適用於模組內）。

`$agent` 例如 `ai-agent-demo`。

## 測試指令關係
- `pants test ::` 使用 Pants 管理所有測試與依賴，適合完整驗證與 CI。
- `go test ./...` 直接跑 Go 測試，適合在模組內快速驗證；結果應與 Pants 一致。

## Codex Skills
- `skills/ai-agent-pants-go/` 建立 Go agent 與 Pants targets 的技能。
- `skills/code-review-commit-range/` 依 commit 範圍做 code review 的技能。
- `skills/resume-optimizer/` 以 STAR 格式根據 GitHub 與履歷生成精煉履歷的技能。
- 使用 `skill-installer` 從本 repo 安裝 skills 時，請加上 `--ref master`（本 repo 預設分支為 `master`）。

## 開發流程整理
- 建立 AI agent：建立 `agents/<agent-name>/`、準備 `README.md`/`workflows.md`、加入 Go 入口與 Pants target。
- Pants + Go：建立 `go.mod` 與 `BUILD`（`go_mod`/`go_package`/`go_binary`/`go_test`）。
- Codex：先看 `AGENTS.md`，有 skill 就先跑 `SKILL.md`，最後依協作流程完成驗證與文件更新。

## 環境設定
- `.envrc` 設定 Pants 快取與工作目錄，避免快取權限問題。
  - 若使用 direnv，執行 `direnv allow` 以啟用環境變數。
  - 若未使用 direnv，請手動 `source .envrc`。

## 編碼風格與命名規範
使用標準 Go 格式化（`gofmt`）並遵循 Go 慣例命名（區域變數用 camelCase，匯出識別字用 PascalCase）。檔名以職責命名（例如 `client.go`, `server.go`, `config.go`）。若加入 lint 或 formatter（例如 `golangci-lint`），請在此紀錄版本與執行方式。

## 測試規範
優先使用 Go 內建 `testing` 套件，除非有充分理由。測試檔名以 `_test.go` 結尾，測試函式以 `TestXxx` 命名。可用 `pants test ::` 或 `go test ./...` 執行。

## Commit 與 PR 規範
此目錄尚未初始化 Git。若未來加入 Git，請新增簡短的 commit 訊息規範（例如 `type: summary`）並定義 PR 需求，如關聯議題、設計說明或測試證據。

## Agent 專用說明
本專案使用可重用、工具無關的 Markdown workflows。請將自動化流程說明放在對應的 Markdown 檔案中，除非必要，避免使用工具特定格式。Agent 資料夾結構定義於 `docs/workflows/agent-structure.md`。
