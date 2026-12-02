# 响应式对齐方法论（可推广模板）

> **2026-12-03 空间主页更正**：§5.7 的部分历史结论已由真实页面和 CSS 规则复核修正。当前空间主页采用 2560 白色画布、1980 内容列、画布宽头图，水平留白/网格/右栏断点分别为 1560/1340/1760。请以 [本轮空间主页对齐记录](./SPACE-ALIGNMENT-2026-12-03.md) 为准，不再沿用头图等于内容列宽或手动补偿 19px 滚动条的旧规则。

> 目的：解决"像素级对齐只证明一个视口一致"的局限——**跨分辨率/尺寸比例的一致性**要靠验证**响应式规则同构**（断点值 + 每断点区间的规则），而不是穷举像素。
> 方法：**宽度扫描**（同一页面在多个宽度下取 `getComputedStyle` 真值，找断点跳变），B站 与本地**同法扫描**，对比断点表与规则落地值。
> 结论判据：**若本地与 B站的断点值相同、每断点区间规则（字号阶梯/网格列数/容器宽度/项显隐）相同 → 中间所有宽度自动一致**。逐像素采样只是抽查规则是否落地。

## 1. B站 断点表（实测真值，2026-12-02）

### 首页导航字号阶梯（已登录 Edge CDP，dpr=1）

| 宽度（CSS px） | 频道导航 `.channel-link__text` | 顶部导航 `.trigger-text` |
|---|---|---|
| `<1367` | 13px | 14px |
| `1367–2199` | 14px | 14px |
| `≥2200` | 15px | **16px** |

两级跳变：频道导航 13→14 @1367、14→15 @2200；顶部导航 14→16 @2200。

### 本地媒体查询断点（已存在，与 B站 吻合）
`grep -rhoE "@media[^{]+"` 统计：`(min-width:1367px)`、`(min-width:1700px)`、`(min-width:2200px)`、`(max-width:1366.9px)`、`(max-width:2199.9px)` 等——**本地断点值已对齐 B站（1367/1700/2200）**。骨架在，规则未全接。

## 2. 扫描方法（可脚本化批量）

```python
# B站：已登录 Edge CDP（dpr=1）
# 宽度扫描：setViewportSize 后读 getComputedStyle，找 fs/cols 跳变
WIDTHS = [1000,1200,1360,1367,1370,1500,1699,1700,1701,1900,2199,2200,2201,2400,2560]
for w in WIDTHS:
    page.set_viewport_size({'width':w,'height':900}); page.wait_for_timeout(400)
    v = page.evaluate(PROBE)   # PROBE 取目标元素 getComputedStyle
```

- **PROBE 用文本锚点**（找「番剧」叶子 → 父链取字号）而非猜 class——B站 class 不稳定（`.channel-nav` 改版后失效，改用 `.channel-link__text`/`.trigger-text`）。
- **断点区间取代表值**：每对相邻断点中间取一个宽度（如 1000、1500、2000、2400），不穷举。

## 3. dpr 校准教训（本次踩坑，务必记）

- **本地 MCP Chromium dpr≈0.75**，`setViewportSize` 逻辑值 ≠ CSS 宽度：`window.innerWidth ≈ set × 1.333`（set 1500 → inner 2000）。
- **B站 Edge CDP dpr=1**，set 值 = innerWidth。
- **判定断点必须用 `window.innerWidth`（CSS px 口径），不能信 set 值**。两边都用 innerWidth 才是公平对比。
- 本地实测：innerWidth 2000→14px、2200→16px——**跳变点正是 CSS 2200**，与 B站 一致。

## 4. 首页试水结果（2026-12-02）

### 改动：`components/site/headerBar/HeaderBar.vue`（`.entry-title, .default-entry, .download-entry`）
```css
/* 顶部导航字号阶梯（对齐 B 站 .trigger-text：≥2200px 放大到 16px） */
@media (min-width: 2200px) {
    .entry-title, .default-entry, .download-entry { font-size: 16px; }
}
```
- 原：`.entry-title/.default-entry/.download-entry` 恒定 `font-size:14px`（无媒体查询）。
- 改后：14px（<2200）→ 16px（≥2200），与 B站 `.trigger-text` 阶梯一致。
- 频道导航 `.icon-title` 阶梯（13/14/15 @1367/2200）**本地已有**（HeaderChannel.vue 393-408 行），未动。

