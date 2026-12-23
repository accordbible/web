# 家族树与人物关系图

**人物关系**工具（`FamilyTool.vue` + `RelationGraph.vue`）支持交互式浏览圣经家谱——显示父母、配偶、子女、全血缘兄弟姐妹及同父／同母异母兄弟姐妹，并内置可视化**关系图（Relationship Graph）**。

---

## 用户步骤指南

1. **打开工具**：从 **左侧菜单 → 搜索与参考 → 关系**，或从 **索引 → 人物关系图** 点击人物打开。
2. **选择人物**：在 **人物（Person）** 下拉菜单输入姓名（支持防抖筛选与虚拟滚动）。
3. **阅读家族卡片**：上方为**父母**，中央高亮卡片含**配偶**，下方为**子女**；可展开折叠区查看**兄弟姐妹**、**同父异母**与**同母异父**兄弟姐妹。点击任意亲属按钮即可跨世代跳转。
4. **交互式关系图**：展开底部 **关系图（Relationship Graph）**，点击节点即可跳转至对应人物。
5. **快捷跳转**：**圣经人物**（`person`）或 **显示所有经文**（`auto_stories`）。

---

## 开发者参考

- **文件**：`frontend/src/components/tools/FamilyTool.vue`、`frontend/src/components/tools/RelationGraph.vue`。
- **RPC 方法**：`ListPeople()`、`GetFamilyGraph(id)`。
