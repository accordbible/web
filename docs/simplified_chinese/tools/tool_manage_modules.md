# 数据库初始化与模块管理

同心圣经 通过两个互补组件实现快速启动与灵活磁盘管理：
- **`LibrarySetup.vue`**：首次启动／更新检查遮罩，自动下载核心数据库、升级更新文件，离线时平滑回退本地数据。
- **`ManageModulesDialog.vue`**：按需安装或删除**圣经**、**注释**与**参考书**模块（支持公开与 `Custom` 私有库）。

---

## 首次启动与自动同步（`LibrarySetup`）

依次检查：核心圣经数据、播客列表（`podcast`）、默认圣经音频（`audio`）、代理工作区（`workspace`），以及可选的私有自定义库（`custom_data`）。离线时若已有本地数据，点击 **继续（Continue）** 即可直接使用。

---

## 按需管理模块（`Manage Modules`）

1. 从 **设置 → 管理模块** 打开。
2. 切换 **圣经（Bibles）**、**注释（Commentaries）**、**书籍（Books）**。
3. 使用搜索框筛选或开启 **已安装（Installed）**；点击右上角**刷新**可从 GitHub 拉取最新目录。
4. **徽章说明**：`Core`（核心，不可删除）、`Installed`（已安装，可删除）、`Custom`（私有自定义库）。

---

## 开发者参考

- **文件**：`LibrarySetup.vue`、`ManageModulesDialog.vue`、`internal/install/`。
- **RPC 方法**：`ListInstallableModules('', refresh)`、`InstallDataModule(category, name, isCustom)`、`DeleteDataModule(category, name, isCustom)`。
