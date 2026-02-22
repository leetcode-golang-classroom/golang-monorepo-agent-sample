# Go 編碼規範（供 Codex 使用）

## 目標
- 維持慣用、可讀、易測試的程式碼。
- 優先簡潔，避免過度技巧化。
- 讓 package 邊界清楚且穩定。

## 格式與檔案
- 所有 Go 檔案執行 `gofmt`。
- 檔名以職責命名：`server.go`, `client.go`, `config.go`。
- 一個資料夾只放一個 package。

## 命名
- 匯出識別字用 PascalCase，未匯出用 camelCase。
- 名稱簡潔，避免不常見縮寫；常見縮寫可用 `ID`, `URL`。
- 建構子命名 `NewXxx`，回傳 `*Xxx` 與 `error`。

## 錯誤處理
- 使用 `fmt.Errorf("...: %w", err)` 包裝錯誤並加上脈絡。
- 使用 `errors.Is`/`errors.As` 比對包裝後的錯誤。
- 跨 package 的 sentinel error 要非常謹慎，除非必要。
- 錯誤是值：避免不必要的巢狀與重複處理，保持流程清楚。

## Context
- 需要時，`context.Context` 一律放第一個參數。
- 不要把 context 存在 struct 內。
- timeout 由呼叫端建立，避免在深層 helper 裡隱式建立。

## 併發
- 優先使用 channel 進行協調與明確的 ownership。
- 共享狀態要用 `sync.Mutex` 保護。
- 文件需說明 goroutine 生命週期與終止條件。

## 測試
- 使用 Go 內建 `testing` 套件。
- 測試函式命名為 `TestXxx`，檔名為 `*_test.go`。
- 多案例用 table-driven 測試。
- 測試需具決定性，避免依賴 `sleep`。

## 文件
- 匯出型別與函式需加上註解。
- 如需 package 註解，放在 `doc.go`。

## 依賴管理
- 保持 `go.mod` 精簡，使用 `go mod tidy` 清理。
- 引入第三方依賴前需有明確理由。

## 常見 Go Guideline 來源整理
以下是常見且被廣泛採用的 Go 指引來源，作為本專案的補充參考：
- Go 官方 Code Review Comments：常見錯誤與審查重點清單。
- Effective Go：語言層面的最佳實務（注意其內容較舊，但核心語法觀念仍適用）。
- Uber Go Style Guide：大型專案常見風格與實務約定。
- Go Blog: Errors are values：錯誤處理的設計思維。

實際 review 以本文件規範為主，必要時再參考上述來源。
