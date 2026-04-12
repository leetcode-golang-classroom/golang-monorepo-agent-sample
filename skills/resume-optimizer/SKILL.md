---
name: resume-optimizer
description: 以 STAR 格式根據 GitHub profile 與現有履歷生成精煉 Markdown 履歷。使用 NotebookLM 萃取事實，由 Claude 撰寫，禁止捏造數字。
---

# Resume Optimizer

## 概覽
本技能協助求職者將 GitHub profile 與現有履歷，透過 NotebookLM 進行事實萃取，再由 Claude 以 STAR 格式（Situation, Task, Action, Result）重寫為精煉的 Markdown 履歷。

## 前置需求
- GitHub public profile URL
- 現有履歷（本機 PDF/文字檔、貼上文字，或可公開存取的 URL）
- （建議）已安裝並驗證 NotebookLM skill：`~/.claude/skills/notebooklm/`
- （選填）目標職缺描述

---

## 工作流程

### Phase 0：前置確認

向使用者收集以下資訊：

1. **GitHub URL**（例：`https://github.com/username`）
2. **現有履歷**，三種模式擇一：
   - `file` — 本機路徑（例：`~/resume.pdf` 或 `~/resume.txt`）
   - `paste` — 直接貼上履歷文字內容
   - `url` — 可公開存取的 URL（例：Google Doc 公開連結）
3. **NotebookLM notebook URL**（待 Phase 1 建立後提供；若已有可直接跳至 Phase 2）
4. **目標職缺描述**（選填，貼上 JD 文字或 URL）

確認 NotebookLM 登入狀態：

```bash
python ~/.claude/skills/notebooklm/scripts/run.py auth_manager.py status
```

- 若驗證成功 → 繼續 Phase 1
- 若驗證失敗或 notebooklm skill 未安裝 → 進入 **Fallback 模式**

---

### Phase 1：建立 Notebook（使用者操作）

> 此 Phase 由使用者在瀏覽器中手動完成。

指引使用者：

