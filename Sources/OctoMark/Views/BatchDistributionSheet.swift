import SwiftUI

/// 专业批量分发工作台 Sheet：
/// 智能解析粘贴（Excel / 接龙 / 逗号顿号 / TXT / CSV）、常用名单组复用、单条勾选、
/// 追踪编号（#001）、一人一密与自动生成 Excel 分发台账。
struct BatchDistributionSheet: View {
    @Bindable var viewModel: WatermarkViewModel
    @Environment(\.dismiss) private var dismiss

    @State private var draftInput: String = ""
    @State private var presetGroupName: String = ""
    @State private var showSavePresetPrompt: Bool = false
    @State private var importHint: String?

    var body: some View {
        VStack(spacing: 0) {
            headerBar
            Divider()

            HStack(spacing: 0) {
                leftInputPane
                    .frame(width: 278)
                Divider()
                rightListPane
                    .frame(maxWidth: .infinity)
            }

            Divider()
            footerBar
        }
        .frame(width: 720, height: 500)
        .alert("保存为常用名单组", isPresented: $showSavePresetPrompt) {
            TextField("例如：管理层名单 / 项目核心组", text: $presetGroupName)
            Button("取消", role: .cancel) {}
            Button("保存") {
                viewModel.saveCurrentAsPresetGroup(title: presetGroupName)
                presetGroupName = ""
            }
        } message: {
            Text("将当前勾选的 \(viewModel.enabledRecipientNames.count) 位对象保存到本地，下次分发一键载入。")
        }
    }

