# 主題集合：應許與平行經文（`Promises` / `Parallels`）

**應許（Promises）** 與 **平行經文（Parallels）** 共用統一的 `CollectionTool.vue` 元件，支援**主題清單**與**大綱**雙檢視、分佈長條圖（可匯出 PNG）、平行經文**文字差異高亮**與**並排對照**，以及 `.txt` / `.docx` / `.xlsx` 匯出。

---

## 使用者步驟教學

1. **開啟工具**：從 **左側選單 → 搜索與參考** 選擇 **應許** 或 **平行經文**。
2. **切換 `主題` 與 `大綱`**：
   - **主題**：在左側清單瀏覽或搜尋條目（可用選單按鈕收合側欄）。
   - **大綱**：按需展開結構化大綱內容。
3. **搜尋、篩選與分佈圖**：
   - 輸入關鍵字搜尋（支援語意／相似文章退回提示）。
   - 點擊 **分佈（Distribution）** 檢視各書卷出現次數，點擊長條即可篩選該書卷，或匯出 `.png` 圖表。
4. **平行經文模式專屬功能**：
   - **高亮差異（Highlight Differences）**：標記平行經文間的用字差異。
   - **並排顯示（Side by Side）**：以多欄對照網格呈現。
5. **經文操作與匯出**：點擊任一經節標籤可開啟於聖經窗格、目前分頁、新分頁、比較譯本或引用至代理。匯出選單支援**目前顯示經文**或**全部符合項目**（`TXT`、`DOCX`、`XLSX`）。

---

## 開發者參考

- **檔案**：`frontend/src/components/tools/CollectionTool.vue`（依 `tab.title` 切換應許與平行經文行為）。
- **RPC 方法**：`ListCollectionTopics`、`GetCollectionList`、`GetCollectionVerses`、`GetCollectionVersesAll`、`GetOutlineChapters`、`GetOutlineChapter`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`。
