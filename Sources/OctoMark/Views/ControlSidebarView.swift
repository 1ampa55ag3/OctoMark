import AppKit
import SwiftUI

/// 原生 macOS 26+ Inspector 侧栏：
/// - 隐藏经典滚动条避免任何内容变动引起的水平跳动（.scrollIndicators(.never)）
/// - 批量分发区保持与单份模式相近的紧凑高度，通过精致 Sheet 管理完整名单/一人一密/台账
/// - 严格执行左右双基准线像素级共线对齐
struct ControlSidebarView: View {
    @Bindable var viewModel: WatermarkViewModel
    @State private var showAdvancedSecurity: Bool = false
    @Namespace private var modeSegmentNS

    var body: some View {
        VStack(spacing: 0) {
            brandHeader

            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    contentSection
                    sectionDivider
                    styleSection
                    sectionDivider
                    securitySection
                }
                .padding(.horizontal, 16)
                .padding(.top, 6)
                .padding(.bottom, 16)
            }
            .scrollIndicators(.never)
            .scrollEdgeEffectStyle(.soft, for: .all)

            sectionDivider
            SidebarExportFooterView(viewModel: viewModel)
        }
        .sheet(isPresented: $viewModel.isBatchSheetPresented) {
            BatchDistributionSheet(viewModel: viewModel)
        }
        .onChange(of: viewModel.distributionMode) {
            viewModel.handleModeSwitch()
        }
    }

    // MARK: - 侧栏顶部品牌归属
    private var brandHeader: some View {
        HStack(spacing: 8) {
            Image(nsImage: NSApp.applicationIconImage)
                .resizable()
                .interpolation(.high)
                .frame(width: 24, height: 24)

            Text("OctoMark")
                .font(.system(size: 14, weight: .semibold))

            Spacer()
        }
        .padding(.horizontal, 16)
        .padding(.top, 4)
        .padding(.bottom, 10)
    }

    // MARK: - 一、水印内容（切换单份/批量时高度紧凑稳定，绝不撑出滚动条跳动）
    private var contentSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .firstTextBaseline) {
                Text("水印内容")
                    .font(DesignTokens.Typography.sectionTitle)
                Spacer()
                if viewModel.distributionMode == .batch {
                    Text("\(viewModel.enabledRecipientNames.count) 份")
                        .font(DesignTokens.Typography.numeric)
                        .foregroundStyle(.tint)
                        .contentTransition(.numericText())
                }
            }

            HStack(spacing: 2) {
                ForEach(DistributionMode.allCases) { mode in
                    let isSelected = viewModel.distributionMode == mode
                    Button {
                        withAnimation(DesignTokens.snappySpring) {
                            viewModel.distributionMode = mode
                        }
                    } label: {
                        Text(mode.label)
                            .font(DesignTokens.Typography.bodyEmphasized)
                            .foregroundStyle(isSelected ? .white : .primary)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 5)
                            .background {
                                if isSelected {
                                    RoundedRectangle(cornerRadius: 7)
                                        .fill(Color.accentColor)
                                        .matchedGeometryEffect(id: "modeThumb", in: modeSegmentNS)
                                }
                            }
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(2)
            .background(.primary.opacity(0.07), in: RoundedRectangle(cornerRadius: 9))

            VStack(alignment: .leading, spacing: 5) {
                Text(viewModel.distributionMode == .batch ? "模板（{对象} 自动替换）" : "主文案")
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.secondary)

                TextField("内部资料 严禁外传", text: $viewModel.config.primaryText)
                    .textFieldStyle(.roundedBorder)
                    .font(DesignTokens.Typography.body)
            }

            if viewModel.distributionMode == .batch {
                VStack(alignment: .leading, spacing: 8) {
                    // 紧凑名单摘要条：点击打开专业批量工作台（智能粘贴/CSV/常用组/一人一密/台账）
                    HStack(spacing: 8) {
                        let count = viewModel.enabledRecipientNames.count
                        VStack(alignment: .leading, spacing: 2) {
                            Text(count > 0 ? "已选 \(count) 位接收对象" : "尚未添加分发名单")
                                .font(DesignTokens.Typography.bodyEmphasized)
                            Text(batchCapabilitySummary)
                                .font(DesignTokens.Typography.footnote)
                                .foregroundStyle(.secondary)
                                .lineLimit(1)
                        }
                        Spacer(minLength: 4)
                        Button("管理名单") {
                            viewModel.isBatchSheetPresented = true
                        }
                        .buttonStyle(.glass)
                        .controlSize(.small)
                    }
                    .padding(.horizontal, 10)
                    .padding(.vertical, 8)
                    .background(.primary.opacity(0.045), in: RoundedRectangle(cornerRadius: 9))

                    if !viewModel.enabledRecipientNames.isEmpty {
                        HStack(alignment: .center) {
                            Text("预览对象")
                                .font(DesignTokens.Typography.body)
                                .foregroundStyle(.secondary)
                            Spacer()
                            Picker("预览对象", selection: $viewModel.batchPreviewIndex) {
                                ForEach(Array(viewModel.enabledRecipientNames.enumerated()), id: \.offset) { idx, name in
                                    Text(name).tag(idx)
                                }
                            }
                            .labelsHidden()
                            .controlSize(.small)
                            .fixedSize()
                        }
                    }
                }
            }

            HStack(spacing: 18) {
                Toggle("附带日期", isOn: $viewModel.config.includeDateField)
                    .toggleStyle(.checkbox)
                    .font(DesignTokens.Typography.body)

                Toggle("副行备注", isOn: $viewModel.config.includeSecondaryField)
                    .toggleStyle(.checkbox)
                    .font(DesignTokens.Typography.body)

                Spacer()
            }
            .padding(.top, 2)

            if viewModel.config.includeSecondaryField {
                TextField("副行文字，例如：请勿外传", text: $viewModel.config.secondaryText)
                    .textFieldStyle(.roundedBorder)
                    .font(DesignTokens.Typography.body)
            }
        }
    }

    private var batchCapabilitySummary: String {
        var tags: [String] = []
        if viewModel.config.includeTrackingCode { tags.append("追踪编号") }
        if viewModel.config.perRecipientPassword { tags.append("一人一密") }
        if viewModel.config.generateAuditCSV { tags.append("分发台账") }
        return tags.isEmpty ? "粘贴 / 导入 CSV / 常用组" : tags.joined(separator: " · ")
    }

    // MARK: - 二、样式与排版（全元素左右精准共线对齐）
    private var styleSection: some View {
        VStack(alignment: .leading, spacing: 11) {
            HStack(alignment: .firstTextBaseline) {
                Text("样式与排版")
                    .font(DesignTokens.Typography.sectionTitle)
                Spacer()
                Button("重置", action: viewModel.resetAppearance)
                    .buttonStyle(.plain)
                    .font(DesignTokens.Typography.footnote)
                    .foregroundStyle(.secondary)
            }

            HStack(alignment: .center, spacing: 0) {
                Text("颜色")
                    .font(DesignTokens.Typography.body)

                Spacer()

                HStack(spacing: 7) {
                    ForEach(WatermarkColorChoice.presets) { choice in
                        colorSwatchButton(for: choice)
                    }

                    CustomColorDotButton(
                        isSelected: viewModel.config.colorChoice == .custom,
                        currentColor: viewModel.config.customColor.swiftUIColor
                    ) { nsColor in
                        if let rgb = nsColor.usingColorSpace(.deviceRGB) {
                            viewModel.config.customColor = WatermarkRGBA(
                                red: Double(rgb.redComponent),
                                green: Double(rgb.greenComponent),
                                blue: Double(rgb.blueComponent)
                            )
                            viewModel.config.colorChoice = .custom
                        }
                    }
                }
            }

            HStack(alignment: .center) {
                Text("字体")
                    .font(DesignTokens.Typography.body)
                Spacer()
                Picker("字体", selection: $viewModel.config.fontName) {
                    ForEach(viewModel.availableFonts) { opt in
                        Text(opt.label).tag(opt.id)
                    }
                }
                .labelsHidden()
                .controlSize(.small)
                .fixedSize()
            }

            smoothSliderRow(
                title: "透明度",
                valueText: "\(Int((viewModel.config.opacity * 100).rounded()))%",
                value: $viewModel.config.opacity,
                range: 0.04...0.45
            )

            smoothSliderRow(
                title: "字号",
                valueText: "\(Int(viewModel.config.fontSize.rounded())) pt",
                value: $viewModel.config.fontSize,
                range: 14...48
            )

            smoothSliderRow(
                title: "角度",
                valueText: "\(Int(viewModel.config.angleDegrees.rounded()))°",
                value: $viewModel.config.angleDegrees,
                range: -45...45
            )

            HStack(alignment: .center) {
                Text("疏密")
                    .font(DesignTokens.Typography.body)
                Spacer()
                Picker("疏密", selection: $viewModel.config.density) {
                    ForEach(WatermarkDensity.allCases) { density in
                        Text(density.label).tag(density)
                    }
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .fixedSize()
            }
        }
    }

    // MARK: - 三、安全与输出
    private var securitySection: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("安全与输出")
                .font(DesignTokens.Typography.sectionTitle)

            switchRow(
                title: "防去除烧录",
                isOn: $viewModel.config.flattenAntiRemoval,
                help: "将水印融进页面像素，消除独立图层与文字对象"
            )

            switchRow(
                title: "权限加密锁",
                isOn: $viewModel.config.lockPermissions,
                help: "AES-128 加密锁，禁止编辑、批注与复制提取"
            )

            if viewModel.config.lockPermissions {
                Toggle("允许打印", isOn: $viewModel.config.allowsPrinting)
                    .toggleStyle(.checkbox)
                    .font(DesignTokens.Typography.body)
            }

            DisclosureGroup("高级选项", isExpanded: $showAdvancedSecurity) {
                VStack(alignment: .leading, spacing: 10) {
                    VStack(alignment: .leading, spacing: 4) {
                        Text(viewModel.distributionMode == .batch && viewModel.config.perRecipientPassword
                             ? "已开启「一人一密」（优先使用独立随机密码）"
                             : "统一打开密码（留空免密直看）")
                            .font(DesignTokens.Typography.footnote)
                            .foregroundStyle(.secondary)
                        SecureField("选填", text: $viewModel.config.openPassword)
                            .textFieldStyle(.roundedBorder)
                            .font(DesignTokens.Typography.body)
                            .disabled(viewModel.distributionMode == .batch && viewModel.config.perRecipientPassword)
                    }

                    if viewModel.config.flattenAntiRemoval {
                        HStack(alignment: .center) {
                            Text("输出画质")
                                .font(DesignTokens.Typography.body)
                            Spacer()
                            Picker("输出画质", selection: $viewModel.config.qualityPreset) {
                                ForEach(RenderQualityPreset.allCases) { preset in
                                    Text(preset.label).tag(preset)
                                }
                            }
                            .pickerStyle(.segmented)
                            .labelsHidden()
                            .fixedSize()
                        }
                    }
                }
                .padding(.top, 8)
            }
            .font(DesignTokens.Typography.body)
            .foregroundStyle(.secondary)
        }
    }

    private func switchRow(title: String, isOn: Binding<Bool>, help: String) -> some View {
        HStack(alignment: .center) {
            Text(title)
                .font(DesignTokens.Typography.body)
            Spacer()
            Toggle(title, isOn: isOn)
                .labelsHidden()
                .toggleStyle(.switch)
                .controlSize(.small)
        }
        .help(help)
    }

    private func colorSwatchButton(for choice: WatermarkColorChoice) -> some View {
        let isSelected = viewModel.config.colorChoice == choice
        return Button {
            withAnimation(DesignTokens.snappySpring) {
                viewModel.config.colorChoice = choice
            }
        } label: {
            ZStack {
                if choice == .adaptive {
                    Circle()
                        .fill(
                            LinearGradient(
                                stops: [
                                    .init(color: .white, location: 0.48),
                                    .init(color: Color(red: 0.14, green: 0.25, blue: 0.48), location: 0.52)
                                ],
                                startPoint: .topLeading,
                                endPoint: .bottomTrailing
                            )
                        )
                } else {
                    Circle()
                        .fill(choice.swatchColor)
                }
            }
            .frame(width: 18, height: 18)
            .overlay(
                Circle()
                    .strokeBorder(.primary.opacity(0.18), lineWidth: 0.75)
            )
            .padding(2)
            .overlay(
                Circle()
                    .strokeBorder(isSelected ? Color.accentColor : Color.clear, lineWidth: 1.8)
            )
        }
        .buttonStyle(.plain)
        .help(choice.label)
        .accessibilityLabel(choice.label)
    }

    private var sectionDivider: some View {
        Rectangle()
            .fill(.primary.opacity(0.07))
            .frame(height: 1)
    }

    private func smoothSliderRow(
        title: String,
        valueText: String,
        value: Binding<Double>,
        range: ClosedRange<Double>
    ) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .firstTextBaseline) {
                Text(title)
                    .font(DesignTokens.Typography.body)
                Spacer()
                Text(valueText)
                    .font(DesignTokens.Typography.numeric)
                    .foregroundStyle(.secondary)
                    .contentTransition(.numericText())
                    .multilineTextAlignment(.trailing)
            }
            Slider(value: value, in: range)
                .controlSize(.small)
        }
    }
}
