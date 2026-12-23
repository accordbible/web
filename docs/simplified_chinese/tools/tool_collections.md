# 主题集合：应许与平行经文（`Promises` / `Parallels`）

**应许（Promises）** 与 **平行经文（Parallels）** 共用 `CollectionTool.vue` 组件，支持**主题**与**大纲**双视图、分布柱状图（可导出 PNG）、平行经文**文字差异高亮**与**并排对照**，以及 `.txt` / `.docx` / `.xlsx` 导出。

---

## 用户步骤指南

1. **打开工具**：从 **左侧菜单 → 搜索与参考** 选择 **应许** 或 **平行经文**。
2. **切换 `主题` 与 `大纲`**：浏览主题列表（可收合侧栏）或展开结构化大纲。
3. **搜索、筛选与分布图**：输入关键词搜索（支持相似文章提示）；点击 **分布（Distribution）** 按书卷筛选或导出 `.png` 图表。
4. **平行经文模式**：可开启 **高亮差异（Highlight Differences）** 与 **并排显示（Side by Side）**。
5. **导出**：支持导出**当前显示经文**或**全部匹配项**（`TXT`、`DOCX`、`XLSX`）。

---

## 开发者参考

- **文件**：`frontend/src/components/tools/CollectionTool.vue`。
- **RPC 方法**：`ListCollectionTopics`、`GetCollectionList`、`GetCollectionVerses`、`GetCollectionVersesAll`、`GetOutlineChapters`、`GetOutlineChapter`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`。