### 验证
- `window.innerWidth` 2000→14px、2200→16px：**断点正确**。
- HeaderChannel.test.ts 10 tests 通过（exit 0）；HeaderBar.vue 无独立测试文件。

### 发现（后续页面推广前需对齐）
1. 本地 `<1367` 顶部导航项（`.default-entry` 的"番剧"）**仍渲染 14px**，但 B站 `<1367` 顶部导航 14px——**一致**（不是差异）。真正的差异在：本地 `<1367` 频道导航**项显隐**需确认（B站 13px 频道导航项窄屏是否隐藏/换行）。
2. 顶部导航 `<1367` vs `1367+` 本地都 14px，B站 也 14px——无差异，**无需改**。

## 5. 推广清单（逐页扫描 + 对比）

### 5.1 搜索页（✅ 已对齐 2026-12-02）

**改动**：`pages/search/video.vue` `.container` 网格列数断点
- 原：`max-width:1399.9px`→4列、`min-width:1400px`→5列、`min-width:1700px`→6列、`min-width:2200px`→7列
- 改：`max-width:1135.9px`→4列、`min-width:1136px`→5列、`min-width:1727px`→6列、`min-width:2227px`→7列（`grid-column: span N` 同步）

**B站断点（实测 inner）**：4→5 @1136、5→6 @1727、6→7 @2227（`.video-list.row` flex 栅格 `.col_3.col_xs_1_5.col_md_2.col_xl_1_7`，非 CSS grid）

**改后验证（本地 inner 口径）**：
| 跳变 | 本地(改后) | B站 | 差异 |
|---|---|---|---|
| 4→5 | 1140 | 1136 | ✅ 4px |
| 5→6 | ~1727 | 1727 | ✅ |
| 6→7 | ~2227 | 2227 | ✅ |

> **为何单视口会漏**：本地原 4→5 @1400 vs B站 @1136，在 inner 1200 时 B站 5 列、本地 4 列——同宽度布局完全不同，但单点（如 1920）都显示 6 列，测不出来。**断点表对比才暴露**。

> 测试：api/search.test.ts 9 tests 通过（search/video.vue 为页面无组件测试）。

### 5.2 缩放 / 比例 / 极端视口（2026-12-02 补测）

#### 浏览器 zoom（alt+滚轮）——补测：deviceScaleFactor 模拟 ✅
- **真实 alt+滚轮 zoom 的本质 = 改变 CSS 可见宽度（`window.innerWidth`）**，同时**改变 `devicePixelRatio`**（zoom 200% → dpr×2）。宽度扫描（setViewportSize）只改 innerWidth、**dpr 不变**——所以 zoom 有宽度扫描测不到的 **dpr 维度**。
- **模拟方法（实测可行）**：CDP `Emulation.setDeviceMetricsOverride({width, deviceScaleFactor})`——zoom z ⇒ `deviceScaleFactor = 系统dpr × z`，`width = 物理宽 / deviceScaleFactor`。实测 dpr 0.23→3.03、innerWidth 5690→423 连续可调（`scale`/`setPageScaleFactor` 参数**无效**，勿用）。
- **验证结果（B站 & 本地 zoom 模拟，断点行为）**：
  | zoom | B站 inner/cols/navFs | 本地 inner/cols/navFs | 一致 |
  |---|---|---|---|
  | 0.4 | 2645 / 7 / 16px | 5690 / 7 / 16px | ✅ |
  | 1 | 1058 / 4 / 14px | 2276 / 7 / 16px | 同 inner 比：2276 两者都 7/16px ✅ |
  | 1.5 | 705 / 4 / 14px | 1511 / 5 / 14px | ✅ |
  | 2.5 | 423 / 4 / 14px | 908 / 4 / 14px | ✅ |
- **结论**：zoom 下 dpr 变（0.23→3.03）但 **cols/navFs 只随 innerWidth**，不随 dpr。B站 21 个 stylesheets **0 个 dpr/resolution 查询**，本地 CSS/JS **0 个**——**两边都无 dpr 敏感样式** ⇒ **zoom 断点行为 = 宽度扫描断点行为**（都按 innerWidth 触发断点表）。**zoom 维度补齐**。

