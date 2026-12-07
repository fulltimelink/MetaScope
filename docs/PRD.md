# MetaScope 产品设计文档 (PRD)

> **版本**：v1.0-draft  
> **状态**：待评审  
> **技术栈**：Go + MyGo Native UI (`github.com/egoist/mygo` / `mygo/ui`)  
> **目标平台**：Windows / macOS / Linux（跨平台单文件桌面应用）

---

## 1. 产品概述

### 1.1 背景与痛点
在日常摄影后期、影视剪辑、AIGC 创作以及日常社交分享中，用户经常需要查看或处理图片和视频的元数据（Metadata）。现有工具普遍存在以下痛点：
- **命令行门槛高**：`ExifTool`、`MediaInfo CLI`、`FFprobe` 功能强大但缺乏直观的视觉反馈、搜索筛选与批量对比体验。
- **桌面工具笨重或老旧**：基于 Electron 的工具启动慢、内存占用高；传统原生工具界面陈旧，且不支持现代 AIGC（Stable Diffusion / ComfyUI / Midjourney）参数解析。
- **隐私泄露风险**：手机照片与视频普遍携带精确 GPS 经纬度、设备序列号与拍摄时间，用户缺乏“一键体检 + 安全脱敏导出（同时不破坏色彩配置与画面方向）”的轻量工具。
- **在线工具不安全**：将未公开的原图、RAW 或私人视频上传至网页端工具存在严重的隐私与版权隐患。

### 1.2 产品定位
**MetaScope** 是一款基于 **MyGo Native UI（纯 Go、零 CGO、GPU 硬件加速）** 打造的轻量级、全离线跨平台桌面应用，专注于**图片与视频元数据的极速检视、AI 生图参数解析、隐私脱敏编辑、多文件对比与批量治理**。

### 1.3 核心价值主张
1. **极速轻量**：纯 Go 编译（`CGO_ENABLED=0`），无 WebView/Electron 运行时负担，毫秒级冷启动，低内存占用。
2. **开箱即用 + 专业扩展**：内置纯 Go 解析引擎满足 90% 日常格式；可选联动本地 `ExifTool` / `FFprobe` 解锁相机 RAW、MakerNotes 与专业影视编码深度信息。
3. **传统媒体 + AIGC 全覆盖**：同时服务传统摄影（EXIF/IPTC/XMP/ICC）、视频制作（容器/音视频轨/HDR/色彩空间）与 AIGC 创作者（SD WebUI / ComfyUI / NovelAI / Midjourney）。
4. **隐私安全优先**：100% 本地离线运行，元数据清理默认采用**非破坏性副本导出**，避免误操作损毁原文件。

### 1.4 目标用户画像
| 用户群体 | 核心场景 | 高频关注点 |
| :--- | :--- | :--- |
| **摄影师 / 后期修图师** | 复盘拍摄参数、核对镜头与色彩配置、交付前写入版权或清理隐私 | 快门/光圈/ISO/焦段、相机镜头型号、ICC Profile、IPTC 版权、RAW 支持 |
| **影视剪辑 / 音视频工程师** | 排查素材编码兼容性、帧率/色深/色彩空间不一致问题 | 容器格式、Video/Audio Codec、Bitrate、FPS、HDR/Transfer、双文件 Diff |
| **AIGC 创作者** | 查看或复用他人/历史作品的提示词、模型、采样器与 ComfyUI 工作流 | Positive/Negative Prompt、Seed/CFG/Steps、LoRA、一键复制与导出 Workflow JSON |
| **注重隐私的普通/专业用户** | 发图/发视频前检查是否泄露家庭住址 GPS、清理敏感标签 | 隐私风险高亮提示、一键去 GPS/设备信息、批量文件夹清理 |

---

## 2. 技术选型与架构设计

