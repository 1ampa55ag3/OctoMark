import SwiftUI

/// 左侧栏底部固定吸底导出区：全应用唯一的导出出口、进度与结果反馈，文字极简干练。
struct SidebarExportFooterView: View {
    @Bindable var viewModel: WatermarkViewModel

    var body: some View {
        VStack(spacing: 8) {
            if let error = viewModel.errorMessage {
                HStack(spacing: 6) {
                    Image(systemName: "exclamationmark.triangle.fill")
                        .foregroundStyle(.red)
                    Text(error)
                        .font(DesignTokens.Typography.footnote)
                        .foregroundStyle(.red)
                        .lineLimit(2)
                    Spacer(minLength: 4)
                    Button("关闭", systemImage: "xmark", action: viewModel.clearStatusBanner)
                        .labelStyle(.iconOnly)
                        .buttonStyle(.borderless)
                        .foregroundStyle(.secondary)
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 7)
                .background(.red.opacity(0.10), in: RoundedRectangle(cornerRadius: 8))
                .transition(.move(edge: .bottom).combined(with: .opacity))
            }

            if viewModel.isExporting, let progress = viewModel.exportProgress {
                VStack(spacing: 6) {
                    HStack {
                        Text(progress.statusMessage)
                            .font(DesignTokens.Typography.footnote)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                        Spacer()
                        Text("\(Int((progress.fraction * 100).rounded()))%")
                            .font(DesignTokens.Typography.numeric)
                            .foregroundStyle(.secondary)
                            .contentTransition(.numericText())
                    }
                    ProgressView(value: progress.fraction)
                        .progressViewStyle(.linear)

                    Button("取消导出", role: .cancel, action: viewModel.cancelExport)
                        .buttonStyle(.glass)
                        .controlSize(.regular)
                        .frame(maxWidth: .infinity)
                }
                .transition(.opacity)
            } else if let result = viewModel.lastResult {
                VStack(spacing: 8) {
                    HStack(spacing: 6) {
                        Image(systemName: "checkmark.circle.fill")
                            .foregroundStyle(.green)
                            .symbolEffect(.bounce, value: viewModel.exportSuccessPulse)
                        Text("已导出 \(result.outputURLs.count) 份 · \(result.formattedSize)")
                            .font(DesignTokens.Typography.numeric)
                            .lineLimit(1)
                        Spacer()
                        Button("关闭", systemImage: "xmark", action: viewModel.clearStatusBanner)
                            .labelStyle(.iconOnly)
                            .buttonStyle(.borderless)
                            .foregroundStyle(.secondary)
                    }

                    HStack(spacing: 8) {
                        Button("显示文件", systemImage: "folder", action: viewModel.revealLastExportInFinder)
                            .buttonStyle(.glass)
                            .controlSize(.regular)
                            .frame(maxWidth: .infinity)

                        Button(primaryButtonTitle, action: viewModel.startExportFlow)
                            .buttonStyle(.glassProminent)
                            .controlSize(.regular)
                            .frame(maxWidth: .infinity)
                    }
                }
                .transition(.opacity)
            } else {
                Button(action: handlePrimaryTap) {
                    Label(primaryButtonTitle, systemImage: primaryButtonIcon)
                        .font(DesignTokens.Typography.bodyEmphasized)
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.glassProminent)
                .controlSize(.large)
                .disabled(isPrimaryButtonDisabled)
            }
        }
        .padding(.horizontal, 16)
        .padding(.top, 10)
        .padding(.bottom, 14)
        .animation(DesignTokens.snappySpring, value: viewModel.isExporting)
        .animation(DesignTokens.snappySpring, value: viewModel.lastResult != nil)
        .animation(DesignTokens.snappySpring, value: viewModel.errorMessage != nil)
    }

    private var primaryButtonIcon: String {
        if viewModel.distributionMode == .batch && viewModel.enabledRecipientNames.isEmpty {
            return "person.2.badge.plus"
        }
        return "square.and.arrow.up"
    }

    private var isPrimaryButtonDisabled: Bool {
        if viewModel.isExporting { return true }
        if viewModel.distributionMode == .batch && viewModel.enabledRecipientNames.isEmpty {
            return false // 允许直接点击弹出批量名单工作台
        }
        return !viewModel.canExport
    }

    private func handlePrimaryTap() {
        if viewModel.distributionMode == .batch && viewModel.enabledRecipientNames.isEmpty {
            viewModel.isBatchSheetPresented = true
        } else {
            viewModel.startExportFlow()
        }
    }

    private var primaryButtonTitle: String {
        if viewModel.distributionMode == .batch {
            let count = viewModel.enabledRecipientNames.count
            return count > 0 ? "批量导出 (\(count))" : "先添加名单…"
        }
        return "导出 PDF"
    }
}