    private var headerBar: some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text("批量分发名单与溯源设置")
                    .font(.system(size: 15, weight: .semibold))
                Text("支持 Excel 整列粘贴、微信接龙自动去序号、CSV 导入，导出时可自动生成独立密码与分发台账")
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.secondary)
            }
            Spacer()
            Button("完成") {
                dismiss()
            }
            .buttonStyle(.glassProminent)
            .controlSize(.regular)
            .keyboardShortcut(.defaultAction)
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 14)
    }

    // MARK: - 左侧：批量录入 + 文件导入 + 常用名单组
    private var leftInputPane: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("批量添加对象")
                    .font(DesignTokens.Typography.sectionTitle)
                Spacer()
                Button("导入 TXT/CSV", action: viewModel.importRecipientsFromFile)
                    .buttonStyle(.plain)
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.tint)
            }

            ZStack(alignment: .topLeading) {
                TextEditor(text: $draftInput)
                    .font(DesignTokens.Typography.body)
                    .scrollContentBackground(.hidden)
                    .padding(.horizontal, 6)
                    .padding(.vertical, 6)

                if draftInput.isEmpty {
                    Text("粘贴任意格式名单（回车/逗号/顿号/Excel 列均可），自动去序号与去重。\n\n例如：\n1. 张三\n2. 李四\n王五、赵六")
                        .font(DesignTokens.Typography.footnote)
                        .foregroundStyle(.tertiary)
                        .padding(.horizontal, 10)
                        .padding(.vertical, 8)
                        .allowsHitTesting(false)
                }
            }
            .frame(height: 150)
            .background(.background, in: RoundedRectangle(cornerRadius: 8))
            .overlay(
                RoundedRectangle(cornerRadius: 8)
                    .strokeBorder(.primary.opacity(0.12), lineWidth: 1)
            )

            HStack(spacing: 8) {
                Button("解析并加入") {
                    let added = viewModel.appendRecipients(fromRawText: draftInput)
                    draftInput = ""
                    importHint = added > 0 ? "已智能加入 \(added) 位对象" : "没有新增（已存在或为空）"
                }
                .buttonStyle(.glassProminent)
                .controlSize(.small)
                .disabled(draftInput.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)

                Button("从剪贴板导入") {
                    let added = viewModel.pasteRecipientsFromClipboard()
                    importHint = added > 0 ? "已从剪贴板加入 \(added) 位对象" : "剪贴板中无新增对象"
                }
                .buttonStyle(.glass)
                .controlSize(.small)
            }

            if let hint = importHint {
                Text(hint)
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.secondary)
            }

            Divider()

            HStack {
                Text("常用名单组")
                    .font(DesignTokens.Typography.sectionTitle)
                Spacer()
                Button("保存当前") {
                    showSavePresetPrompt = true
                }
                .buttonStyle(.plain)
                .font(DesignTokens.Typography.footnote)
                .foregroundStyle(.tint)
                .disabled(viewModel.enabledRecipientNames.isEmpty)
            }

            if viewModel.savedPresetGroups.isEmpty {
                Text("暂无保存的名单组。整理好名单后可点右上角「保存当前」以便下次一键复用。")
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.tertiary)
                    .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            } else {
                ScrollView {
                    VStack(spacing: 6) {
                        ForEach(viewModel.savedPresetGroups) { group in
                            HStack(spacing: 8) {
                                Button {
                                    viewModel.applyPresetGroup(group)
                                    importHint = "已载入「\(group.title)」(\(group.names.count) 人)"
                                } label: {
                                    HStack {
                                        Text(group.title)
                                            .font(DesignTokens.Typography.bodyEmphasized)
                                            .lineLimit(1)
                                        Spacer()
                                        Text("\(group.names.count) 人")
                                            .font(DesignTokens.Typography.numeric)
                                            .foregroundStyle(.secondary)
                                    }
                                    .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)

                                Button("删除", systemImage: "trash") {
                                    viewModel.deletePresetGroup(id: group.id)
                                }
                                .labelStyle(.iconOnly)
                                .buttonStyle(.plain)
                                .foregroundStyle(.secondary)
                                .font(.system(size: 11))
                            }
                            .padding(.horizontal, 10)
                            .padding(.vertical, 6)
                            .background(.primary.opacity(0.045), in: RoundedRectangle(cornerRadius: 7))
                        }
                    }
                }
                .scrollIndicators(.never)
            }
        }
        .padding(16)
    }

    // MARK: - 右侧：结构化接收人清单
    private var rightListPane: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("分发清单")
                    .font(DesignTokens.Typography.sectionTitle)

                Text("已选 \(viewModel.enabledRecipientNames.count) / \(viewModel.recipients.count)")
                    .font(DesignTokens.Typography.numeric)
                    .foregroundStyle(.secondary)

                Spacer()

                if !viewModel.recipients.isEmpty {
                    Button("全选") { viewModel.toggleAllRecipients(true) }
                        .buttonStyle(.plain)
                        .font(DesignTokens.Typography.footnote)
                        .foregroundStyle(.secondary)

                    Button("清空") { viewModel.clearRecipients() }
                        .buttonStyle(.plain)
                        .font(DesignTokens.Typography.footnote)
                        .foregroundStyle(.red.opacity(0.85))
                }
            }

            if viewModel.recipients.isEmpty {
                VStack(spacing: 8) {
                    Image(systemName: "person.2.badge.plus")
                        .font(.system(size: 32, weight: .light))
                        .foregroundStyle(.tertiary)
                    Text("左侧粘贴名单或导入 TXT / CSV")
                        .font(DesignTokens.Typography.body)
                        .foregroundStyle(.secondary)
                    Text("每份 PDF 将自动嵌入对应接收人姓名与防伪追踪编号")
                        .font(DesignTokens.Typography.footnote)
                        .foregroundStyle(.tertiary)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    LazyVStack(spacing: 6) {
                        ForEach(Array(viewModel.recipients.enumerated()), id: \.element.id) { idx, item in
                            recipientRow(index: idx, item: item)
                        }
                    }
                    .padding(.vertical, 2)
                }
                .scrollIndicators(.never)
            }
        }
        .padding(16)
    }

    private func recipientRow(index: Int, item: BatchRecipient) -> some View {
        let code = String(format: "#%03d", index + 1)
        let previewWatermark = viewModel.config
            .resolvedLines(
                recipient: item.name,
                trackingCode: viewModel.config.includeTrackingCode ? code : nil
            )
            .joined(separator: " · ")

        return HStack(spacing: 10) {
            Toggle(
                "",
                isOn: Binding(
                    get: { viewModel.recipients[index].isEnabled },
                    set: {
                        viewModel.recipients[index].isEnabled = $0
                        viewModel.clampBatchPreviewIndex()
                    }
                )
            )
            .labelsHidden()
            .toggleStyle(.checkbox)

            if viewModel.config.includeTrackingCode {
                Text(code)
                    .font(DesignTokens.Typography.numeric)
                    .foregroundStyle(.tint)
                    .frame(width: 38, alignment: .leading)
            }

            VStack(alignment: .leading, spacing: 2) {
                Text(item.name)
                    .font(DesignTokens.Typography.bodyEmphasized)
                    .foregroundStyle(item.isEnabled ? .primary : .secondary)
                    .lineLimit(1)
                Text(previewWatermark)
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
            }

            Spacer()

            if viewModel.config.perRecipientPassword {
                Label("独立密码", systemImage: "key.fill")
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.orange)
            }

            Button("移除", systemImage: "xmark.circle.fill") {
                viewModel.removeRecipient(id: item.id)
            }
            .labelStyle(.iconOnly)
            .buttonStyle(.plain)
            .foregroundStyle(.tertiary)
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 7)
        .background(.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 8))
    }

    // MARK: - 底部：溯源防泄密策略勾选栏
    private var footerBar: some View {
        HStack(spacing: 20) {
            Toggle("附带追踪编号 (#001…)", isOn: $viewModel.config.includeTrackingCode)
                .toggleStyle(.checkbox)
                .font(DesignTokens.Typography.body)

            Toggle("生成分发台账 (Excel CSV)", isOn: $viewModel.config.generateAuditCSV)
                .toggleStyle(.checkbox)
                .font(DesignTokens.Typography.body)

            Toggle("一人一密（自动生成并记入台账）", isOn: $viewModel.config.perRecipientPassword)
                .toggleStyle(.checkbox)
                .font(DesignTokens.Typography.body)
                .help("为每位接收对象生成专属 6 位打开密码，并自动写入分发台账 CSV")

            Spacer()
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 12)
        .onChange(of: viewModel.config.perRecipientPassword) {
            // 开启一人一密时自动勾选台账，避免用户不知道每个人的密码
            if viewModel.config.perRecipientPassword {
                viewModel.config.generateAuditCSV = true
            }
        }
    }
}
