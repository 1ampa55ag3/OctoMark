import SwiftUI

/// 全应用统一设计规范（四级字体阶梯、统一圆角间距与动效曲线）。
enum DesignTokens {
    // MARK: - 严格四级排版规范（杜绝字号东大西小）
    enum Typography {
        /// 区块标题（Inspector Section Header）
        static let sectionTitle: Font = .system(size: 13, weight: .semibold)
        /// 表单标签、开关、按钮、输入框正文
        static let body: Font = .system(size: 12.5, weight: .regular)
        /// 强调正文（文档名、状态提示）
        static let bodyEmphasized: Font = .system(size: 12.5, weight: .medium)
        /// 等宽数值（透明度、角度、字号、页码、份数）
        static let numeric: Font = .system(size: 12, weight: .medium).monospacedDigit()
        /// 次级元信息（页数/尺寸/极简辅助说明）
        static let footnote: Font = .system(size: 11, weight: .regular)
        /// 空白欢迎舞台主标题
        static let heroTitle: Font = .system(size: 19, weight: .semibold)
    }

    // MARK: - 统一几何间距与圆角
    static let cardCornerRadius: CGFloat = 14
    static let cardPadding: CGFloat = 13
    static let sidebarSpacing: CGFloat = 12
    static let rowSpacing: CGFloat = 10

    // MARK: - 原生弹簧动效曲线
    static let snappySpring: Animation = .spring(response: 0.30, dampingFraction: 0.86)
    static let liquidSpring: Animation = .spring(response: 0.44, dampingFraction: 0.86)
}
