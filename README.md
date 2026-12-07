# MetaScope · 观元

**MetaScope（观元）** 是一款基于 [MyGo](https://github.com/egoist/mygo) Native UI（纯 Go、零 CGO、GPU 硬件加速）打造的跨平台图片与视频元数据桌面检视与隐私治理工具。

## 核心特性

- **极速轻量、零 CGO 单文件**：`CGO_ENABLED=0` 编译，无 Electron / WebView 负担，毫秒级冷启动，原生深浅色主题自适应。
- **双层元数据解析引擎**：
  - **L1 内置纯 Go 引擎（默认零依赖）**：支持 JPEG / PNG / WebP / GIF / TIFF / BMP / HEIC / AVIF 图片（EXIF / IPTC / XMP / ICC / PNG Text Chunks），以及 MP4 / MOV / M4V / MKV / WebM 视频容器头与音视频流流式解析（跳过媒体数据块，GB 级视频毫秒级读取）。
  - **L2 可选外部增强**：自动探测或配置本地 `ExifTool` / `FFprobe`，按需解锁相机 RAW（CR3 / ARW / NEF / DNG 等）、MakerNotes 与专业视频深度流信息。
- **AI 生图参数深度解析**：自动提取 SD WebUI / Forge、ComfyUI、NovelAI、Midjourney 与 InvokeAI 提示词、模型、采样器、Seed/CFG/Steps 与 LoRA，支持一键复制提示词与导出 ComfyUI Workflow JSON。
- **隐私风险体检与无损脱敏**：自动检测 GPS 精确坐标、设备序列号、创作者与本地路径；支持 JPEG/PNG 零重编码无损脱敏（默认非破坏性生成 `*_clean` 副本，可选保留 ICC 色彩配置），GPS 支持一键跳转外部地图查看。
- **多文件对比 (Diff) & 批量扫描**：支持并排比对多文件元数据差异；支持递归目录并发扫描、按 GPS / AI / 视频条件筛选并导出 Excel 兼容的 UTF-8 BOM CSV 或 JSON 报表。

## 快速开始

### 环境要求
- Go 1.23+（推荐 Go 1.25+）
- 可选：`exiftool` / `ffprobe`（用于 L2 深度格式增强）

### 运行与构建

```bash
# 运行单元测试
go test -v ./...

# 开发模式直接运行
go run ./cmd/metascope

# 零 CGO 构建 Windows GUI 单文件（隐藏控制台黑窗）
CGO_ENABLED=0 go build -ldflags="-s -w -H=windowsgui" -o bin/metascope.exe ./cmd/metascope

# 零 CGO 构建 macOS / Linux 单文件
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/metascope ./cmd/metascope
```

也支持通过命令行传入文件或目录启动：

```bash
./bin/metascope.exe photo.jpg
```

## 项目文档

- 产品设计文档：[docs/PRD.md](docs/PRD.md)
- 技术架构与目录设计：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)

## 目录结构

```text
MetaScope/
├── cmd/metascope/           # 应用入口
├── internal/
│   ├── model/               # 领域数据结构
│   ├── core/                # 纯 Go 核心引擎（无 UI 依赖）
│   │   ├── engine/          # 格式嗅探与 L1/L2 路由
│   │   ├── builtin/         # L1 纯 Go 图片/视频解析器
│   │   ├── external/        # L2 ExifTool / FFprobe 适配器
│   │   ├── ai/              # AIGC 生图参数解析器
│   │   ├── privacy/         # 隐私扫描与 JPEG/PNG 无损脱敏
│   │   ├── diff/            # 多文件元数据对比
│   │   └── export/          # JSON / CSV / Markdown 导出
│   ├── app/                 # 状态管理、并发 Worker Pool、LRU 缩略图缓存与配置
│   ├── ui/                  # MyGo Native UI 视图层
│   └── platform/            # 原子写回、跨平台子进程与外部地图链接
└── docs/                    # 产品与架构文档
```
