import AppKit
import SwiftUI
import UniformTypeIdentifiers

/// 100% 纯净的文档预览舞台：零多余浮层，只聚焦文档与实时 GPU 水印预览，底部仅悬停翻页/缩放胶囊。
struct PreviewCanvasView: View {
    @Bindable var viewModel: WatermarkViewModel
    @State private var isDropTargeted = false

    var body: some View {
        ZStack {
            stageBackground
            stageContent
        }
        .overlay(alignment: .bottom) {
            if viewModel.pageCount > 0 {
                FloatingGlassDockView(viewModel: viewModel)
                    .padding(.bottom, 18)
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .overlay {
            if isDropTargeted {
                dropOverlay
                    .transition(.opacity.combined(with: .scale(scale: 0.97)))
            }
        }
        .animation(DesignTokens.snappySpring, value: isDropTargeted)
        .animation(DesignTokens.liquidSpring, value: viewModel.pageCount > 0)
        .onDrop(of: [.fileURL], isTargeted: $isDropTargeted) { providers in
            handleDrop(providers: providers)
        }
    }

    private var stageBackground: some View {
        ZStack {
            Color(nsColor: .underPageBackgroundColor)
            RadialGradient(
                colors: [
                    Color.accentColor.opacity(0.04),
                    Color.clear
                ],
                center: .center,
                startRadius: 40,
                endRadius: 560
            )
        }
        .ignoresSafeArea()
    }

    @ViewBuilder
    private var stageContent: some View {
        if let baseImage = viewModel.basePageImage {
            GeometryReader { proxy in
                let availW = max(proxy.size.width - 72, 160)
                let availH = max(proxy.size.height - 128, 160)
                let imgRatio = max(baseImage.size.width, 1) / max(baseImage.size.height, 1)
                let fitW = min(availW, availH * imgRatio)
                let fitH = fitW / imgRatio
                let scaledW = fitW * viewModel.previewZoom
                let scaledH = fitH * viewModel.previewZoom

                ScrollView([.horizontal, .vertical], showsIndicators: viewModel.previewZoom > 1.01) {
                    ZStack {
                        Image(nsImage: baseImage)
                            .resizable()
                            .interpolation(.high)
                            .overlay {
                                WatermarkOverlayCanvas(
                                    logicalSize: viewModel.currentPageLogicalSize,
                                    config: viewModel.config,
                                    recipient: viewModel.activePreviewRecipient,
                                    trackingCode: viewModel.activePreviewTrackingCode
                                )
                            }
                            .frame(width: scaledW, height: scaledH)
                            .clipShape(RoundedRectangle(cornerRadius: 6))
                            .overlay(
                                RoundedRectangle(cornerRadius: 6)
                                    .strokeBorder(.primary.opacity(0.08), lineWidth: 0.75)
                            )
                            .shadow(color: .black.opacity(0.18), radius: 20, y: 8)
                    }
                    .frame(
                        minWidth: proxy.size.width,
                        minHeight: proxy.size.height
                    )
                    .padding(.top, 14)
                    .padding(.bottom, 72)
                }
                .scrollEdgeEffectStyle(.soft, for: .all)
            }
            .animation(DesignTokens.snappySpring, value: viewModel.previewZoom)
        } else {
            emptyDropZone
        }
    }

    private var emptyDropZone: some View {
        VStack(spacing: 16) {
            Image(nsImage: NSApp.applicationIconImage)
                .resizable()
                .interpolation(.high)
                .frame(width: 84, height: 84)
                .shadow(color: .black.opacity(0.14), radius: 12, y: 6)

            VStack(spacing: 6) {
                Text("拖入 PDF 文档")
                    .font(DesignTokens.Typography.heroTitle)

                Text("像素级防去除烧录 · 批量溯源分发 · 纯本地离网处理")
                    .font(DesignTokens.Typography.body)
                    .foregroundStyle(.secondary)
            }

            Button("选择 PDF…", systemImage: "folder", action: viewModel.openDocumentPicker)
                .buttonStyle(.glassProminent)
                .controlSize(.large)
                .padding(.top, 4)
        }
        .padding(44)
        .frame(maxWidth: 440)
        .glassEffect(.regular, in: RoundedRectangle(cornerRadius: 24))
        .padding(32)
    }

    private var dropOverlay: some View {
        ZStack {
            Color.accentColor.opacity(0.08)
                .ignoresSafeArea()
            VStack(spacing: 10) {
                Image(systemName: "arrow.down.doc.fill")
                    .font(.system(size: 36))
                    .foregroundStyle(.tint)
                    .symbolEffect(.bounce, value: isDropTargeted)
                Text("松开载入 PDF 文档")
                    .font(DesignTokens.Typography.sectionTitle)
            }
            .padding(.horizontal, 34)
            .padding(.vertical, 24)
            .glassEffect(.regular.tint(.accentColor.opacity(0.16)), in: RoundedRectangle(cornerRadius: 20))
        }
    }

    private func handleDrop(providers: [NSItemProvider]) -> Bool {
        guard let provider = providers.first(where: { $0.hasItemConformingToTypeIdentifier(UTType.fileURL.identifier) }) else {
            return false
        }
        provider.loadItem(forTypeIdentifier: UTType.fileURL.identifier, options: nil) { item, _ in
            let resolvedURL: URL?
            if let data = item as? Data {
                resolvedURL = URL(dataRepresentation: data, relativeTo: nil)
            } else if let url = item as? URL {
                resolvedURL = url
            } else {
                resolvedURL = nil
            }
            guard let resolvedURL else { return }
            Task { @MainActor in
                viewModel.loadPDF(from: resolvedURL)
            }
        }
        return true
    }
}
