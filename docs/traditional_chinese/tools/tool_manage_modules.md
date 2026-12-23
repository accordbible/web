# 資料庫初始化與模組管理

同心聖經 透過兩個互補元件維持快速啟動與彈性磁碟使用：
- **`LibrarySetup.vue`**：首次啟動／更新檢查遮罩，自動下載核心資料庫、升級更新檔案，並在離線時無縫退回本地資料。
- **`ManageModulesDialog.vue`**：按需安裝或刪除**聖經**、**註釋**與**參考書**模組（支援公開與 `Custom` 私人庫）。

---

## 首次啟動與自動同步（`LibrarySetup`）

啟動時依序檢查：核心聖經資料、廣播播放清單（`podcast`）、預設聖經語音（`audio`）、代理工作區（`workspace`），以及選填的私人自訂庫（`custom_data`）。
- **離線可用**：若資料已安裝且無法連線 GitHub，點擊 **繼續（Continue）** 即可直接離線使用。
- **缺少資料**：連線後點擊 **重試（Retry）**。

---

## 按需管理模組（`Manage Modules`）

1. 從 **設定 → 管理模組** 開啟。
2. 切換 **聖經（Bibles）**、**註釋（Commentaries）**、**書籍（Books）**。
3. 使用搜尋框篩選，或開啟 **已安裝（Installed）** 僅檢視本機模組；點擊右上角**重新整理**可從 GitHub 拉取最新目錄。
4. **徽章說明**：`Core`（核心模組，不可刪除）、`Installed`（已安裝，可刪除釋放空間）、`Custom`（私人自訂庫模組）。

---

## 開發者參考

- **檔案**：`frontend/src/components/common/LibrarySetup.vue`、`frontend/src/components/common/ManageModulesDialog.vue`、`internal/install/`。
- **RPC 方法**：`ListInstallableModules('', refresh)`、`InstallDataModule(category, name, isCustom)`、`DeleteDataModule(category, name, isCustom)`。
- **Web 版差異**：Web 版的模組管理由伺服器端統一控管，公開訪客呼叫會回傳 HTTP `403`。
