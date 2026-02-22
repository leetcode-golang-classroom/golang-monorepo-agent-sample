# Pants + Go 模組流程

## 目的
建立新的 Go 模組或 package，並能在 Pants 下建置。

```mermaid
flowchart TD
    A[新增 Go 模組需求] --> B[選擇 agents/services/libs/tools]
    B --> C[建立 go.mod 或確認共用模組]
    C --> D[新增 BUILD(go_mod 或 go_package)]
    D --> E[新增 go_package/go_binary/go_test]
    E --> F[執行 pants tailor ::]
    F --> G[執行 pants test :: 或 go test ./...]
    G --> H[完成]
```

## 步驟
1. 選擇領域資料夾：`agents/`（可執行 agent）、`services/`（共用）、`libs/`（外部引用）、`tools/`。
2. 若需要新模組，建立 Go 模組根目錄並新增 `go.mod`。
3. 在模組根目錄新增 `BUILD`，放入 `go_mod` target。
4. 在各 package 目錄新增 `go_package` targets，必要時加入 `go_binary` 或 `go_test`。
5. 執行 `pants tailor ::` 自動補齊 targets。
6. 執行 `pants test ::` 或在模組內執行 `go test ./...`。

## Target 檢查清單
- 模組根目錄有 `go_mod`。
- 每個 package 目錄有 `go_package`。
- 可部署程式使用 `go_binary`。
- 測試使用 `go_test`。
