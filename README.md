# OctoMarkGo

> **跨平台纯 Go 离线 PDF 防去除水印与加密分发工具**（`OctoMarkGo` 独立分支）
> 基于 [`egoist/mygo`](https://github.com/egoist/mygo) 原生 GPU UI + 跨平台 **Liquid Glass (`plugins/glass`)** + 内置 WASM PDFium + **AES-256** 权限加密，**零 `cgo`** 单机一键交叉编译 **macOS / Windows / Linux**。

---

## 核心特性

1. **全平台原生 GPU 界面与液态玻璃（Liquid Glass）**
   - 不捆绑 Electron / Chromium，纯 Go 直接驱动 Metal（macOS）/ Direct3D 11（Windows）/ OpenGL（Linux）；
   - 使用 MyGo `plugins/glass` 在三端统一呈现折射边缘高光的底部液态玻璃悬浮翻页/缩放控制岛；
   - 基于细粒度 Signal 响应式更新，切换参数或翻页**零闪烁**，侧栏隐藏滚动条零跳动。
2. **像素级防去除烧录 + AES-256 严格权限锁**
   - 内置纯 Go `wazero` WebAssembly **PDFium** 引擎（Chrome 同款渲染内核，精准还原复杂中文字体与超宽屏版面）；
   - 将多行斜向水印像素级烧录融进页面（PDF 内 0 独立水印图层、0 可提取文本），并通过 `pdfcpu` 施加 **AES-256** 权限锁（禁复制/禁编辑/禁批注，可选禁止打印与阅读打开密码）。
3. **高效批量溯源分发工作台**
   - 智能粘贴解析：支持 **Excel 多列（Tab 分隔）**、**微信接龙序号（`1. / 02、/ (3) / ①`）**、中英文逗号/顿号/换行混排及 **TXT / CSV** 文件导入，自动保序去重；
   - 支持本地常用名单组离线复用、`#001…` 追踪编号、**一人一密**（每位对象独立 6 位防混淆密码）及自动生成 **UTF-8 BOM Excel 分发台账 CSV**（含防公式注入转义）。
4. **100% 本地离线与健壮性**
   - 无任何联网请求，涉密文档不离开本机；
   - 原子写盘零坏档、自动避让源文件路径防覆盖、单页 16M 像素防 OOM 上限。

---

## 环境要求与一键跨平台构建

- **Go 1.27+**（纯 Go，无需 Xcode / GCC / MSVC 等 C 编译器）

```bash
# 本地直接运行
CGO_ENABLED=0 go run .

# 一键交叉编译 macOS (.app) + Windows (.exe) + Linux 三端产物
chmod +x Scripts/build_cross.sh
./Scripts/build_cross.sh all

# 或仅编译单个平台
./Scripts/build_cross.sh macos
./Scripts/build_cross.sh windows
./Scripts/build_cross.sh linux
```

> 注：macOS 旗舰原生 Swift 6.2 版本（3.6 MB、Apple 公证版）位于仓库 `main` 分支。