### 2.1 为什么选择 MyGo Native UI
MetaScope 采用 MyGo 的 **Native UI 模式（`github.com/egoist/mygo/ui`）**：
- **GPU 直接渲染**：在 macOS (Metal)、Windows (Direct3D 11)、Linux (OpenGL) 上直接绘制界面，无浏览器内核开销。
- **声明式/即时模式 UI**：视图为应用状态的纯函数（`func(c *ui.Context)`），天然契合高频搜索过滤、状态切换与实时 Diff 刷新。
- **零 CGO 与单文件分发**：构建与交叉编译简单，产物体积小（数 MB 级）。
- **完备的原生桌面能力**：内置文件拖拽（`DroppedFiles` / `FileDragOver`）、原生系统对话框（`mygo.Dialog`）、系统菜单、剪贴板、全局快捷键与深浅色主题跟随。

### 2.2 双层元数据解析引擎架构
为兼顾“零依赖开箱即用”与“全格式专业覆盖”，采用 **L1 + L2 双层混合引擎架构**：

```mermaid
flowchart TD
    UI["MyGo Native UI (GPU 渲染视图层)"] --> AppState["应用状态与任务调度器 (Worker Pool)"]
    AppState --> Router["解析引擎路由层 (Engine Router)"]

    Router --> L1["L1 内置纯 Go 引擎 (默认启用)"]
    Router --> L2["L2 外部增强引擎 (按需自动探测/手动配置)"]

    subgraph L1_Details["L1 纯 Go 零依赖解析"]
        ImgGo["图片解析: JPEG / PNG / WebP / GIF / TIFF / HEIC基础"]
        VidGo["视频容器解析: MP4 / MOV / M4V / MKV / WebM"]
        AIGo["AI 参数解析器: SD WebUI / ComfyUI / NovelAI / MJ"]
        CleanGo["无损脱敏写入: JPEG 段过滤 / PNG Chunk 过滤"]
    end

    subgraph L2_Details["L2 专业外部工具增强"]
        ExifTool["ExifTool CLI (RAW / MakerNotes / 全格式读写)"]
        FFprobe["FFprobe CLI (深度音视频流 / 编码 / HDR / 封面抽帧)"]
    end

    L1 --> L1_Details
    L2 --> L2_Details

    L1_Details --> Normalizer["统一元数据模型标准化 (MediaMetadata)"]
    L2_Details --> Normalizer
    Normalizer --> Privacy["隐私风险扫描器 & Diff 比较器 & 导出器"]
    Privacy --> UI
```

#### 引擎调度规则
1. **默认模式（Auto）**：所有文件优先经过 L1 纯 Go 引擎极速解析（通常 < 20ms）并立即渲染首屏；若检测到系统存在 L2 引擎且文件为 RAW、复杂视频或用户开启了“深度解析”，则异步补充 L2 详细字段并平滑合并到视图中。
2. **纯离线零依赖模式（Built-in Only）**：用户未安装 ExifTool/FFprobe 时，所有核心功能（主流图片/视频查看、AI 参数解析、常见格式脱敏、对比与批量导出）均可正常运行，仅对不支持写入或深度解析的冷门格式给出明确引导提示。

---

## 3. 信息架构与界面设计

### 3.1 界面总体布局（单文件检视模式）
充分利用 `mygo/ui` 的 `Column` / `Row` / `Scroll` 布局能力，采用经典的 **三段式工作台** 设计：

