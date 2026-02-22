# Agents

每個 agent 都放在 `agents/` 下的獨立資料夾，並包含可執行的 Go 程式或入口。

## 慣例
- 一個 agent 一個資料夾：`agents/<agent-name>/`。
- 每個 agent 必須包含 `README.md`，可加上 `workflows.md`。
- 可重用的提示詞或範本放在 agent 資料夾內。

## 範本
新增 agent 請以 `agents/template/README.md` 為基準。

## Pants 執行
- `pants run agents/$agent:bin -- "hello world"`
- `pants run agents/$agent:bin -- -h`

`$agent` 例如 `ai-agent-demo`。

## 建置 agent binary
- `pants package agents/$agent:bin`
- 輸出路徑請查看指令輸出（通常在 `dist/`）。