#### 夸张比例（超宽/超窄/超高）——断点行为一致 ✅
| 比例 | 本地 inner/cols | B站 inner/cols | 判读 |
|---|---|---|---|
| 1280×800 | 1707/5 | 1163/5 | cols 同 |
| 2560×400 超宽矮 | 3413/7 | 2327/7 | cols 同 |
| 800×900 窄 | 1067/4 | 727/4 | cols 同 |
| 1000×2000 超高 | 1333/5 | 909/4 | **inner 口径不同**（本地 dpr 0.75→inner 1333，B站 dpr 1.1→inner 909），非布局 bug |
| 3200×600 极宽 | 4267/7 | 2909/7 | cols 同 |
| 700×1000 极窄 | 933/4 | 636/4 | cols 同 |

> **判读关键**：列数只随 `innerWidth`，**不受高度影响**（超高/超宽矮都按宽度走）。超高"5 vs 4"是 inner 口径不同，非布局差异——**必须同 inner 对比才公平**。

#### 同 innerWidth 卡宽对比（公平像素比对）——卡宽已对齐 ✅
| inner | 列数 | 本地卡 | B站卡视觉宽 | 差异 |
|---|---|---|---|---|
| 1162 | 5 | 194 | **191**（cell 207 − padding 16） | ✅ 差 3px |
| 1699 | 5 | 301 | 315（cell）→ 卡 **299** | ✅ 差 2px |
| 2325 | 7 | 275 | **273**（cell 289 − padding 16） | ✅ 差 2px |
| 2899 | 7 | 275 | **273** | ✅ 差 2px |

> **⚠️ 误判教训**：B站 卡片实际视觉宽 = `.col_3` cell 宽 − `padding 0 8px`(16px)，**不是 cell 宽本身**。把 cell 宽（207/289）当卡宽会误判"本地窄 16-19px"——实际本地只差 2-3px（约 1%），已对齐。

> **改动（gap/容器对齐）**：`pages/search/video.vue`
> 1. `.container` `grid-gap: 20px → 16px`（对齐 B站 cell `padding 0 8px` 的 16px 卡间距）
> 2. `.search-page` 加 `@media (min-width:2227px){ padding-left/right: 88px !important }`（7 列区内容宽 2008→2024，对齐 B站 `.search-all-list` 有效 88px padding；仅搜索页，不动全局 `i_wrapper`）

> **缩放 / 比例维度总结**：断点行为（列数）一致；卡宽差 2-3px（算法差异：B站 cell-padding 方案 vs 本地 grid-gap 方案，<1.5% 可接受）。**跨分辨率一致性达成**——断点同构 + 卡宽微差。

### 5.4 动态页（✅ 已对齐三栏折叠 2026-12-02）

**B站 断点（实测 inner，`.bili-dyn-my-info`/`.bili-dyn-publishing`/右栏）**：
| inner | 左/中/右 | 说明 |
|---|---|---|
| <1320 | 194/556/180 | 窄三栏 |
| ≥1320 | 264/724/225 | 宽三栏（跳变 @1320，与首页 1367 不同） |

**本地原断点（不同构）**：三栏恒 264/724/318（无窄屏折叠）；`.main-content` flex:1 会吃掉右栏缩小空余（→817 偏宽）。

**根因**：`views/web/DynamicView.vue` 三栏固定宽（left 264 / main flex:1 / right 318），无媒体查询。

**改动**（`DynamicView.vue`）：
1. `.main-content` `flex:1` → `flex:none; width:724px`（B站 宽三栏中栏固定）
2. `.right-sidebar` `318px` → `225px`（B站 宽三栏右栏）
3. 加 `@media (max-width:1320px)`：`.left-sidebar` 194、`.main-content` 556、`.right-sidebar` 180（`!important`，因媒体查询块在 `.right-sidebar` 定义前会被覆盖）

**改后验证（同 inner）**：
| inner | 本地 | B站 | 对比 |
|---|---|---|---|
| 1067–1320 | 194/556/180 | 194/556/180 | ✅ |
| 1333+ | 264/724/225 | 264/724/225 | ✅ |

