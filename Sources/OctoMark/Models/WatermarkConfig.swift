import Foundation

/// 不可变值类型配置，跨并发任务安全传递。
struct WatermarkConfig: Sendable, Equatable, Codable {
    // MARK: - 水印内容与附加字段（Checkbox 驱动）
    var primaryText: String = "内部资料 严禁外传"
    var includeDateField: Bool = false
    var includeSecondaryField: Bool = false
    var secondaryText: String = ""

    // MARK: - 批量分发专属防泄密溯源选项
    var includeTrackingCode: Bool = true
    var generateAuditCSV: Bool = true
    var perRecipientPassword: Bool = false

    // MARK: - 颜色与视觉样式
    var colorChoice: WatermarkColorChoice = .adaptive
    var customColor: WatermarkRGBA = .navyBlue
    var fontName: String = WatermarkFontCatalog.autoID
    var opacity: Double = 0.14
    var angleDegrees: Double = 20.0
    var fontSize: Double = 24.0
    var density: WatermarkDensity = .medium

    // MARK: - 安全与输出保护
    var flattenAntiRemoval: Bool = true
    var qualityPreset: RenderQualityPreset = .high
    var lockPermissions: Bool = true
    var allowsPrinting: Bool = true
    var openPassword: String = ""

    /// 根据可选分发对象名与追踪编号生成实际烧录的水印行列表。
    func resolvedLines(recipient: String? = nil, trackingCode: String? = nil) -> [String] {
        let trimmedBase = primaryText.trimmingCharacters(in: .whitespacesAndNewlines)
        let basePrimary: String

        if let recipient, !recipient.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            let cleanRecipient = recipient.trimmingCharacters(in: .whitespacesAndNewlines)
            if trimmedBase.contains("{对象}") {
                basePrimary = trimmedBase.replacingOccurrences(of: "{对象}", with: cleanRecipient)
            } else if trimmedBase.contains("{name}") {
                basePrimary = trimmedBase.replacingOccurrences(of: "{name}", with: cleanRecipient)
            } else if trimmedBase.isEmpty {
                basePrimary = cleanRecipient
            } else {
                basePrimary = "\(trimmedBase) · \(cleanRecipient)"
            }
        } else {
            basePrimary = trimmedBase
                .replacingOccurrences(of: "{对象}", with: "内部专阅")
                .replacingOccurrences(of: "{name}", with: "内部专阅")
        }

        var lines: [String] = []
        if !basePrimary.isEmpty {
            lines.append(String(basePrimary.prefix(120)))
        }

        var extraParts: [String] = []
        if let trackingCode, !trackingCode.isEmpty, includeTrackingCode {
            extraParts.append(trackingCode)
        }
        if includeSecondaryField {
            let sub = secondaryText.trimmingCharacters(in: .whitespacesAndNewlines)
            if !sub.isEmpty {
                extraParts.append(String(sub.prefix(120)))
            }
        }
        if includeDateField {
            let formatter = DateFormatter()
            formatter.dateFormat = "yyyy.MM.dd"
            extraParts.append(formatter.string(from: Date()))
        }
        if !extraParts.isEmpty {
            lines.append(extraParts.joined(separator: " · "))
        }
        return lines.isEmpty ? ["内部专阅"] : lines
    }
}
