# 工作流程總覽圖

以下彙整本專案的主要工作流程。各流程的細節與圖表請見對應文件。

## 總覽
- `docs/workflows/skill-usage.md` Skill 使用流程。
- `docs/workflows/agent-collaboration.md` 多 Agent 協作流程。
- `docs/workflows/agent-structure.md` Agent 資料夾結構流程。
- `docs/workflows/pants-go-module.md` Pants + Go 模組流程。

## 關係說明
- 任務起點先判斷是否需要套用 skill，若需要則依 `skill-usage` 流程。
- 不論是否使用 skill，都會進入多 agent 協作流程。
- 協作流程完成後，視需求選擇新增 agent 或新增 Go 模組流程。

## 開發流程整理
- 建立 AI agent：建立 `agents/<agent-name>/`、準備 `README.md`/`workflows.md`、加入 Go 入口與 Pants target。
- Pants + Go：建立 `go.mod` 與 `BUILD`（`go_mod`/`go_package`/`go_binary`/`go_test`）。
- Codex：先看 `AGENTS.md`，有 skill 就先跑 `SKILL.md`，最後依協作流程完成驗證與文件更新。

## Codex Skills
- `skills/ai-agent-pants-go/` 建立 Go agent 與 Pants targets 的技能。
- `skills/code-review-commit-range/` 依 commit 範圍做 code review 的技能。