```text
+--------------------------------------------------------------------------------------+
| [MetaScope]  [打开文件] [打开文件夹]  |  (● 检视) (对比) (批量)  | [引擎: Go+ExifTool] [⚙] |
+-------------------------+------------------------------------------------------------+
|  文件列表 (12)    [清空]  |  IMG_2026_0815.jpg   4032×3024 · 4.2 MB · JPEG   [脱敏导出] |
| +---------------------+ | +--------------------------------------------------------+ |
| |                     | | | [概览]  [全部字段]  [AI参数]  [隐私与编辑]  [原始JSON]    | |
| |    媒体预览缩略图     | | +--------------------------------------------------------+ |
| |   (支持缩放/旋转)    | | | 🔍 搜索标签名或值...           [分组: 全部 ▾] [原始值 □] | |
| |                     | | +--------------------------------------------------------+ |
| +---------------------+ | | ⚠ 隐私提示: 检测到 GPS 精确坐标 (31.2304° N, 121.4737° E) | |
| | 📷 Sony A7M4 · 35mm | | |    [在外部地图中查看 ↗]  [一键脱敏导出]                    | |
| | ⏱ 1/250s · f/1.8    | | +--------------------------------------------------------+ |
| +---------------------+ | | ▼ EXIF - 相机与拍摄参数 (18)                             | |
| | > IMG_2026_0815.jpg | | |   Make                  Sony                           | |
| |   clip_01.mp4 [VID] | | |   Model                 ILCE-7M4                       | |
| |   gen_04.png  [AI]  | | |   ExposureTime          1/250 s (0.004)          [复制] | |
| |   shot_09.dng [RAW] | | |   FNumber               f/1.8                          | |
| |                     | | |   ISO                   100                            | |
| |   [拖拽文件到此处]    | | | ▼ GPS - 地理位置 (5)                                   | |
| +---------------------+ | |   GPSLatitude           31.230412° N                   | |
+-------------------------+------------------------------------------------------------+
| 状态: 就绪 · 解析耗时 14ms (L1) · 共 86 项字段                       [导出 JSON/CSV]    |
+--------------------------------------------------------------------------------------+
```

### 3.2 核心视图与导航结构

1. **顶部工具栏（Top Bar）**
   - 文件操作：打开文件（支持多选）、打开文件夹（递归扫描）。
   - 三大主模式切换：
     - **检视模式（Inspect）**：单文件深度查看、AI 参数阅读、隐私清理与单文件编辑。
     - **对比模式（Compare / Diff）**：选择 2~4 个文件并排比对元数据差异。
     - **批量模式（Batch）**：以表格形式总览文件夹内所有媒体文件，支持条件筛选、批量脱敏与批量导出。
   - 右侧状态区：当前引擎状态标识（点击可快速配置 ExifTool / FFprobe 路径）、主题/设置弹窗（`ui.Modal`）。

2. **左侧边栏（Media Sidebar）**
   - **拖拽投放区**：全局支持文件/文件夹拖入；`FileDragOver()` 触发时显示高亮虚线框与提示文案。
   - **媒体预览卡片**：
     - 图片：自动按 EXIF `Orientation` 纠正显示方向，支持点击弹窗查看大图、缩放与查看色彩直方图（V1.2）。
     - 视频：显示提取的首帧/封面缩略图、时长角标与“使用系统播放器打开”按钮（避免在 Native UI 中引入沉重的完整视频解码播放引擎）。
   - **核心摘要角标**：自动提炼 3~4 项最关键属性（摄影三要素 / 视频分辨率+FPS+编码 / AI 模型名）。
   - **文件队列**：显示已加载文件列表，并附带类型角标（`IMG` / `VID` / `RAW` / `AI`）与隐私警告小红点（含 GPS 时提示）。

3. **右侧工作区（Inspect Tabs）**
   - **概览（Overview）**：卡片化呈现核心基础信息、拍摄/编码摘要、隐私体检报告（GPS/设备序列号/作者信息）。若存在 GPS，提供“在系统默认浏览器中打开地图（OpenStreetMap / Google Maps / 高德）”快捷链接，无需内嵌 WebView 地图。
   - **全部字段（All Tags）**：按标准分组（File / EXIF / Camera & Lens / GPS / IPTC / XMP / ICC Profile / Video Stream / Audio Stream / Subtitle / Container）展示，支持实时模糊搜索、分组筛选、空值隐藏、原始值/格式化值切换，点击任意行一键复制值或 `Key: Value`。
   - **AI 参数（AI Generation）**：仅当检测到 AI 生图元数据时高亮提示（未检测到时显示空状态说明）。结构化展示 Positive Prompt、Negative Prompt、核心采样参数卡片、LoRA/Embedding 标签以及 ComfyUI 节点摘要与完整 Workflow JSON 导出。
   - **隐私与编辑（Privacy & Edit）**：集中列出敏感字段清单，提供一键脱敏预设与常用字段编辑表单。
   - **原始数据（Raw）**：以结构化 JSON 树/文本形式展示当前文件的完整解析结果，便于开发者调试或一键复制。

