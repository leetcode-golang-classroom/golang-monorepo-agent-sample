# Skill 使用流程

## 目的
標準化 agent 在任務中如何發現與套用技能（skills）。

```mermaid
flowchart TD
    A[任務需求/請求] --> B{是否有匹配的 skill?}
    B -->|是| C[開啟對應 SKILL.md]
    C --> D[依指引執行]
    D --> E[記錄使用的 skills]
    B -->|否| F[使用一般流程]
    E --> G[完成]
    F --> G
```

## 步驟
1. 先查看 `AGENTS.md` 的規範與可用 skills。
2. 若有符合任務的 skill，開啟其 `SKILL.md` 並遵循流程。
3. 僅使用必要的最小 skill 集合。
4. 在相關 agent 紀錄或 workflow 更新中註明使用的 skills。

## 現有 Skills
- `skills/ai-agent-pants-go/` 建立 Go agent 與 Pants targets 的技能。
- `skills/code-review-commit-range/` 依 commit 範圍做 code review 的技能。
- `skills/resume-optimizer/` 以 STAR 格式根據 GitHub 與履歷生成精煉履歷的技能。

## 注意事項
- 不要在多個回合中假設 skill 持續有效，除非再次被提及。
- 若 skill 缺失或被阻擋，需說明原因並改用 fallback 流程。
