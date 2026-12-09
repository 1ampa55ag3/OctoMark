# OctoMarkGo

<p align="center">
  <img src="Resources/OctoMarkGoIcon.png" width="112" height="112" alt="OctoMarkGo Icon" />
</p>

<p align="center">
  <strong>跨平台纯 Go 离线 PDF 防去除水印与加密分发工具</strong><br/>
  基于 <a href="https://github.com/egoist/mygo">MyGo</a> 原生 GPU UI · 全界面 <code>plugins/glass</code> Liquid Glass · 内置 WASM PDFium · AES-256 权限锁
</p>

<p align="center">
  <img src="docs/screenshot.webp" width="900" alt="OctoMarkGo Screenshot" />
</p>

---

## 直接下载（[`go-v1.0.0`](https://github.com/1ampa55ag3/OctoMark/releases/tag/go-v1.0.0)）

| 平台 | 下载包 | 说明 |
| :--- | :--- | :--- |
| **macOS (Apple Silicon)** | [`OctoMarkGo-v1.0.0-macOS-arm64.dmg`](https://github.com/1ampa55ag3/OctoMark/releases/download/go-v1.0.0/OctoMarkGo-v1.0.0-macOS-arm64.dmg) | **Apple 官方公证 & 装订**，双击拖入 Applications 即用 |
| **Windows (x64)** | [`OctoMarkGo-v1.0.0-Windows-amd64.zip`](https://github.com/1ampa55ag3/OctoMark/releases/download/go-v1.0.0/OctoMarkGo-v1.0.0-Windows-amd64.zip) / [`.exe`](https://github.com/1ampa55ag3/OctoMark/releases/download/go-v1.0.0/OctoMarkGo-v1.0.0-Windows-amd64.exe) | 绿色免安装单文件 GUI，无需安装运行库 |
| **Linux (x64)** | [`OctoMarkGo-v1.0.0-Linux-amd64.tar.gz`](https://github.com/1ampa55ag3/OctoMark/releases/download/go-v1.0.0/OctoMarkGo-v1.0.0-Linux-amd64.tar.gz) | 纯 Go 零 `cgo` 静态原生可执行文件 |

> 如您仅需极致轻量的 macOS 专属版本（2.5 MB，原生 Swift 6.2），请查看 [`main` 分支](https://github.com/1ampa55ag3/OctoMark/tree/main) 与 [`v1.6.0` Release](https://github.com/1ampa55ag3/OctoMark/releases/tag/v1.6.0)。

---

## 核心特性

- **全平台原生 GPU 界面 + 跨平台 Liquid Glass**：零 Electron / WebView，纯 Go 直接驱动 Metal（macOS）/ Direct3D 11（Windows）/ OpenGL（Linux）；采用极简石墨灰黑主题与悬浮 Liquid Glass 侧栏、顶栏、底部控制岛及历史弹窗，无多余系统标题栏。
- **像素级防去除烧录 + AES-256 权限锁**：内置纯 Go `wazero` WebAssembly **PDFium** 内核，将多行斜向水印像素级烧录融进页面（0 独立水印图层、0 可提取文本），并通过 `pdfcpu` 施加 **AES-256** 权限锁（禁复制、禁编辑、禁批注，可选打印权限与阅读打开密码）。
- **动态系统字体与深浅自适应配色**：自动识别 macOS / Windows / Linux 本机已安装的常用中文字体，支持深浅自适应双层微融水印、预设色点与自定义取色板。
- **批量溯源分发工作台**：智能粘贴解析 Excel 多列、微信接龙序号与混排分隔符，支持 TXT/CSV 导入、常用名单组本地复用、`#001…` 追踪编号、**一人一密**（独立 6 位防混淆密码）及自动生成 **UTF-8 BOM Excel 分发台账 CSV**。
- **本地离线分发历史**：自动保存最近 100 次分发记录（不存明文密码），支持搜索查账、高亮定位文件与一键复用历史配置及名单。

---

## 从源码构建（零 `cgo`，单机一键跨三端）

- 环境要求：**Go 1.27+**（无需 Xcode / GCC / MSVC）

```bash
# 本地直接运行
CGO_ENABLED=0 go run .

# 一键交叉编译 macOS (.app) + Windows (.exe) + Linux 三端
./Scripts/build_cross.sh all
```
