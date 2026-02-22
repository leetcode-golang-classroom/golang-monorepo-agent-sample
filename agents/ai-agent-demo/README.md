# Agent：AI Agent Demo

## 角色
示範用的簡易 AI agent，提供最小可執行範例與 Pants 結構。

## 輸入
- 命令列參數或 stdin。

## 輸出
- 將輸入內容以 `[demo]` 前綴回應。

## 依賴
- 共用邏輯位於 `services/agent_core/`。

## 工作流程
- 參考 `docs/workflows/agent-structure.md`。
- 參考 `docs/workflows/pants-go-module.md`。

## 使用方式
- 透過 Pants 執行：
  - `pants run agents/ai-agent-demo:bin -- "hello world"`
  - `pants run agents/ai-agent-demo:bin -- -h`

## 建置 binary
- `pants package agents/ai-agent-demo:bin`
- 輸出路徑請查看指令輸出（通常在 `dist/`）。