1. 前往 [notebooklm.google.com](https://notebooklm.google.com) 並登入
2. 點擊「新增 notebook」
3. 加入來源：
   - **來源 1**：GitHub profile URL（`https://github.com/username`）
   - **來源 2**：履歷檔案（上傳 PDF）或貼上文字（選「複製文字」來源）
   - （選填）**來源 3**：目標職缺 URL 或貼上 JD 文字
4. 等待來源處理完成（通常 30 秒至 2 分鐘）
5. 點擊右上角「分享」→「取得連結」→ 設定為「知道連結的人可以查看」
6. 複製 notebook URL 並提供給 Claude

取得 URL 後進入 Phase 2。

---

### Phase 2：資料萃取（NotebookLM 查詢）

使用以下指令依序執行 3-4 次查詢。將 `[NOTEBOOK_URL]` 替換為實際的 notebook URL。

**查詢 A：GitHub 專案清單與技術棧**

```bash
cd ~/.claude/skills/notebooklm && python scripts/run.py ask_question.py \
  --notebook-url "[NOTEBOOK_URL]" \
  --question "請列出此人 GitHub 上所有公開 repository 的名稱、簡短描述、主要程式語言與技術棧，以及 star 數（若有）。請以 JSON 陣列格式回答，每個項目包含 name, description, languages, stars 欄位。"
```

**查詢 B：履歷結構化資料**

```bash
cd ~/.claude/skills/notebooklm && python scripts/run.py ask_question.py \
  --notebook-url "[NOTEBOOK_URL]" \
  --question "請從履歷中萃取以下結構化資料，以 JSON 格式回答：工作經歷（公司、職稱、起訖時間、工作描述）、學歷（學校、科系、學位、畢業年份）、技能清單、獎項或認證。"
```

**查詢 C：可量化成果與關鍵詞彙**

```bash
cd ~/.claude/skills/notebooklm && python scripts/run.py ask_question.py \
  --notebook-url "[NOTEBOOK_URL]" \
  --question "請找出所有可量化的成果（數字、百分比、規模、時間縮短等），以及在職涯中反覆出現的關鍵技術能力或領域專長。請列點回答，並標注來源（GitHub/履歷）。"
```

**查詢 D（選填，需有目標 JD）：職缺關鍵字對應**

```bash
cd ~/.claude/skills/notebooklm && python scripts/run.py ask_question.py \
  --notebook-url "[NOTEBOOK_URL]" \
  --question "根據職缺描述中的關鍵要求，找出此人的 GitHub 專案或履歷中有哪些直接相關的經驗或技術，列出對應關係（職缺要求 → 個人佐證）。"
```

> 注意：NotebookLM 每日查詢上限約 50 次，4 次查詢遠低於上限。

---

### Checkpoint：萃取資料驗證

進入 Phase 3 前，確認以下欄位均已從查詢中取得：
- [ ] 至少 1 筆工作經歷（含公司、職稱、時間）
- [ ] 至少 1 個 GitHub repo（含描述、語言）
- [ ] 技能清單（至少 3 項技術）
- [ ] 至少 1 個量化成果（或明確確認「無量化數據，使用相對語言」）

若任一項缺失，針對缺失項目重新執行對應查詢或向使用者要求補充。

---

### Phase 3：STAR 格式重寫

依 Phase 2 萃取的資料，將每筆工作經歷與專案改寫為 STAR 結構。

#### STAR 萃取演算法

**Step 3-1：建立工作清單**
- 從查詢 B 的結果取出每筆工作經歷（公司+職稱+起訖）
- 從查詢 A 的結果取出每個有描述的 GitHub repo

**Step 3-1.5：補齊「五面向」訪談（每一份工作經歷都要補）**
- 大企業影響範圍：影響規模（使用者數、部門/團隊人數、影響範圍）
- 管理人數/協作：是否帶人、協作人數、溝通協調內容
- 多國/跨國合作：與海外團隊、供應商或原廠協作情況
- 多項目並行：同時推進的多個專案與進度控管方式
- 數字榮譽/指標：效能、成本、時間、使用率、營收等量化成果

> 若某面向沒有資訊，標註「無」或改用定性描述，禁止捏造數字。

**提問模板（每一份工作經歷依序詢問）**
1. **大企業影響範圍**：這段工作影響的使用規模或範圍？（例如：影響多少人/部門/使用者）
2. **管理人數/協作**：是否帶領或協作團隊？人數與分工/協調方式？
3. **多國/跨國合作**：是否與海外團隊、供應商或原廠協作？情境是什麼？
4. **多項目並行**：是否同時推進多個專案？各專案是什麼？
5. **數字榮譽/指標**：是否有量化成果？（效能、成本、時間、使用率、營收等）

**範例問句**
- 大企業影響範圍：「這個專案影響到多少使用者或內部同事？例如影響 20 人團隊或 1,000 名用戶？」
- 管理人數/協作：「是否帶領同事或跨部門合作？帶幾人、如何協調與分工？」
- 多國/跨國合作：「是否與海外團隊/原廠協作？例如與 AWS 原廠溝通排除問題？」
- 多項目並行：「是否同時推進多個專案？各自的目標與你如何控管進度？」
- 數字榮譽/指標：「是否有具體數字成果？例如效能提升 50%、回應時間 1.5s 內、使用率提升 10%？」

**Step 3-2：對每筆工作/專案依序填入 STAR 四格表**
- Situation → 從工作描述或 repo description 提取「背景問題/挑戰」
- Task      → 從職責描述或 repo README 提取「具體目標」
- Action    → 從技術棧、commits 描述或工作描述提取「具體技術動作」（動詞開頭）
- Result    → 優先從查詢 C 的量化成果填入；若無，使用定性相對語言

**Step 3-3：每筆 STAR 寫成 2-3 條獨立 bullet point（非子層縮排）**
- Bullet 1：S+T（一句帶出情境與目標）
- Bullet 2：A（一句描述關鍵技術行動，動詞開頭）
- Bullet 3：R（一句結果，有數字用數字，沒有用相對詞）

**Step 3-4：禁止捏造數字 check**
- 每個 R 如含數字，必須能在查詢 A/B/C 中找到原始出處
- 無法找到出處的數字，改為相對性語言（「大幅縮短」、「顯著提升」）

#### STAR 格式定義

| 元素 | 說明 |
|------|------|
| **S**ituation | 背景情境：當時面對什麼問題或挑戰 |
| **T**ask | 任務目標：需要達成什麼 |
| **A**ction | 具體行動：做了哪些技術或流程決策 |
| **R**esult | 量化結果：帶來什麼影響（數字優先，無數字用定性描述） |

#### GitHub 專案的 STAR 對應原則

- **Situation** = 此專案解決了什麼問題（為何建立）
- **Task** = 建置目標（預期達到什麼功能或效果）
- **Action** = 使用的技術方案與設計決策
- **Result** = GitHub stars、用戶數、下載量，或定性影響（「成為團隊標準工具」）

#### 撰寫規則

- **嚴禁捏造數字**：若無量化數據，使用相對性語言（「顯著降低」、「大幅縮短」、「成為主要使用工具」）
- 每條經歷壓縮為 2-4 行的 bullet point，保留 STAR 的精髓
- 優先使用主動語態與強動詞（built, designed, reduced, led, automated）
- 弱項重新框架：例如「初創公司資源有限」→ 「在資源受限環境中獨立交付完整功能」

---

### Phase 4：輸出 Markdown 履歷

依以下標準區塊輸出完整履歷：

```markdown
# 姓名

**Email** | **LinkedIn** | **GitHub** | **地點**

---

## 個人摘要

（2-3 句話，結合最強技術能力、年資與求職方向）

---

## 工作經歷

### 職稱 @ 公司名稱
*起訖時間*

- 為解決 [問題情境]，負責 [任務目標]（S+T）
- 使用 [技術方案] 實作 [具體功能/改進]（A）
- 達成 [量化或定性結果]（R）

（每筆工作 2-3 條 bullet）

---

## 專案經歷

### 專案名稱
*技術棧：Go, Docker, PostgreSQL*

- 為解決 [問題情境]，目標達成 [專案功能/效果]（S+T）
- 使用 [技術方案] 設計並實作 [核心模組]（A）
- 達成 [成果，例：GitHub ⭐ 120、被 3 個開源社群採用]（R）

---

## 技術技能

- **程式語言**：Go, Python, TypeScript
- **框架/工具**：Docker, Kubernetes, PostgreSQL, Redis
- **其他**：CI/CD, Agile, 系統設計

---

## 學歷

### 學位 @ 學校名稱
*畢業年份*

---

## 獎項與認證

- 獎項名稱（年份）
```

完成後告知使用者：
- 可使用 `pandoc resume.md -o resume.pdf` 將 Markdown 轉換為 PDF
- 建議使用 VS Code Markdown Preview 或 Typora 預覽排版

---

## Fallback 模式

當 NotebookLM skill 未安裝或驗證失敗時啟動：

> ⚠️ NotebookLM 不可用，改用 Fallback 模式（WebFetch + 直接讀取履歷）

1. **GitHub 資料**：使用 WebFetch 抓取 `https://github.com/[username]`，解析頁面中的 repository 清單與技術棧

   解析 GitHub 頁面時，尋找以下元素：
   - repo 名稱：`<a>` 含 `itemprop="name codeRepository"`
   - repo 描述：`<p>` 含 `itemprop="description"`
   - 主要語言：`<span>` 含 `itemprop="programmingLanguage"`

   若頁面需登入或回傳 404，告知使用者該 GitHub profile 為私人，改為要求使用者手動貼上 repo 清單。

2. **履歷資料**：
   - `file` 模式 → 直接讀取本機檔案
   - `paste` 模式 → 使用使用者貼上的文字
   - `url` 模式 → 使用 WebFetch 抓取
3. 跳過 Phase 1-2，直接以抓取的原始資料進入 Phase 3

> 注意：Fallback 模式無 NotebookLM 的引用驗證，萃取準確度較低，仍須遵守禁止捏造數字原則。

---

## 參考
- `skills/notebooklm/` — NotebookLM skill 安裝與驗證
- `AGENTS.md` — Codex Skills 清單
- `docs/workflows/skill-usage.md` — Skill 使用流程