### 3.3 对比模式（Diff View）布局示意
```text
+--------------------------------------------------------------------------------------+
| 对比文件: [A: photo_orig.jpg ▾]   VS   [B: photo_exported.jpg ▾]   [+ 添加文件]       |
| 过滤: [✓ 仅显示差异]  [□ 忽略文件基础属性(路径/大小)]   差异统计: 12 处不同 · 5 处缺失  |
+------------------------------+---------------------------+---------------------------+
| 字段名 (Group / Tag)          | A: photo_orig.jpg         | B: photo_exported.jpg     |
+------------------------------+---------------------------+---------------------------+
| EXIF / Software              | Adobe Lightroom 13.2      | Adobe Photoshop 25.0  [≠] |
| GPS / GPSLatitude            | 31.2304° N                | (缺失)                [-] |
| GPS / GPSLongitude           | 121.4737° E               | (缺失)                [-] |
| ICC / ProfileDescription     | Display P3                | sRGB IEC61966-2.1     [≠] |
+------------------------------+---------------------------+---------------------------+
```

### 3.4 交互与快捷键设计
- **主题自适应**：默认跟随系统深色/浅色模式，支持在设置中手动切换。
- **拖拽无感切换**：窗口任意区域支持拖入；拖入单文件立即打开并聚焦，拖入多文件或文件夹自动进入列表或提示切换至批量模式。
- **高频快捷键**：
  - `Ctrl/Cmd + O`：打开文件
  - `Ctrl/Cmd + Shift + O`：打开文件夹
  - `Ctrl/Cmd + F`：聚焦元数据搜索框
  - `Ctrl/Cmd + C`：复制当前选中字段值
  - `↑ / ↓`：在左侧文件队列中快速切换上一个/下一个文件
  - `Ctrl/Cmd + 1/2/3`：切换 检视 / 对比 / 批量 模式
  - `Esc`：关闭弹窗或清空搜索词

---

## 4. 核心功能需求详述

### M1：文件接入与媒体预览

| 编号 | 功能点 | 优先级 | 详细说明 |
| :--- | :--- | :---: | :--- |
| FR-101 | 多途径文件导入 | P0 | 支持原生文件选择框（多选）、文件夹选择框、拖拽文件/文件夹至窗口、命令行传参启动（`metascope <path>`）。 |
| FR-102 | 图片缩略图与方向校正 | P0 | 异步生成缩略图并缓存，自动读取 EXIF `Orientation` 标签旋转/翻转预览图；支持点击放大预览。 |
| FR-103 | 视频封面与外部播放 | P1 | L1 读取容器内嵌封面（如 MP4 `covr` atom）；若无且 L2 FFprobe/FFmpeg 可用则抽取首帧缩略图；提供“使用系统默认播放器打开”按钮。 |
| FR-104 | 剪贴板图片导入 | P2 | 支持 `Ctrl/Cmd + V` 粘贴剪贴板中的图片文件或路径直接解析。 |

### M2：多引擎元数据解析与检索

