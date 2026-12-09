import SwiftUI

/// 原生分发历史弹窗：搜索查账、在访达定位文件、一键复用历史水印配置。
struct HistorySheet: View {
    @Bindable var viewModel: WatermarkViewModel
    @Environment(\.dismiss) private var dismiss
    @State private var searchText: String = ""

    private var filteredEntries: [DistributionHistoryEntry] {
        let q = searchText.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !q.isEmpty else { return viewModel.history }
        return viewModel.history.filter { entry in
            entry.sourceName.lowercased().contains(q)
                || entry.watermarkPreview.lowercased().contains(q)
                || entry.recipients.joined(separator: " ").lowercased().contains(q)
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text("分发历史")
                    .font(.headline)
                Spacer()
                if !viewModel.history.isEmpty {
                    Button("清空", role: .destructive) {
                        viewModel.clearHistory()
                    }
                    .buttonStyle(.plain)
                    .font(.callout)
                    .foregroundStyle(.red)
                    .padding(.trailing, 8)
                }
                Button("完成") {
                    dismiss()
                }
                .keyboardShortcut(.defaultAction)
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 14)

            Divider()

            HStack(spacing: 8) {
                Image(systemName: "magnifyingglass")
                    .foregroundStyle(.secondary)
                TextField("搜索文件名、水印文案或接收对象", text: $searchText)
                    .textFieldStyle(.plain)
                if !searchText.isEmpty {
                    Button {
                        searchText = ""
                    } label: {
                        Image(systemName: "xmark.circle.fill")
                            .foregroundStyle(.secondary)
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 7)
            .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 8))
            .padding(.horizontal, 20)
            .padding(.top, 12)
            .padding(.bottom, 8)

            if filteredEntries.isEmpty {
                VStack(spacing: 8) {
                    Spacer()
                    Image(systemName: "clock.arrow.circlepath")
                        .font(.system(size: 28))
                        .foregroundStyle(.tertiary)
                    Text("暂无分发记录")
                        .font(.callout)
                        .foregroundStyle(.secondary)
                    Spacer()
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    LazyVStack(spacing: 8) {
                        ForEach(filteredEntries) { entry in
                            historyRow(entry)
                        }
                    }
                    .padding(.horizontal, 20)
                    .padding(.vertical, 8)
                }
            }
        }
        .frame(width: 600, height: 480)
    }

    private func historyRow(_ entry: DistributionHistoryEntry) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(entry.sourceName)
                    .font(.system(size: 13, weight: .semibold))
                    .lineLimit(1)
                Spacer()
                Text(metaLine(for: entry))
                    .font(.system(size: 11).monospacedDigit())
                    .foregroundStyle(.secondary)
            }

            Text(entry.watermarkPreview)
                .font(.system(size: 12))
                .foregroundStyle(.secondary)
                .lineLimit(1)

            HStack(spacing: 8) {
                if !entry.recipients.isEmpty {
                    Text(entry.recipients.joined(separator: "、"))
                        .font(.system(size: 11.5))
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }
                Spacer()
                Button("复用配置") {
                    viewModel.applyHistoryEntry(entry)
                }
                .controlSize(.small)

                if entry.primaryRevealURL != nil {
                    Button("显示文件") {
                        viewModel.revealHistoryEntry(entry)
                    }
                    .controlSize(.small)
                }

                Button("删除", role: .destructive) {
                    viewModel.deleteHistoryEntry(entry)
                }
                .buttonStyle(.plain)
                .font(.system(size: 11.5))
                .foregroundStyle(.secondary)
            }
        }
        .padding(12)
        .background(Color.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 10))
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .strokeBorder(Color.primary.opacity(0.08), lineWidth: 1)
        )
    }

    private func metaLine(for entry: DistributionHistoryEntry) -> String {
        var parts = [
            entry.formattedTimestamp,
            entry.mode == .batch ? "批量 \(entry.recipients.count) 份" : "单份",
            entry.formattedSize,
        ]
        if entry.perRecipientPassword {
            parts.append("一人一密")
        }
        return parts.joined(separator: " · ")
    }
}
