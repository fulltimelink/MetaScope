# MetaScope 技术架构与目录设计文档

> **版本**：v1.0-draft  
> **关联文档**：[PRD.md](file:///D:/code/go/MetaScope/docs/PRD.md)  
> **技术栈**：Go 1.23+ · MyGo Native UI (`github.com/egoist/mygo`) · `CGO_ENABLED=0`

---

## 1. 架构设计目标与核心原则

1. **零 CGO 与单文件分发**：核心代码与所有直接依赖均坚持纯 Go（`CGO_ENABLED=0`），确保 Windows/macOS/Linux 交叉编译顺畅、产物体积轻量、无动态库依赖问题。
2. **UI 与核心引擎彻底解耦**：`internal/core` 与 `internal/model` 严禁依赖任何 `mygo` 或图形包。核心解析、脱敏、Diff、导出能力可独立进行单元测试，也为后续扩展 CLI 子命令预留空间。
3. **异步非阻塞与线程安全重绘**：文件 IO、元数据解析、大图缩略图解码、L2 外部进程调用全部在后台 Goroutine 执行，仅通过 MyGo 的 `win.Update(func() { ... })` 将不可变结果快照回写至 UI 状态并触发 GPU 重绘，避免界面掉帧或数据竞争。
4. **流式按需读取**：音视频与大图解析基于 `io.ReadSeeker` 定向跳转（Seek），严禁将大文件一次性读入内存，确保 GB 级视频可在 50ms 内完成容器头解析。
5. **写入安全与原子性**：所有元数据脱敏/编辑默认输出副本；涉及文件写入统一采用“同目录临时文件 -> 落盘校验 -> 原子重命名”协议。

---

## 2. 总体分层架构

```mermaid
flowchart TB
    subgraph Presentation["表现层 (internal/ui — MyGo Native UI)"]
        RootView["RootWindow (view(c *ui.Context))"]
        Views["视图组件: TopBar / Sidebar / InspectView / DiffView / BatchView / Modals"]
        Theme["Theme & Design Tokens (深浅色语义色板)"]
        RootView --> Views
        Views --> Theme
    end

    subgraph AppLayer["应用协调层 (internal/app)"]
        Store["AppState (UI 状态快照 & 搜索索引)"]
        Dispatcher["TaskDispatcher (Worker Pool & Context 取消)"]
        ThumbCache["ThumbnailCache (LRU 缩略图与方向校正缓存)"]
        ConfigMgr["ConfigManager (用户配置 & 引擎偏好)"]
    end

    subgraph CoreLayer["核心业务与引擎层 (internal/core — 纯 Go 无 UI 依赖)"]
        Router["EngineRouter (L1/L2 路由与结果合并)"]
        L1["L1 Built-in 引擎 (Image / Video / AI)"]
        L2["L2 External 适配器 (ExifTool Stay-Open / FFprobe)"]
        Privacy["PrivacyScanner & Cleaner (脱敏预设 & 安全写回)"]
        DiffEngine["DiffEngine (多文件字段对齐与差异计算)"]
        Exporter["Exporter (JSON / CSV / Markdown)"]
        Router --> L1
        Router --> L2
    end

    subgraph PlatformLayer["基础设施与平台层 (internal/platform)"]
        FS["原子文件写入 / 路径探测"]
        Exec["安全进程执行器 (防注入/超时/隐藏黑窗)"]
        OS["外部浏览器打开地图 / 系统播放器打开视频"]
    end

    Views -- "用户交互事件" --> Dispatcher
    Dispatcher -- "win.Update() 回写快照" --> Store
    Store -- "只读渲染" --> Views
    Dispatcher --> Router
    Dispatcher --> ThumbCache
    Dispatcher --> Privacy
    Dispatcher --> DiffEngine
    Dispatcher --> Exporter
    L2 --> Exec
    Privacy --> FS
    Views --> OS
```

---

## 3. 项目目录结构设计

采用标准 Go 工程布局，按“入口 / 应用编排 / UI 视图 / 纯 Go 核心引擎 / 平台适配”清晰分层：

```text
MetaScope/
├── cmd/
│   └── metascope/
│       └── main.go                  # 程序入口：初始化配置、命令行参数解析、启动 MyGo 应用
├── internal/
│   ├── model/                       # 跨层共享的纯领域数据结构（无外部业务依赖）
│   │   ├── metadata.go              # MediaMetadata, MediaSummary, MetadataGroup, MetadataEntry
│   │   ├── ai.go                    # AIMetadata, ComfySummary, LoRAItem
│   │   ├── privacy.go               # PrivacyReport, PrivacyFinding, CleanPreset, EditPatch
│   │   ├── diff.go                  # DiffResult, DiffRow, DiffStatus
│   │   └── batch.go                 # BatchItem, BatchFilter, BatchProgress
│   │
│   ├── core/                        # 纯 Go 核心业务引擎（严禁导入 mygo）
│   │   ├── engine/
│   │   │   ├── engine.go            # Parser / Writer 接口定义
│   │   │   ├── router.go            # L1 优先 + L2 异步增强路由与字段合并器
│   │   │   └── detect.go            # 基于 Magic Bytes 的文件真实格式嗅探（不轻信后缀名）
│   │   ├── builtin/                 # L1 纯 Go 零依赖解析器
│   │   │   ├── image_parser.go      # JPEG/PNG/WebP/GIF/TIFF/HEIC 基础解析（封装 imagemeta + chunk 扫描）
│   │   │   ├── png_chunks.go        # PNG tEXt / zTXt / iTXt / iCCP / eXIf 精细解析
│   │   │   ├── jpeg_segments.go     # JPEG APP1/APP2/COM 段扫描与提取
│   │   │   ├── mp4_parser.go        # MP4/MOV/M4V ISO BMFF 容器流与 QuickTime 元数据解析
│   │   │   └── mkv_parser.go        # MKV/WebM EBML 流式短电路解析
│   │   ├── external/                # L2 外部专业工具适配器
│   │   │   ├── locator.go           # 自动探测系统 PATH / 常见目录中的 exiftool 与 ffprobe
│   │   │   ├── exiftool.go          # ExifTool -stay_open 常驻进程管理、JSON 解析与安全写回
│   │   │   └── ffprobe.go           # FFprobe 流信息 JSON 解析与封面抽帧调用
│   │   ├── ai/                      # AIGC 生图参数解析器（规则链）
│   │   │   ├── parser.go            # 入口调度器
│   │   │   ├── sd_webui.go          # Automatic1111 / Forge parameters 解析
│   │   │   ├── comfyui.go           # ComfyUI prompt / workflow JSON 节点摘要提取
│   │   │   ├── novelai.go           # NovelAI Comment / Software 解析
│   │   │   └── midjourney.go        # Midjourney / InvokeAI 解析
│   │   ├── privacy/                 # 隐私体检与元数据脱敏/编辑
│   │   │   ├── scanner.go           # 高敏字段规则库（GPS/序列号/路径/历史）与风险分级
│   │   │   ├── cleaner.go           # 脱敏预设调度（L1 纯 Go 优先，复杂格式回落 L2 ExifTool）
│   │   │   ├── jpeg_strip.go        # 纯 Go JPEG 无损段过滤（支持保留 ICC 与 Orientation）
│   │   │   └── png_strip.go         # 纯 Go PNG 无损 Chunk 过滤（支持保留 iCCP/sRGB）
│   │   ├── diff/
│   │   │   └── diff.go              # 多文件字段对齐、差异分类与忽略规则
│   │   └── export/
│   │       ├── json.go              # 结构化 JSON 导出
│   │       ├── csv.go               # 扁平化 CSV 导出（含 UTF-8 BOM 兼容 Excel）
│   │       └── markdown.go          # 单文件摘要与 Diff 对比 Markdown 报告导出
│   │
│   ├── app/                         # 应用状态管理与异步任务协调层
│   │   ├── state.go                 # AppState 主状态、搜索过滤索引缓存
│   │   ├── controller.go            # 业务动作编排（打开文件、触发脱敏、切换模式、批量扫描）
│   │   ├── worker.go                # 并发 Worker Pool 与 Context 生命周期管理
│   │   ├── thumbnail.go             # 缩略图异步解码、EXIF Orientation 校正与 LRU 缓存
│   │   └── config.go                # 本地配置读写（引擎模式、工具路径、主题、脱敏默认预设）
│   │
│   ├── ui/                          # MyGo Native UI 视图层（仅此处依赖 mygo/ui）
│   │   ├── window.go                # 主窗口初始化、全局拖拽、快捷键分发与顶层 view()
│   │   ├── theme.go                 # 深浅色主题 Token（颜色、圆角、间距、字号）
│   │   ├── components/              # 可复用基础 UI 积木
│   │   │   ├── badge.go             # 类型角标（IMG/VID/RAW/AI）与隐私风险标签
│   │   │   ├── keyval_row.go        # 元数据键值对行（含悬停复制、差异着色）
│   │   │   ├── search_bar.go        # 搜索框与分组筛选条
│   │   │   └── drop_overlay.go      # 全局文件拖拽高亮遮罩层
│   │   └── views/                   # 业务功能视图
│   │       ├── topbar.go            # 顶部工具栏与模式切换
│   │       ├── sidebar.go           # 左侧缩略图预览卡片与文件队列
│   │       ├── inspect_overview.go  # 检视-概览页（摘要卡片 + GPS 地图跳转）
│   │       ├── inspect_tags.go      # 检视-全部字段分组表格与搜索
│   │       ├── inspect_ai.go        # 检视-AI 生图参数与工作流面板
│   │       ├── inspect_privacy.go   # 检视-隐私体检、一键脱敏与常用字段编辑
│   │       ├── inspect_raw.go       # 检视-原始 JSON 视图
│   │       ├── diff_view.go         # 多文件元数据 Diff 对比视图
│   │       ├── batch_view.go        # 批量扫描表格、筛选与批量操作视图
│   │       └── settings_modal.go    # 设置弹窗（引擎状态、ExifTool/FFprobe 路径配置）
│   │
│   └── platform/                    # 操作系统差异封装
│       ├── fs_atomic.go             # 原子写回（临时文件 + Sync + Rename）
│       ├── exec_windows.go          # Windows 隐藏子进程黑窗（CREATE_NO_WINDOW）
│       ├── exec_unix.go             # macOS/Linux 子进程执行封装
│       └── open.go                  # 调用系统默认浏览器打开地图 URL / 系统默认应用打开视频
│
├── assets/                          # 内嵌静态资源（go:embed）
│   ├── icons/                       # 应用图标（.ico / .icns / .png）
│   └── fonts/                       # 可选回退字体配置
├── docs/
│   ├── PRD.md                       # 产品设计文档
│   └── ARCHITECTURE.md              # 本文档
├── testdata/                        # 脱敏后的小型测试样本（JPEG/PNG-SD/PNG-Comfy/MP4/MKV）
├── go.mod
├── go.sum
└── Makefile / Taskfile.yml          # 跨平台构建、测试与打包脚本
```

---

## 4. 核心模块详细设计

### 4.1 双层元数据解析调度（Engine Router）

为保证极速首屏体验，单个文件的解析采用 **两阶段异步渲染** 策略：

```mermaid
sequenceDiagram
    participant UI as MyGo UI 线程
    participant Ctrl as App Controller
    participant Router as Engine Router
    participant L1 as L1 纯 Go 引擎
    participant L2 as L2 ExifTool/FFprobe

    UI->>Ctrl: 拖入/打开文件 photo.dng
    Ctrl->>Router: ParseProgressive(ctx, path)
    Router->>L1: Parse(ctx, path)
    L1-->>Router: 返回基础 Metadata (<20ms)
    Router-->>Ctrl: 推送 Stage1 结果
    Ctrl->>UI: win.Update() 立即渲染首屏字段与摘要

    alt 已启用 L2 且存在可用外部工具
        Router->>L2: ParseDeep(ctx, path)
        L2-->>Router: 返回完整 RAW/MakerNotes/视频流字段
        Router->>Router: Merge(L1, L2) 去重补全并重新运行 PrivacyScanner
        Router-->>Ctrl: 推送 Stage2 完整结果
        Ctrl->>UI: win.Update() 平滑刷新字段树（保留当前滚动与搜索态）
    end
```

#### 字段合并策略（`Merge`）
- 以标准化键名 `GroupID + "." + CanonicalKey` 作为唯一标识。
- L1 解析结果负责秒出首屏与 AI 专用块（`AIMetadata`）；L2 结果补充 L1 未覆盖的深度字段，并在同键名冲突时优先保留 L2 更精确的格式化值（如相机厂商私有镜头名 `LensID`、视频 HDR Transfer 信息）。

---

### 4.2 L1 纯 Go 引擎实现要点

1. **格式真实嗅探（`engine/detect.go`）**：
   - 仅读取文件前 512 字节 Magic Bytes（如 JPEG `FF D8 FF`、PNG `89 50 4E 47`、MP4 `ftyp`、MKV `1A 45 DF A3`、RIFF/WebP `RIFF....WEBP`），避免文件扩展名错误导致解析失败。
2. **图片解析（`builtin/image_parser.go`）**：
   - 使用 `bep/imagemeta` 统一提取 EXIF、IPTC、XMP（支持 JPEG/TIFF/PNG/WebP/HEIC/AVIF/DNG）。
   - 额外通过自研轻量流扫描器提取 `imagemeta` 未覆盖的块：PNG 的 `tEXt`/`zTXt`（zlib 解压）/`iTXt`、`iCCP` 色彩配置名，以及 JPEG 的 `COM` 注释段，直接喂给 AI 参数解析器。
3. **视频容器解析（`builtin/mp4_parser.go` & `mkv_parser.go`）**：
   - **MP4/MOV**：基于 `abema/go-mp4` 仅遍历顶层 `ftyp` 与 `moov` 盒，跳过体积最大的 `mdat` 媒体数据盒；提取 `mvhd`（时长、创建时间）、`trak`/`mdia`/`hdlr`/`stsd`（音视频编码、分辨率、采样率）、`udta`/`meta`（QuickTime 拍摄设备与 GPS `©xyz`）。
   - **MKV/WebM**：基于 `remko/go-mkvparse` 事件流，解析完 `Info`、`Tracks`、`Tags` 后立即返回停止信号，跳过 `Cluster` 音视频帧数据。
4. **AI 生图参数解析（`core/ai/`）**：
   - 采用规则链（Chain of Responsibility）按特征优先级匹配：
     1. **ComfyUI**：检测 PNG `prompt` / `workflow` JSON -> 解析节点图，提取 `KSampler`/`CheckpointLoaderSimple`/`CLIPTextEncode` 等核心节点参数并保留完整 JSON 供导出。
     2. **SD WebUI / Forge**：检测 PNG `parameters` 或 EXIF `UserComment` -> 按最后一行 `Steps: ..., Sampler: ..., CFG scale: ..., Seed: ...` 与 `Negative prompt:` 正则拆解，同时提取 `<lora:name:weight>` 标签。
     3. **NovelAI**：检测 `Software == "NovelAI"` 及 `Comment` JSON 字段。
     4. **Midjourney / InvokeAI**：检测 `Description` 中的 `--ar`/`--v`/`Job ID` 模式或 `invokeai_metadata` JSON。

---

### 4.3 L2 外部工具适配器（ExifTool Stay-Open 与 FFprobe）

1. **进程复用优化（关键性能点）**：
   - ExifTool 基于 Perl，单次冷启动耗时约 150~300ms。批量扫描时若每张图 fork 一次进程，性能将不可接受。
   - 因此 `external/exiftool.go` 实现 **Stay-Open 常驻工作进程**：
     - 启动参数：`exiftool -stay_open True -@ -`
     - 通过 `stdin` 写入 `-json -G1 -a -s -coordFormat "%.6f"\n<filepath>\n-execute<reqID>\n`，从 `stdout` 读取至 `{ready<reqID>}` 结束符。
     - 配合互斥锁或小型常驻池（2~4 个实例），可将单文件 L2 解析耗时降至 **5~15ms**。
     - 应用退出时发送 `-stay_open\nFalse\n` 优雅关闭，防止僵尸进程残留。
2. **安全与跨平台细节**：
   - Windows 下通过 `SysProcAttr{HideWindow: true}`（`exec_windows.go`）防止调用子进程时闪烁控制台黑窗。
   - 所有文件路径作为独立参数传递，并做超时控制（单文件默认 5s 超时自动取消）。

---

### 4.4 隐私脱敏与原子安全写回

| 格式类别 | 脱敏/清理执行层 | 实现原理 |
| :--- | :--- | :--- |
| **JPEG** | L1 纯 Go (`jpeg_strip.go`) | 逐段扫描 Marker，直接透传图像熵编码数据（零重编码、画质无损）；按预设过滤 `APP1`(EXIF/XMP)、`APP13`(IPTC)、`COM`，可选保留 `APP2`(ICC Profile) 与重建仅含 `Orientation` 的最小 EXIF 段。 |
| **PNG** | L1 纯 Go (`png_strip.go`) | 校验 8 字节 PNG 签名后逐 Chunk 拷贝；保留关键块（`IHDR`/`PLTE`/`IDAT`/`IEND`/`tRNS`）及可选色彩块（`iCCP`/`sRGB`/`gAMA`/`cHRM`），剔除 `eXIf`/`tEXt`/`zTXt`/`iTXt`/`tIME`。 |
| **WebP / HEIC / RAW / MP4 / MOV / 字段编辑** | L2 ExifTool (`exiftool.go`) | 依据预设/编辑补丁构造精确的 ExifTool 写入参数（如 `-all= --icc_profile:all -Orientation#=...`），写入临时文件后校验。若未安装 L2，UI 弹窗明确提示并引导配置。 |

**原子写入流程（`platform/fs_atomic.go`）**：
1. 默认模式：生成目标副本路径（如 `photo_clean.jpg` 或用户指定输出目录），不触碰原文件。
2. 覆盖模式（需显式确认）：先写入同目录 `.metascope_<rand>.tmp` -> `file.Sync()` -> 关闭句柄 ->（若勾选备份则先将原文件重命名为 `.bak`）-> `os.Rename(tmp, target)`。

---

### 4.5 并发模型、缩略图缓存与 UI 线程安全

MyGo 的 `mygo/ui` 采用每帧执行 `view(c *ui.Context)` 的即时模式渲染。为保证流畅度与零数据竞争：

1. **单写者 UI 状态原则**：
   - `AppState` 的所有字段**仅允许在 UI 线程**（即 `view()` 回调内或 `win.Update(func() { ... })` 闭包内）读写。
   - 后台 Goroutine 只能读取任务启动时传入的值拷贝，运算完成后通过 `win.Update(...)` 原子替换结果指针。
2. **搜索与过滤性能优化**：
   - `view(c *ui.Context)` 在鼠标移动或动画时可能以 60 FPS 执行，**绝不能在每一帧内对上百条字段做全量字符串匹配**。
   - 在 `AppState` 中维护 `filteredGroups []model.MetadataGroup` 缓存与 `filterVersion`（由当前文件 ID + 搜索词 + 分组筛选 + 原始值开关共同决定），仅当输入条件变化或数据更新时重算一次。
3. **批量扫描节流刷新**：
   - 批量扫描 Worker Pool 并发数默认为 `min(runtime.NumCPU(), 8)`。
   - 为避免每解析完 1 个文件就触发一次 `win.Update()` 导致 UI 重绘风暴，使用 100ms 定时批次刷写（Batch Flush）将进度与结果批量提交到 UI。
4. **缩略图 LRU 缓存（`app/thumbnail.go`）**：
   - 异步解码图片并缩放到最大边 512px（preview）或 96px（list thumb），根据 EXIF `Orientation`（1~8）做无损旋转/镜像后转为 `*image.RGBA`。
   - LRU 容量上限默认 64 张（约 30~50MB），超出自动淘汰，防止浏览大型相册时内存泄漏。

---

## 5. 核心第三方依赖选型（纯 Go 零 CGO）

| 依赖模块 | 用途 | 选型理由 |
| :--- | :--- | :--- |
| `github.com/egoist/mygo` | 桌面应用框架与 Native GPU UI | 零 CGO、跨平台 GPU 渲染、原生拖拽/对话框/菜单/主题 |
| `github.com/bep/imagemeta` | L1 图片 EXIF/IPTC/XMP 解析 | Hugo 作者维护，纯 Go、零 CGO、支持 JPEG/PNG/WebP/TIFF/HEIC/AVIF/DNG |
| `github.com/abema/go-mp4` | L1 MP4/MOV/M4V 容器解析 | 纯 Go ISO BMFF 标准实现，支持跳过 `mdat` 极速读取元信息 |
| `github.com/remko/go-mkvparse` | L1 MKV/WebM EBML 流解析 | 纯 Go 事件流解析，支持读完轨道与标签后立即中断 |
| `golang.org/x/image` | WebP / TIFF / BMP 缩略图解码 | Go 官方扩展库，纯 Go 无 CGO |

> **说明**：JPEG/PNG 的无损段/块级隐私脱敏与 AI 生图参数解析均由 `internal/core` 纯 Go 自研实现，代码量可控且对细节（如保留 ICC、提取 ComfyUI JSON）拥有 100% 掌控力。

---

## 6. 配置持久化、测试与构建策略

### 6.1 配置文件路径
基于 `os.UserConfigDir()` 存储 JSON 配置：
- Windows: `%AppData%\MetaScope\config.json`
- macOS: `~/Library/Application Support/MetaScope/config.json`
- Linux: `~/.config/MetaScope/config.json`

配置项包括：`engine_mode`（`auto` / `builtin_only`）、`exiftool_path`、`ffprobe_path`、`theme`（`system` / `light` / `dark`）、`default_clean_preset`、`map_provider`（`osm` / `google` / `amap`）。

### 6.2 测试策略
- **单元测试（`internal/core/...`）**：针对每个解析器、AI 规则链、隐私扫描器、JPEG/PNG 脱敏器与 Diff 算法编写表驱动测试（Table-Driven Tests）。
- **样本库与 Golden Tests（`testdata/`）**：沉淀极小体积（几 KB~几十 KB）的真实脱敏测试样本，覆盖：含 GPS 的 JPEG、SD WebUI PNG、ComfyUI PNG、NovelAI PNG、MP4/MOV 视频头、MKV 视频头，以及损坏/截断畸形文件（验证不 Panic、不 OOM）。
- **脱敏闭环验证测试**：测试执行 `StripJPEG` / `StripPNG` 后，使用标准库 `image.Decode` 验证像素数据完好无损，再用解析器回读验证 GPS 等敏感标签已彻底清除且 ICC Profile 按预期保留。

### 6.3 编译与发布
- 统一设置 `CGO_ENABLED=0`，Windows 发布版附加 `-ldflags="-s -w -H=windowsgui"` 隐藏控制台窗口。
- 后续可通过 MyGo 提供的打包工具生成各平台原生应用包（macOS `.app`/`.dmg`、Windows 安装包、Linux AppImage）。
