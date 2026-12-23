# 圣经地图与旅程规划

**同心圣经（AccordBible）** 内置两套交互式 **Leaflet + OpenStreetMap** 地理工具：**地图**（`MapTool.vue`）用于探索圣经地点与测量直线距离；**旅程**（`JourneyTool.vue`）用于规划多站路线、查看各段与总距离、拖拽排序、复制行程与导出高分辨率 `.png` 图片。

---

## 第一部分：圣经地图（`Maps`）

### 用户步骤指南
1. **打开地图**：从 **左侧菜单 → 搜索与参考 → 地图**、工具标签页 **`+`** 菜单，或从 **整章索引 → 本章地图** 打开。
2. **搜索地点或经文出处**：输入地名（如 `Jerusalem`、`Bethlehem`、`Corinth`）或经文（如 `Acts 16`、`Gen 12:1-9`），从自动完成列表选择或按 **Enter** 加入地图；可用**历史记录**（或 `↑`）还原上次查询。
3. **工具栏控制**：**显示所有已定位地点**（`public`）、**清除标记**（`clear`）、**缩放至全部标记**（`center_focus_strong`）、**导出图片**（`image`）、**由这些地点绘制旅程**（`route`）。
4. **测量两地距离**：在工具栏下方的 **从（From）** 与 **到（To）** 下拉菜单选择地点，切换 **公里（km）**／**英里（mi）**。
5. **查看标记列表**：点击任意行居中地图；点击 **文章** 查看完整条目；点击 `×` 移除该标记。

---

## 第二部分：旅程规划（`Journey`）

1. **打开旅程**：从 **左侧菜单 → 搜索与参考 → 旅程**、**整章索引 → 本章旅程**，或从 **地图** 的 `route` 按钮打开。
2. **命名旅程**并添加停靠站（搜索地名／经文，或点击 **本章按钮** `menu_book` 自动添加当前章地点）。
3. **排序与编辑**：拖拽或使用**上移／下移**箭头调整顺序；点击 **反转旅程**（`swap_vert`）一键倒转路线；顶部实时显示总距离（`km` / `mi`）。
4. **复制或导出**：**复制行程**（`content_copy`）或 **导出图片**（`image`）输出带编号标针与路线的 `.png` 地图。

---

## 第三部分：开发者参考

- **文件**：`MapTool.vue`、`JourneyTool.vue`、`journey_map.go`、`map_tiles.go`、`internal/mapimg/`。
- **RPC 方法**：`ListMapPlaces()`、`SearchMapLocations(query)`、`RenderMapPicture(places, fromId, toId)`、`RenderJourneyMap(stops)`、`SavePNG(fileName, dataURL)`。
