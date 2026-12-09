import CoreGraphics
import CoreText
import Foundation
import SwiftUI

/// Sendable RGBA 颜色值，跨主线程预览与后台渲染线程安全传递。
struct WatermarkRGBA: Sendable, Equatable, Codable {
    var red: Double
    var green: Double
    var blue: Double

    static let white = WatermarkRGBA(red: 1.0, green: 1.0, blue: 1.0)
    static let slateGray = WatermarkRGBA(red: 0.20, green: 0.25, blue: 0.34)
    static let navyBlue = WatermarkRGBA(red: 0.11, green: 0.31, blue: 0.64)
    static let crimson = WatermarkRGBA(red: 0.76, green: 0.16, blue: 0.18)

    var swiftUIColor: Color {
        Color(red: red, green: green, blue: blue)
    }

    func cgColor(alpha: CGFloat) -> CGColor {
        CGColor(red: red, green: green, blue: blue, alpha: alpha)
    }
}

/// 直观的水印颜色模式：深浅自适应、4 款常用色点与自定义取色。
enum WatermarkColorChoice: String, CaseIterable, Identifiable, Sendable, Codable {
    case adaptive
    case white
    case gray
    case blue
    case red
    case custom

    var id: String { rawValue }

    static let presets: [WatermarkColorChoice] = [.adaptive, .gray, .white, .blue, .red]

    var label: String {
        switch self {
        case .adaptive: "深浅自适应"
        case .gray: "石墨灰（白底推荐）"
        case .white: "纯白（深底推荐）"
        case .blue: "商务蓝"
        case .red: "警示红"
        case .custom: "自定义颜色"
        }
    }

    var swatchColor: Color {
        switch self {
        case .adaptive: Color(red: 0.45, green: 0.56, blue: 0.74)
        case .gray: WatermarkRGBA.slateGray.swiftUIColor
        case .white: .white
        case .blue: WatermarkRGBA.navyBlue.swiftUIColor
        case .red: WatermarkRGBA.crimson.swiftUIColor
        case .custom: .accentColor
        }
    }
}

/// 像素级防去除烧录清晰度档位（内置单页总像素上限，杜绝超大 PDF OOM）。
enum RenderQualityPreset: String, CaseIterable, Identifiable, Sendable, Codable {
    case balanced
    case high
    case ultra

    var id: String { rawValue }

    var label: String {
        switch self {
        case .balanced: "轻量"
        case .high: "超清"
        case .ultra: "极清"
        }
    }

    func scale(for pageSize: CGSize) -> CGFloat {
        let w = max(pageSize.width, 1)
        let h = max(pageSize.height, 1)
        let maxSide = max(w, h)
        let targetMaxPx: CGFloat = switch self {
        case .balanced: 2400
        case .high: 3800
        case .ultra: 5000
        }
        var s = min(max(targetMaxPx / maxSide, 1.15), 3.0)
        // 单页最大像素面积防护（≤ 18M px），防止超大工程图纸导致内存飙升崩溃
        let maxArea: CGFloat = 18_000_000
        if (w * s) * (h * s) > maxArea {
            s = sqrt(maxArea / (w * h))
        }
        return max(s, 0.5)
    }

    var jpegQuality: CGFloat {
        switch self {
        case .balanced: 0.83
        case .high: 0.89
        case .ultra: 0.93
        }
    }
}

/// 分发模式。
enum DistributionMode: String, CaseIterable, Identifiable, Sendable, Codable {
    case single
    case batch

    var id: String { rawValue }

    var label: String {
        switch self {
        case .single: "单份"
        case .batch: "批量分发"
        }
    }
}

/// 水印排布疏密档位。
enum WatermarkDensity: String, CaseIterable, Identifiable, Sendable, Codable {
    case sparse
    case medium
    case dense

    var id: String { rawValue }

    var label: String {
        switch self {
        case .sparse: "稀疏"
        case .medium: "适中"
        case .dense: "密集"
        }
    }

    var spacingFactors: (colMultiplier: CGFloat, rowMultiplier: CGFloat) {
        switch self {
        case .sparse: (1.65, 6.2)
        case .medium: (1.35, 4.8)
        case .dense: (1.12, 3.6)
        }
    }
}
