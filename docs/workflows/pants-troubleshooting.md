# Pants 錯誤排查與修正紀錄

## 事件摘要
執行 `pants tailor ::` 時，因為預設快取目錄無寫入權限而失敗。

## 錯誤訊息（摘要）
- `ValueError: Could not initialize store for cache ... Permission denied`
- 路徑：`/home/yuanyu/.cache/pants/lmdb_store/...`

## 原因
執行環境對 `/home/yuanyu/.cache` 無寫入權限，導致 Pants 無法建立本地 cache 與 lmdb store。

## 修正方式
改用可寫入路徑作為 Pants 快取與工作目錄，並關閉 pantsd：

```bash
PANTS_PANTSD=false \
PANTS_CACHE=/tmp/pants-cache \
PANTS_LOCAL_STORE_DIR=/tmp/pants-store \
PANTS_NAMED_CACHES_DIR=/tmp/pants-named-caches \
PANTS_WORKDIR=/tmp/pants-workdir \
pants tailor ::
```

## 結果
`pants tailor ::` 執行成功。

## 後續建議
將上述環境變數寫入 `.envrc`，避免重複設定。
