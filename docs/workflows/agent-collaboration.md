# 多 Agent 協作流程

## 目的
協調多個 agent 的工作，確保變更可追溯、一致且可測。

```mermaid
flowchart TD
    A[任務需求/請求] --> B[Planner: 定義範圍與驗收]
    B --> C[Implementer: 變更程式碼/文件]
    C --> D[Verifier: 執行檢查/測試]
    D --> E[Documenter: 更新 docs/ 與 AGENTS.md]
    E --> F[完成]
```

## 角色
- Planner：釐清範圍、驗收標準與風險。
- Implementer：寫程式碼並更新文件。
- Verifier：執行檢查並驗證行為。
- Documenter：更新 `docs/` 與 `AGENTS.md`（如流程或指令有變動）。

## 流程
1. Planner 產出簡短的任務摘要與影響資料夾。
2. Implementer 完成變更並記錄假設。
3. Verifier 執行相關指令並記錄結果。
4. Documenter 更新文件。

## 交接注意事項
- 每個角色在相關 README 或 workflow 檔案中寫下簡短摘要。
- 若無法執行指令，必須說明原因。
