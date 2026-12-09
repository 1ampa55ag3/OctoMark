import CoreGraphics
import CoreText
import Foundation
import PDFKit

/// 线程安全的 CoreGraphics + CoreText 水印烧录与预览渲染器。
enum WatermarkRenderer {
    /// 获取页面经旋转校正后的逻辑展示尺寸（pt），附带非法尺寸防护。
    static func displaySize(for page: PDFPage) -> CGSize {
        let bounds = page.bounds(for: .cropBox)
        let rawW = bounds.width.isFinite && bounds.width > 0 ? bounds.width : 595
        let rawH = bounds.height.isFinite && bounds.height > 0 ? bounds.height : 842
        let rot = ((page.rotation % 360) + 360) % 360
        if rot == 90 || rot == 270 {
            return CGSize(width: rawH, height: rawW)
        }
        return CGSize(width: rawW, height: rawH)
    }

    /// 仅渲染干净的原 PDF 页面为高清位图（用于预览底页缓存，调参数彻底零闪烁）。
    static func renderBasePage(
        _ page: PDFPage,
        scale: CGFloat
    ) -> CGImage? {
        let logicalSize = displaySize(for: page)
        let safeScale = min(max(scale, 0.25), 4.0)
        let pixelWidth = max(Int((logicalSize.width * safeScale).rounded()), 1)
        let pixelHeight = max(Int((logicalSize.height * safeScale).rounded()), 1)

        guard let ctx = makeBitmapContext(width: pixelWidth, height: pixelHeight) else {
            return nil
        }

        ctx.saveGState()
        ctx.scaleBy(x: safeScale, y: safeScale)
        ctx.concatenate(page.transform(for: .cropBox))
        page.draw(with: .cropBox, to: ctx)
        ctx.restoreGState()

        return ctx.makeImage()
    }

    /// 将单个 PDF 页面渲染并像素级烧录斜向多行水印（用于导出防去除 PDF）。
    static func renderBurnedPage(
        _ page: PDFPage,
        scale: CGFloat,
        config: WatermarkConfig,
        recipient: String? = nil,
        trackingCode: String? = nil
    ) -> CGImage? {
        let logicalSize = displaySize(for: page)
        let safeScale = min(max(scale, 0.25), 4.0)
        let pixelWidth = max(Int((logicalSize.width * safeScale).rounded()), 1)
        let pixelHeight = max(Int((logicalSize.height * safeScale).rounded()), 1)

        guard let ctx = makeBitmapContext(width: pixelWidth, height: pixelHeight) else {
            return nil
        }

        ctx.saveGState()
        ctx.scaleBy(x: safeScale, y: safeScale)
        ctx.concatenate(page.transform(for: .cropBox))
        page.draw(with: .cropBox, to: ctx)
        ctx.restoreGState()

        ctx.saveGState()
        ctx.scaleBy(x: safeScale, y: safeScale)
        drawTiledWatermark(
            in: ctx,
            canvasSize: logicalSize,
            config: config,
            recipient: recipient,
            trackingCode: trackingCode
        )
        ctx.restoreGState()

        return ctx.makeImage()
    }

    /// 在指定 CGContext（左下角原点的 PDF 逻辑坐标系）绘制斜向多行错落平铺水印。
    /// 实时预览 Canvas 与最终 PDF 导出 100% 共用此函数，确保像素级所见即所得。
    static func drawTiledWatermark(
        in ctx: CGContext,
        canvasSize: CGSize,
        config: WatermarkConfig,
        recipient: String? = nil,
        trackingCode: String? = nil
    ) {
        guard canvasSize.width > 1, canvasSize.height > 1 else { return }
        let lines = config.resolvedLines(recipient: recipient, trackingCode: trackingCode)
        guard !lines.isEmpty else { return }

        let baseFontSize = CGFloat(max(min(config.fontSize.rounded(), 96), 10))
        let primaryFont = resolveFont(size: baseFontSize, preferredName: config.fontName)
        let secondaryFont = resolveFont(size: max(baseFontSize * 0.72, 9), preferredName: config.fontName)

        let alpha = CGFloat(min(max((config.opacity * 100).rounded() / 100.0, 0.03), 0.65))
        let (primaryColor, shadowColor) = resolveColors(for: config, alpha: alpha)

        var lineSpecs: [(main: CTLine, shadow: CTLine?, width: CGFloat, fontSize: CGFloat)] = []
        var maxLineWidth: CGFloat = 0

        for (index, text) in lines.enumerated() {
            let font = index == 0 ? primaryFont : secondaryFont
            let fSize = index == 0 ? baseFontSize : max(baseFontSize * 0.72, 9)
            let mainLine = makeCTLine(text: text, font: font, color: primaryColor)
            let shadowLine = shadowColor.map { makeCTLine(text: text, font: font, color: $0) }
            let width = CGFloat(CTLineGetTypographicBounds(mainLine, nil, nil, nil))
            maxLineWidth = max(maxLineWidth, width)
            lineSpecs.append((main: mainLine, shadow: shadowLine, width: width, fontSize: fSize))
        }

        let factors = config.density.spacingFactors
        let colStep = max(maxLineWidth * factors.colMultiplier, baseFontSize * 9.0, 48)
        let extraBlockHeight: CGFloat = lines.count > 1 ? baseFontSize * 1.15 : 0
        let rowStep = max(baseFontSize * factors.rowMultiplier + extraBlockHeight, baseFontSize * 3.6, 36)

        let diag = hypot(canvasSize.width, canvasSize.height)
        let halfSpan = diag * 0.72
        let radians = CGFloat(config.angleDegrees.rounded()) * .pi / 180.0
        let shadowOffset = max(baseFontSize * 0.045, 0.9)

        ctx.saveGState()
        ctx.clip(to: CGRect(origin: .zero, size: canvasSize))
        ctx.translateBy(x: canvasSize.width / 2.0, y: canvasSize.height / 2.0)
        ctx.rotate(by: radians)
        ctx.textMatrix = .identity

        // 防御性迭代上限，杜绝任何极端异常画布导致的死循环
        var rowIndex = 0
        var y = -halfSpan
        let maxIterations = 240
        while y <= halfSpan && rowIndex < maxIterations {
            let stagger: CGFloat = (rowIndex % 2 == 1) ? (colStep * 0.5) : 0
            var x = -halfSpan - colStep + stagger
            var colIndex = 0
            while x <= halfSpan + colStep && colIndex < maxIterations {
                drawLineGroup(
                    lineSpecs,
                    centerX: x,
                    baseY: y,
                    shadowOffset: shadowOffset,
                    in: ctx
                )
                x += colStep
                colIndex += 1
            }
            y += rowStep
            rowIndex += 1
        }

        ctx.restoreGState()
    }