| 编号 | 功能点 | 优先级 | 详细说明 |
| :--- | :--- | :---: | :--- |
| FR-201 | 主流图片格式解析 (L1) | P0 | 纯 Go 支持 JPEG、PNG、WebP、GIF、TIFF、BMP、HEIC/AVIF 基础容器；提取 EXIF、IPTC、XMP、ICC Profile、PNG Text Chunks（tEXt/zTXt/iTXt）。 |
| FR-202 | 主流视频容器解析 (L1) | P0 | 纯 Go 解析 MP4/MOV/M4V（ISO BMFF boxes：`moov`/`mvhd`/`trak`/`udta`/`meta`）及 MKV/WebM（EBML），提取时长、分辨率、编码格式、帧率、音轨数、创建时间、拍摄设备（Apple QuickTime metadata 等）。 |
| FR-203 | 专业格式深度增强 (L2) | P1 | 通过可选配置的 `ExifTool` 与 `FFprobe` 扩展支持：相机 RAW（DNG/CR2/CR3/NEF/ARW/ORF/RAF）、厂商私有 MakerNotes、视频精准码率/色深/色彩空间（BT.709/BT.2020/PQ/HLG）/字幕轨/章节信息。 |
| FR-204 | 实时搜索与分组过滤 | P0 | 支持按字段名（英文/中文别名）、字段值、分组名毫秒级过滤；支持切换“人类可读值（如 `1/250 s`）”与“原始值（如 `0.004`）”。 |
| FR-205 | 隐私风险自动体检 | P0 | 解析完成后自动扫描高敏字段（GPS 坐标、相机序列号/机身号、创作者姓名/邮箱、本地文件路径、软件编辑历史），在概览页与文件列表中高亮提示风险等级。 |

#### 格式支持矩阵规划
| 类别 | L1 纯 Go 内置引擎（默认） | L2 外部工具增强（ExifTool / FFprobe） |
| :--- | :--- | :--- |
| **常见图片** | JPEG, PNG, WebP, GIF, TIFF, BMP | 同左 + 更全的厂商 MakerNotes 与 XMP 扩展 |
| **现代/RAW 图片** | HEIC/AVIF（基础盒信息与 EXIF） | DNG, CR2, CR3, NEF, ARW, RAF, ORF, RW2, PSD |
| **视频容器** | MP4, MOV, M4V, MKV, WebM | AVI, FLV, TS, MXF, ProRes, 精准流参数与 HDR 元数据 |
| **元数据写回** | JPEG / PNG 脱敏与基础标签写入 | 全格式安全脱敏与字段编辑（经 ExifTool） |

### M3：AI 生图参数深度解析

| 编号 | 功能点 | 优先级 | 详细说明 |
| :--- | :--- | :---: | :--- |
| FR-301 | 多平台自动识别 | P0 | 自动识别并解析以下主流 AIGC 工具写入的元数据：<br>1. **SD WebUI / Forge**：PNG `parameters` chunk、JPEG/WebP EXIF `UserComment`<br>2. **ComfyUI**：PNG `prompt` 与 `workflow` JSON chunks<br>3. **NovelAI**：PNG `Software` / `Description` / `Comment` JSON（含隐写 alpha 通道提示规划）<br>4. **Midjourney / Niji / InvokeAI**：PNG/XMP `Description` 与 `invokeai_metadata` |
| FR-302 | 结构化参数卡片 | P0 | 自动拆解并高亮展示：Positive Prompt、Negative Prompt、Model/Checkpoint、Seed、Steps、Sampler、Scheduler、CFG Scale、Size、LoRA 权重列表。 |
| FR-303 | ComfyUI 工作流检视与导出 | P1 | 提取 ComfyUI 节点摘要（加载的模型、采样器节点、提示词节点），支持一键导出标准 `.json` 工作流文件以直接拖入 ComfyUI 复用。 |
| FR-304 | 一键复制 Prompt | P0 | 提供“复制正向提示词”、“复制负向提示词”、“复制完整生成参数”快捷按钮。 |

### M4：隐私脱敏与安全元数据编辑

