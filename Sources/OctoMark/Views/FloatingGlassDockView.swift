import SwiftUI

/// 预览区底部纯粹液态玻璃浮岛：只负责翻页与缩放检视，绝不混入导出按钮。
struct FloatingGlassDockView: View {
    @Bindable var viewModel: WatermarkViewModel

    var body: some View {
        HStack(spacing: 4) {
            Button("上一页", systemImage: "chevron.left", action: viewModel.goToPreviousPage)
                .labelStyle(.iconOnly)
                .buttonStyle(.borderless)
                .disabled(viewModel.currentPageIndex <= 0)
                .frame(width: 28, height: 28)

            Text("\(viewModel.currentPageIndex + 1) / \(viewModel.pageCount)")
                .font(DesignTokens.Typography.numeric)
                .contentTransition(.numericText())
                .frame(minWidth: 52)

            Button("下一页", systemImage: "chevron.right", action: viewModel.goToNextPage)
                .labelStyle(.iconOnly)
                .buttonStyle(.borderless)
                .disabled(viewModel.currentPageIndex + 1 >= viewModel.pageCount)
                .frame(width: 28, height: 28)

            Capsule()
                .fill(.primary.opacity(0.14))
                .frame(width: 1, height: 15)
                .padding(.horizontal, 4)

            Button("缩小", systemImage: "minus.magnifyingglass", action: viewModel.zoomOut)
                .labelStyle(.iconOnly)
                .buttonStyle(.borderless)
                .disabled(viewModel.previewZoom <= 1.01)
                .frame(width: 26, height: 28)

            Button(action: viewModel.resetZoom) {
                Text("\(Int((viewModel.previewZoom * 100).rounded()))%")
                    .font(DesignTokens.Typography.numeric)
                    .contentTransition(.numericText())
                    .frame(minWidth: 38)
            }
            .buttonStyle(.borderless)
            .help("重置为适合窗口 (⌘0)")

            Button("放大检视", systemImage: "plus.magnifyingglass", action: viewModel.zoomIn)
                .labelStyle(.iconOnly)
                .buttonStyle(.borderless)
                .disabled(viewModel.previewZoom >= 2.74)
                .frame(width: 26, height: 28)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 6)
        .glassEffect(.regular.interactive(), in: Capsule())
    }
}