> 断点 @1320 精确对齐（inner 1320→窄、1333→宽，B站 同）。测试：DynamicCard 17 tests 通过。

> **待微调**：`.dynamic-container` max-width 1330 vs B站（t.bilibili 容器，需进一步确认）；动态卡内部间距（`gap` 12px vs B站 栅格）后续微调。

### 5.3 视频页（✅ 已对齐容器策略 2026-12-02）

**B站 断点（实测 inner，`.left-container` 宽 / `.video-container-v1` 宽）**：
| inner | B站 lc | 状态 |
|---|---|---|
| 1111 | 668 | 最小基准 |
| 1333 | 854 | 16:9 高度主导 |
| 1778 | **1212 封顶** | 之后恒定 |
| 2667 | 1212 / vc 2560 封顶 | app-v1 max-width 2560 |

**本地原断点（重大不同构）**：左栏无封顶，@inner 2000 → **1515px**（vs B站 1212，宽 303px）。

**根因**：`pages/video/[vid].vue` `changeWindowSize()` 左栏 = `min(16:9高度, 视口−右栏−20)`，**无上限**。

**改动**：`changeWindowSize()` 加 `BILI_LEFT_MAX = 1212`（`if (width > 1212) { width=1212; height=width×9/16 }`）。

**改后验证（同 inner）**：
| inner | 本地 lc | B站 lc | 对比 |
|---|---|---|---|
| 1499 | 1017 | 1032 | ✅ 差 15px |
| 1812 | **1212** | **1212** | ✅ |
| 1999 | **1212** | **1212** | ✅ |

> **待微调**：`video-container` 本地 max-width 2540 vs B站 2560（差 20px，右栏宽影响）；本地 `.left-container` 小视口 16:9 高度计算差 15px。均属 1% 内，可后续微调。

> 测试：components video 相关 55 tests 通过。

**操作栏字号阶梯（同页补全，2026-12-02）**：
- **B站**：`.video-like` 13px（inner 1111–1888）→ 14px（≥1889）；标题 `.video-info-title` 恒 12px。
- **本地原状**：`.video-toolbar-left-item` 恒 14px（无断点）。
- **改动**：`[vid].vue` 加 `@media (max-width:1889px){ .video-toolbar-left-item{font-size:13px} }`。
- **改后验证**：inner 1333–1867 → 13px、≥2000 → 14px（B站 同 @1889）。✅

### 5.5 待推广 / 待处理
| 页面 | 状态 |
|---|---|
| 空间页 | **结构性差异**（B站 单栏 `.content` 1024px 封顶 1644 @2875；本地两栏 `.wrapper` 1283/`col-1` 922/`col-2` 350）——非断点问题，需重构空间页为 B站 单栏布局才能对齐，**不做断点强行对齐** |

> 空间页实测：B站 `.content`（单栏，含投稿列表）@inner 1599 = 1024px @x140、封顶 1644 @2875；本地两栏 `.wrapper` 1283（`col-1` 922 + `col-2` 350）@inner 1467+。布局不同构（单栏 vs 两栏），列为**待重构项**。

> 方法：对每页重复 §2 扫描（B站 + 本地同法），先对比断点表，**不同构先对齐断点**；同构则抽代表宽度验证规则落地。改完跑对应组件测试。

### 5.6 收尾微调（2026-12-02）

| 项 | B站 | 本地原状 | 改动 | 结果 |
|---|---|---|---|---|
| 视频页容器 | `.video-container-v1` 2560（含 padding） | 2580（`box-sizing:content-box` 2560+20） | max-width 2540→2560 + `box-sizing:border-box` | **2560 ✅**（同左栏 1212） |
| 动态卡垂直间距 | 8px（`.bili-dyn-item` y 差 264 − 高 256） | 16px（`.dynamic-list` gap） | gap 16→8 | **8px ✅** |
| 动态页统计项宽 | 40px（间距 96） | 无宽 26（间距 103） | `.stat-item` 加 `width:40px` | **间距 96 ✅**（x226/322/418） |
| 操作栏 iconfont | 新版 13/14px（=文字大小） | 26px | **不改** | B站 已改版小图标；本地 26px 是老 B站 风格，属**风格差异**（同空间页问题） |
| 大会员入口 | 未登录态无 | 未登录态显示 | `.vip-wrap` 加 `v-if="isLogin"` | 未登录隐藏 ✅ |
| 登录圆 | 36×36 | 38×38 | `.default-login` 38→36 | **36 ✅** |

