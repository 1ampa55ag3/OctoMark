import SwiftUI

/// GPU 实时水印覆盖层：直接调用与 PDF 导出完全一致的 CoreText 排版引擎，
/// 实现 120fps 实时响应滑块与按钮切换，底页纹丝不动、彻底零闪烁。
struct WatermarkOverlayCanvas: View {
    let logicalSize: CGSize
    let config: WatermarkConfig
    let recipient: String?
    let trackingCode: String?

    var body: some View {
        Canvas(opaque: false, colorMode: .nonLinear, rendersAsynchronously: false) { context, size in
            guard size.width > 1, size.height > 1, logicalSize.width > 1, logicalSize.height > 1 else {
                return
            }
            context.withCGContext { cgCtx in
                cgCtx.saveGState()
                cgCtx.translateBy(x: 0, y: size.height)
                cgCtx.scaleBy(x: size.width / logicalSize.width, y: -(size.height / logicalSize.height))
                WatermarkRenderer.drawTiledWatermark(
                    in: cgCtx,
                    canvasSize: logicalSize,
                    config: config,
                    recipient: recipient,
                    trackingCode: trackingCode
                )
                cgCtx.restoreGState()
            }
        }
        .allowsHitTesting(false)
    }
}