| 编号 | 功能点 | 优先级 | 详细说明 |
| :--- | :--- | :---: | :--- |
| FR-401 | 非破坏性默认安全策略 | P0 | 所有脱敏与编辑操作**默认导出新副本**（如 `photo_clean.jpg` 或输出到指定目录）；覆盖原文件需用户显式勾选确认，并提供“保留 `.bak` 备份”选项。 |
| FR-402 | 场景化脱敏预设 | P0 | 内置三种一键预设：<br>- **仅清除位置隐私**：仅移除 GPS 相关全部标签<br>- **社交分享模式（推荐）**：移除 GPS、设备序列号、作者/本地路径、拍摄软件历史、AI 提示词，**保留色彩配置（ICC Profile）与画面方向（Orientation）**防止发图偏色或倒置<br>- **极限净化模式**：清除全部非像素必需元数据块（可选保留 ICC） |
| FR-403 | 常用字段编辑 | P1 | 允许用户编辑高频标准字段：标题（Title）、描述（Description）、作者（Artist/Creator）、版权（Copyright）、关键词/标签（Keywords）、拍摄时间（DateTimeOriginal，支持时区偏移修正）。 |
| FR-404 | 变更预览与写入校验 | P1 | 执行写入前展示“将删除/修改的字段清单”；写入完成后自动重新解析目标文件验证清理结果。 |

### M5：多文件元数据对比 (Diff)

| 编号 | 功能点 | 优先级 | 详细说明 |
| :--- | :--- | :---: | :--- |
| FR-501 | 多文件并排对比 | P1 | 支持从文件队列选取 2~4 个文件进入对比视图，按 `Group + TagKey` 自动对齐字段。 |
| FR-502 | 差异分类与高亮 | P1 | 用清晰语义色区分：值不同（Modified）、仅基准文件存在（Removed）、仅对比文件存在（Added）、完全一致（Unchanged）。 |
| FR-503 | 对比过滤与导出 | P1 | 支持“仅看差异”、“忽略文件名/路径/修改时间等文件系统属性”；支持将 Diff 结果导出为 JSON 或 Markdown 对比报告。 |

### M6：批量扫描与报表导出

| 编号 | 功能点 | 优先级 | 详细说明 |
| :--- | :--- | :---: | :--- |
| FR-601 | 异步目录并发扫描 | P1 | 支持递归扫描文件夹，基于 Go Worker Pool 并发解析，实时反馈进度条（已扫描/总数/耗时），支持随时中断取消，不阻塞 UI 渲染线程。 |
| FR-602 | 批量条件筛选 | P1 | 支持按媒体类型（图片/视频/RAW）、是否含 GPS 隐私风险、是否含 AI 参数、相机型号、编码格式等条件快速筛选表格。 |
| FR-603 | 批量隐私脱敏 | P1 | 对勾选或筛选后的文件一键应用脱敏预设，输出至目标目录（支持保持原有子目录结构），并生成成功/跳过/失败汇总报告。 |
| FR-604 | 多格式报表导出 | P1 | 支持单文件或批量导出元数据为 **JSON**（结构化完整数据）、**CSV**（扁平化核心列，便于 Excel 分析）或 **Markdown** 摘要报告。 |

---

## 5. 核心数据结构设计（Go 领域模型草案）

为确保 L1 纯 Go 引擎与 L2 外部引擎的输出一致，定义统一领域模型：