    private static func resolveColors(
        for config: WatermarkConfig,
        alpha: CGFloat
    ) -> (primary: CGColor, shadow: CGColor?) {
        switch config.colorChoice {
        case .adaptive:
            // 深底呈柔和浅白，白底靠微深海蓝底影自然显影，深浅混排文档均清晰柔和
            let main = WatermarkRGBA.white.cgColor(alpha: alpha)
            let shadow = CGColor(red: 12.0 / 255.0, green: 28.0 / 255.0, blue: 64.0 / 255.0, alpha: alpha * 0.92)
            return (main, shadow)
        case .white:
            return (WatermarkRGBA.white.cgColor(alpha: alpha), nil)
        case .gray:
            return (WatermarkRGBA.slateGray.cgColor(alpha: alpha), nil)
        case .blue:
            return (WatermarkRGBA.navyBlue.cgColor(alpha: alpha), nil)
        case .red:
            return (WatermarkRGBA.crimson.cgColor(alpha: alpha), nil)
        case .custom:
            return (config.customColor.cgColor(alpha: alpha), nil)
        }
    }

    private static func makeBitmapContext(width: Int, height: Int) -> CGContext? {
        let colorSpace = CGColorSpaceCreateDeviceRGB()
        let bitmapInfo = CGImageAlphaInfo.premultipliedLast.rawValue | CGBitmapInfo.byteOrder32Big.rawValue
        guard let ctx = CGContext(
            data: nil,
            width: width,
            height: height,
            bitsPerComponent: 8,
            bytesPerRow: 0,
            space: colorSpace,
            bitmapInfo: bitmapInfo
        ) else {
            return nil
        }
        ctx.interpolationQuality = .high
        ctx.setAllowsAntialiasing(true)
        ctx.setShouldAntialias(true)
        ctx.setAllowsFontSmoothing(true)
        ctx.setShouldSmoothFonts(true)
        ctx.setFillColor(CGColor(red: 1, green: 1, blue: 1, alpha: 1))
        ctx.fill(CGRect(x: 0, y: 0, width: width, height: height))
        return ctx
    }

    private static func drawLineGroup(
        _ specs: [(main: CTLine, shadow: CTLine?, width: CGFloat, fontSize: CGFloat)],
        centerX: CGFloat,
        baseY: CGFloat,
        shadowOffset: CGFloat,
        in ctx: CGContext
    ) {
        var currentY = baseY
        for (idx, spec) in specs.enumerated() {
            if idx > 0 {
                currentY -= spec.fontSize * 1.38
            }
            let drawX = centerX - spec.width / 2.0
            if let shadowLine = spec.shadow {
                ctx.textPosition = CGPoint(x: drawX + shadowOffset, y: currentY - shadowOffset)
                CTLineDraw(shadowLine, ctx)
            }
            ctx.textPosition = CGPoint(x: drawX, y: currentY)
            CTLineDraw(spec.main, ctx)
        }
    }

    private static func makeCTLine(text: String, font: CTFont, color: CGColor) -> CTLine {
        let attrs: [CFString: Any] = [
            kCTFontAttributeName: font,
            kCTForegroundColorAttributeName: color
        ]
        let attrStr = CFAttributedStringCreate(kCFAllocatorDefault, text as CFString, attrs as CFDictionary)!
        return CTLineCreateWithAttributedString(attrStr)
    }

    private static func resolveFont(size: CGFloat, preferredName: String = "") -> CTFont {
        let trimmed = preferredName.trimmingCharacters(in: .whitespacesAndNewlines)
        if !trimmed.isEmpty {
            let desc = CTFontDescriptorCreateWithNameAndSize(trimmed as CFString, size)
            if let matched = CTFontDescriptorCreateMatchingFontDescriptor(desc, nil) {
                return CTFontCreateWithFontDescriptor(matched, size, nil)
            }
        }
        let candidates = ["MiSans-Medium", "PingFangSC-Medium", "HiraginoSansGB-W6", "STHeitiSC-Medium"]
        for name in candidates {
            let desc = CTFontDescriptorCreateWithNameAndSize(name as CFString, size)
            let matched = CTFontDescriptorCreateMatchingFontDescriptor(desc, nil)
            if let matched {
                return CTFontCreateWithFontDescriptor(matched, size, nil)
            }
        }
        return CTFontCreateUIFontForLanguage(.system, size, nil)
            ?? CTFontCreateWithName("HelveticaNeue" as CFString, size, nil)
    }
}