> 测试：components 全量 **145 passed**（0 fail）。

### 5.7 空间页重构（2026-12-02，对齐 B站 现代两栏）

**B站 实测断点（inner 口径）**：

| 元素 | 断点 | 实测 |
|---|---|---|
| `.space-header` | 全宽 | min(inner−19, **2560** 封顶 @2750)；2000→1981、2500→2481 |
| 头图区内容 `.upinfo__main` | x | 60（<1576）/ 140（≥1576） |
| `.content`（左栏） | 宽度 | 1500→1085@x60；1625-1750→inner−575@x140；1875-2187→inner−635@x140；2375+→**1644** 封顶，x=inner/2−1000 |
| 右栏 `.aside` | 固定 | **300**、x=content 右缘+36（gap） |
| 投稿卡 `.home-item` | 固定 | 封面 **316×178**、**5 列** gap16（content 1644 = 5×316+4×16） |
| 置顶视频卡 | 固定 | **524×295**（大卡，封面+下方标题/播放量） |

**注意**：B站 空间页是**两栏**（左 content + 右栏 350 个人资料/公告/创作中心），**非单栏**。头图区 `.upinfo__main` 只有头像/昵称/等级/勋章，**无统计**——统计（关注/粉丝/获赞/播放）在 tab 导航右侧。个人资料卡（UID/签名/等级/标签）在**右栏**（非头图区）。

**本地重构**（`pages/space/[uid].vue` + `[uid]/index.vue`）：
- `.h > .wrapper` 全宽 min(inner−19, 2560)；`.h-info` x60/x140
- `.s-space .wrapper` = content + 336（左栏 + 右栏 300 + gap 36），4 断点；@2376+ 用 `calc(50% − 990px)` 补偿滚动条 19（= B站 inner/2−1000）
- `.col-1` 透明无边框（B站 content 无白卡容器）、`width: calc(100% − 336px)` border-box
- 投稿卡 `.small-item` 316 / `.cover` 316×178 / 5 列 gap16（原 160×100 / 4n 列 → 5n 列）
- 置顶 `.pinned-cover` 524×295 竖排（原 160×90 横排）
- `.section` 去分隔线
- 右栏 `.col-2` 300（原 350）+ 占位卡（认证 h85 / 创作中心 列表式 h148 / 公告 大空态 h217，**文案不含 bilibili**）

**验证（同 inner 对比 B站）**：2000→col-1 1365@x140 + col-2 300@x1550（B站 aside 300）；2500→1644@x250 + 300@x1930；投稿卡 x=content x=250/563/875、316×178 5 列 ✅。

**右栏占位卡（模仿 B站，✅ 完成）**：认证卡（点此申请本站认证！）h85、创作中心（视频投稿/投稿管理 列表式）h148、公告（这里什么都没有 大空态）h217——B站 85/173/232，近似；**文案不含 bilibili**（用"本站认证"）。

**子页 tab 对齐（✅ 完成）**：
- **视频 tab**（video.vue）：`.col-full` 单栏 1644（width calc(100%−336px)）+ sidenav 240 + 网格卡 274×154 **4 列**（B站 `.upload-sidenav` 240、卡 274）
- **收藏夹 tab**（favlist.vue）：单栏 1644 + `.fav-sidenav` 269 + `.fav-main` calc(100%−285px)（B站 `.favlist-aside` 269、视频区 1359）
- **合集/动态 tab**（collections/dynamic.vue）：单栏 1644；**专栏 tab**（article.vue）：图文 col-full main-content 1388 撑满

## 6. 工具与数据留存
- 扫描脚本：`/tmp/scan-bili.py`（B站 断点扫描）、`/tmp/scan2.py`（首页字号阶梯）
- B站基准：已登录 Edge CDP 9229（`/tmp/bili-edge-profile`）
- 本地验证：Playwright MCP Chromium（登录态，dpr=0.75）
- 改动文件：`web/user/app/components/site/headerBar/HeaderBar.vue`