```go
package model

import "time"

type MediaType string

const (
    MediaTypeImage MediaType = "image"
    MediaTypeVideo MediaType = "video"
    MediaTypeRAW   MediaType = "raw"
)

type PrivacySeverity string

const (
    SeverityLow    PrivacySeverity = "low"
    SeverityMedium PrivacySeverity = "medium"
    SeverityHigh   PrivacySeverity = "high" // 如精确 GPS 坐标
)

type MediaMetadata struct {
    FilePath      string            `json:"file_path"`
    FileName      string            `json:"file_name"`
    FileSize      int64             `json:"file_size"`
    MediaType     MediaType         `json:"media_type"`
    Format        string            `json:"format"`        // JPEG, PNG, MP4, MKV...
    EngineSource  string            `json:"engine_source"` // "builtin", "exiftool", "ffprobe", "hybrid"
    ParseDuration time.Duration     `json:"parse_duration"`

    Summary       MediaSummary      `json:"summary"`
    Groups        []MetadataGroup   `json:"groups"`
    AI            *AIMetadata       `json:"ai,omitempty"`
    Privacy       PrivacyReport     `json:"privacy"`
}

type MediaSummary struct {
    Width         int     `json:"width"`
    Height        int     `json:"height"`
    Orientation   int     `json:"orientation,omitempty"`
    DurationSec   float64 `json:"duration_sec,omitempty"`   // 视频时长
    FPS           float64 `json:"fps,omitempty"`            // 视频帧率
    VideoCodec    string  `json:"video_codec,omitempty"`    // H.264 / HEVC / AV1
    AudioCodec    string  `json:"audio_codec,omitempty"`    // AAC / Opus / PCM
    CameraModel   string  `json:"camera_model,omitempty"`
    LensModel     string  `json:"lens_model,omitempty"`
    ExposureInfo  string  `json:"exposure_info,omitempty"`  // "1/250s · f/1.8 · ISO 100"
    TakenAt       string  `json:"taken_at,omitempty"`
    HasGPS        bool    `json:"has_gps"`
    Latitude      float64 `json:"latitude,omitempty"`
    Longitude     float64 `json:"longitude,omitempty"`
}

type MetadataGroup struct {
    ID      string          `json:"id"`      // "exif", "gps", "xmp", "video_stream_0"...
    Name    string          `json:"name"`    // 展示名称
    Entries []MetadataEntry `json:"entries"`
}

type MetadataEntry struct {
    Key          string `json:"key"`           // 标准字段键名
    Label        string `json:"label"`         // 本地化可读名称
    Value        string `json:"value"`         // 格式化后的可读值
    RawValue     string `json:"raw_value"`     // 原始值
    Editable     bool   `json:"editable"`
    PrivacyRisk  bool   `json:"privacy_risk"`
}

type AIMetadata struct {
    Source         string            `json:"source"` // "sd-webui", "comfyui", "novelai", "midjourney"
    PositivePrompt string            `json:"positive_prompt"`
    NegativePrompt string            `json:"negative_prompt"`
    Model          string            `json:"model,omitempty"`
    Seed           string            `json:"seed,omitempty"`
    Steps          string            `json:"steps,omitempty"`
    Sampler        string            `json:"sampler,omitempty"`
    CFGScale       string            `json:"cfg_scale,omitempty"`
    ExtraParams    map[string]string `json:"extra_params,omitempty"`
    RawWorkflow    string            `json:"raw_workflow,omitempty"` // ComfyUI JSON
}

type PrivacyReport struct {
    HasRisk  bool           `json:"has_risk"`
    Findings []PrivacyFinding `json:"findings"`
}

type PrivacyFinding struct {
    Group    string          `json:"group"`
    Key      string          `json:"key"`
    Label    string          `json:"label"`
    Value    string          `json:"value"`
    Severity PrivacySeverity `json:"severity"`
}
```

---

## 6. 非功能性需求

### 6.1 性能指标
| 指标项 | 目标值 | 说明 |
| :--- | :--- | :--- |
| 应用冷启动时间 | < 300ms | 从双击图标到主窗口完成首帧 GPU 渲染 |
| 空闲内存占用 | < 40MB | 未加载大文件时的常驻内存 |
| 单张图片解析（L1） | < 20ms | 常规 JPEG/PNG/WebP 文件 |
| 单条视频头解析（L1） | < 50ms | 基于文件流按需 Seek，禁止将 GB 级视频全量读入内存 |
| 批量目录扫描 | ≥ 500 文件/秒（L1） | 并发 Worker Pool，UI 保持 60 FPS 响应 |

### 6.2 安全性与可靠性
- **100% 离线隐私**：应用不发起任何遥测、统计或未经授权的网络请求；仅在用户主动点击“在地图中查看”或“检查更新”时调用系统浏览器/更新接口。
- **防命令注入**：调用 L2 `ExifTool` / `FFprobe` 时严格使用 `exec.Command` 参数数组传参，禁止经由 Shell 拼接执行；对用户自定义可执行文件路径做存在性与版本签名校验。
- **防畸形文件崩溃**：对元数据块大小、递归深度与解析超时设置上限，防止损坏的或恶意的图片/视频导致 OOM 或死循环。
- **原子化写入**：文件写回时先写入同目录临时文件，校验通过后再原子替换目标文件，防止中途崩溃造成原文件损坏。

