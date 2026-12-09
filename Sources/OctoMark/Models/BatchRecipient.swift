import Foundation

/// 单个批量分发接收对象。
struct BatchRecipient: Identifiable, Hashable, Codable, Sendable {
    var id: UUID = UUID()
    var name: String
    var isEnabled: Bool = true
}

/// 可持久化的常用分发名单组（方便高频重复发给同一批对象）。
struct RecipientPresetGroup: Identifiable, Hashable, Codable, Sendable {
    var id: UUID = UUID()
    var title: String
    var names: [String]
}

/// 智能名单解析器：支持 Excel 粘贴、换行、逗号、顿号、分号、制表符及序号清洗。
enum RecipientParser {
    static func parse(_ rawText: String) -> [String] {
        // 先按行切分，如果单行内含顿号/逗号/分号且不是制表符两列，则进一步拆分
        let rawLines = rawText.components(separatedBy: .newlines)
        var tokens: [String] = []

        for line in rawLines {
            let trimmed = line.trimmingCharacters(in: .whitespacesAndNewlines)
            if trimmed.isEmpty { continue }

            // Excel 多列粘贴（含 Tab）：合并为“部门 姓名”形式，保留完整辨识度
            if trimmed.contains("\t") {
                let cols = trimmed
                    .components(separatedBy: "\t")
                    .map { $0.trimmingCharacters(in: .whitespaces) }
                    .filter { !$0.isEmpty }
                if !cols.isEmpty {
                    tokens.append(cols.joined(separator: " "))
                }
                continue
            }

            // 兼容顿号、中英文逗号、分号批量粘贴
            let separators = CharacterSet(charactersIn: "、,，;；")
            let pieces = trimmed.components(separatedBy: separators)
            tokens.append(contentsOf: pieces)
        }

        var seen = Set<String>()
        var result: [String] = []
        for token in tokens {
            let cleaned = stripLeadingIndex(token)
            if !cleaned.isEmpty && seen.insert(cleaned).inserted {
                result.append(cleaned)
            }
        }
        return result
    }

    /// 去除微信接龙或序号列表常见前缀（如 "1. "、"02、"、"(3) "、"① "）。
    private static func stripLeadingIndex(_ input: String) -> String {
        var s = input.trimmingCharacters(in: .whitespacesAndNewlines)
        let pattern = #"^(?:[\(（]?\d{1,3}[\)）]?[\.\、\)\s]+|[①②③④⑤⑥⑦⑧⑨⑩]\s*)"#
        if let range = s.range(of: pattern, options: .regularExpression) {
            s.removeSubrange(range)
        }
        return s.trimmingCharacters(in: .whitespacesAndNewlines)
    }
}

/// 常用名单组本地持久化仓库（纯本地 UserDefaults，零网络上传）。
enum RecipientPresetStore {
    private static let storageKey = "cn.octocraft.octomark.recipient_presets.v1"

    static func load() -> [RecipientPresetGroup] {
        guard let data = UserDefaults.standard.data(forKey: storageKey),
              let groups = try? JSONDecoder().decode([RecipientPresetGroup].self, from: data) else {
            return []
        }
        return groups
    }

    static func save(_ groups: [RecipientPresetGroup]) {
        if let data = try? JSONEncoder().encode(groups) {
            UserDefaults.standard.set(data, forKey: storageKey)
        }
    }
}
