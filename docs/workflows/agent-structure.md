# Agent 資料夾結構流程

## 目的
標準化在 `agents/` 下新增 agent 的方式。

```mermaid
flowchart TD
    A[新增 Agent 需求] --> B[建立 agents/<agent-name>/]
    B --> C[新增 README.md]
    C --> D[新增 workflows.md]
    D --> E{是否需要提示詞或範本?}
    E -->|是| F[新增 prompts/ 或 templates/]
    E -->|否| G[完成]
    F --> G
```

## 步驟
1. 建立資料夾：`agents/<agent-name>/`。
2. 新增 `README.md`，描述 agent 的角色、輸入與輸出。
3. 新增 `workflows.md`，列出該 agent 負責的 workflows。
4. 若使用提示詞或範本，放在 agent 資料夾下的 `prompts/` 或 `templates/`。

## 必要內容
`agents/<agent-name>/README.md` 必須包含以下資訊。
- 角色與範圍。
- 責任與不涵蓋項目。
- 輸入與輸出。
- 與其他 agent 的依賴關係。

## 範例
可參考 `agents/template/README.md`。