### 6.3 跨平台与本地化
- **平台支持**：Windows 10/11 (x64/ARM64)、macOS 13+ (Apple Silicon/Intel)、Linux (X11/Wayland)。
- **语言支持**：界面默认简体中文，架构预留 i18n 键值表以支持英文切换；元数据标签保留标准英文原名并提供中文辅助说明。

---

## 7. 版本规划与里程碑 (Roadmap)

### Phase 1：V1.0 (MVP) — 核心检视与 AI/隐私闭环
- 搭建 MyGo Native UI 基础工程与三段式主界面、深浅色主题自适应。
- 实现文件拖拽、原生对话框打开、图片缩略图预览（含 Orientation 校正）与文件队列。
- 完成 **L1 纯 Go 解析引擎**（JPEG/PNG/WebP/GIF/TIFF + MP4/MOV/MKV 基础容器流信息）。
- 完成元数据分组展示、实时搜索过滤、原始值切换与一键复制。
- 完成 **AI 生图参数解析器**（SD WebUI / ComfyUI / NovelAI）与一键复制 Prompt / 导出 Workflow JSON。
- 完成 **隐私风险体检** 与 JPEG/PNG 纯 Go 非破坏性一键脱敏导出（保留 ICC 与 Orientation）。

### Phase 2：V1.1 — 专业增强与编辑能力
- 接入 **L2 可选外部引擎**（自动探测与配置 `ExifTool` / `FFprobe`），解锁相机 RAW、MakerNotes、专业视频流详情与视频封面抽帧。
- 实现常用元数据字段编辑（标题、作者、版权、关键词、拍摄时间）与安全写回校验。
- 支持单文件导出 JSON / CSV / Markdown 报告。

### Phase 3：V1.2 — 对比与批量治理
- 实现多文件元数据 **Diff 对比视图**（支持 2~4 文件并排差异高亮与导出）。
- 实现 **批量扫描工作台**（递归目录并发扫描、按 GPS/AI/格式筛选、批量脱敏导出、批量报表导出）。

### Phase 4：V1.3+ — 桌面深度集成
- 命令行参数与系统文件关联、系统右键菜单“用 MetaScope 查看”集成。
- 自定义脱敏规则预设、字段收藏夹（置顶关注字段）。
- 基于 MyGo 内置能力接入可选自动更新与跨平台安装包分发（Windows MSI/NSIS、macOS DMG、Linux AppImage）。

---

## 8. 风险评估与待确认事项

| 风险/待确认项 | 影响 | 应对策略 |
| :--- | :--- | :--- |
| **MyGo Native UI 复杂控件能力** | 批量模式下的万级行表格虚拟滚动、长文本局部划选复制、中文 IME 输入体验需实测验证 | 在 V1.0 架构验证阶段优先编写原型验证中文渲染/输入、大列表滚动性能与剪贴板交互；必要时采用分页或自定义虚拟列表绘制。 |
| **纯 Go 视频与 RAW 写回局限** | 纯 Go 实现 MP4/MOV/HEIC/RAW 元数据无损写回复杂度极高且易破坏文件结构 | V1.0 仅开放 JPEG/PNG 纯 Go 脱敏；其余格式的脱敏与编辑统一委托 L2 `ExifTool` 执行，并在 UI 清晰提示依赖状态。 |
| **视频预览体验** | Native UI 不适合内置完整音视频解码播放器 | 采用“封面帧/关键帧预览 + 完整音视频流技术参数展示 + 一键调用系统默认播放器”的轻量方案，保持应用体积极简。 |
| **开源许可与合规** | 若未来考虑捆绑 ExifTool/FFprobe 分发需注意许可证（Artistic/GPL/LGPL） | 默认不捆绑外部二进制，采用“自动检测系统已安装工具 + 提供官方文档引导用户自行安装/指定路径”的方式保持主程序 MIT/Apache 许可纯净。 |
