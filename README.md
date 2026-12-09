<p align="center">
  <img src="Resources/OctoMarkIcon.png" width="128" height="128" alt="OctoMark Icon" />
</p>

<h1 align="center">OctoMark</h1>

<p align="center">
  <strong>轻量、纯离线、防去除的原生 macOS PDF 分发水印与加密工具</strong><br/>
  Pure Swift 6.2 &amp; SwiftUI (macOS 26+ Liquid Glass) · 零第三方依赖 · 100% 本地处理
</p>

<p align="center">
  <a href="https://github.com/1ampa55ag3/OctoMark/releases/tag/v1.6.0"><strong>⬇️ 下载 macOS 原生旗舰版 v1.6.0（Apple 公证 · DMG / ZIP）</strong></a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="https://github.com/1ampa55ag3/OctoMark/releases/tag/go-v1.0.0"><strong>🌐 下载跨平台 OctoMarkGo（Windows / macOS / Linux）</strong></a>
</p>

---

## 核心特性

- **防去除像素级烧录**：使用原生 `CoreGraphics` + `CoreText` 将斜向多行水印直接融进页面高清图像并以 JPEG 码流直通封装（`/DCTDecode`），输出 PDF 含 **0 独立水印图层、0 可提取文本对象**，常规 PDF 去水印工具无法一键剥离。
- **AES-128 严格权限加密锁**：自动生成 28 位随机高强度管理密码，通过 `kCGPDFContextAccessPermissions` 严格锁定禁止修改、禁止批注与禁止复制提取；支持按需开关打印权限与设置阅读打开密码。
- **专业批量溯源分发工作台**：
  - **智能名单解析**：支持粘贴 Excel 多列（制表符）、微信接龙（自动清理序号）、顿号/中英文逗号/分号/换行混排文本，或导入 TXT / CSV 文件，自动保序去重；
  - **常用名单组**：支持将常用接收名单保存到本地，下次分发一键载入；
  - **追踪编号（`#001`…）**：自动将独立编号嵌入水印与文件名，支持局部截图溯源；
  - **一人一密 + Excel 分发台账**：可选为每位接收对象生成独立 6 位防混淆打开密码，并自动导出 UTF-8 BOM `分发台账.csv`（Excel 双击直开不乱码，内置防公式注入转义）。
- **零闪烁 GPU 实时预览与动态字体选择**：PDF 底页采用 LRU 缓存，水印层由 SwiftUI `Canvas` 复用同源 `CoreText` 引擎硬件加速实时叠加；自动探测本机已安装的常用中文字体（苹方、MiSans、华文黑体/宋体/楷体/仿宋/圆体等），拖动参数或切换字体 120fps 零闪烁响应。
- **本地离线分发历史**：自动保存最近 100 次分发记录（不存明文打开密码），顶栏「历史」面板支持搜索查账、在访达高亮定位 PDF 与台账、以及一键复用历史水印配置与名单。
- **macOS 26+ 原生 Liquid Glass 体验**：原生 `NavigationSplitView` 悬浮玻璃侧栏、底部液态玻璃翻页与缩放浮岛、5 枚预设色点（含深浅自适应）+ 原生系统取色器。
- **跨平台版本**：需要 Windows / Linux 支持请查看 [`OctoMarkGo` 分支](https://github.com/1ampa55ag3/OctoMark/tree/OctoMarkGo)（基于 MyGo 原生 GPU UI + 跨平台 Liquid Glass + WASM PDFium + AES-256）。
- **生产级健壮性保护**：原子写盘防中断坏档、永不覆盖原文件、源文档密码锁与损坏检测、单页像素面积上限防 OOM、文件名非法字符与路径穿越清洗。

---

## 环境要求

- **运行环境**：macOS 26.0 (Tahoe) 及以上（Apple Silicon / Intel）
- **构建环境**：Xcode / Swift 6.2+（零第三方依赖）

---

## 快速构建与打包

```bash
git clone https://github.com/1ampa55ag3/OctoMark.git
cd OctoMark
chmod +x Scripts/build_app.sh
./Scripts/build_app.sh
```

构建完成后将在 `dist/OctoMark.app` 生成可直接双击运行的原生应用包（约 3.6 MB）：

- 若本机钥匙串已安装 `Developer ID Application` 证书，脚本会自动启用 **Hardened Runtime + Apple Timestamp** 正式签名；
- 如需跳过开发者签名仅做本地临时签名，可运行：
  ```bash
  SKIP_DEV_SIGN=1 ./Scripts/build_app.sh
  ```

---

## 目录结构

```text
OctoMark/
├── Package.swift                 # Swift 6.2 Package（零外部依赖）
├── Resources/
│   └── OctoMarkIcon.png          # 1024px 源图标
├── Scripts/
│   └── build_app.sh              # Release 编译 + icns 生成 + .app 组装 + 签名
└── Sources/OctoMark/
    ├── OctoMarkApp.swift         # App 入口与菜单快捷键
    ├── Theme/DesignTokens.swift  # 四级字体规范与动效令牌
    ├── Models/                   # 水印配置、配色、批量名单解析与台账模型
    ├── Engine/                   # CoreGraphics/CoreText 烧录与 AES 加密导出引擎
    ├── State/                    # @Observable 状态管理与底页缓存
    └── Views/                    # Liquid Glass 侧栏、批量工作台、GPU 实时画布
```

---

## License

[MIT](LICENSE)
