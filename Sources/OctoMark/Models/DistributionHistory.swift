import Foundation

/// 本地离线分发历史记录项（不保存明文打开密码）。
struct DistributionHistoryEntry: Identifiable, Codable, Sendable, Equatable {
    var id: UUID = UUID()
    var timestamp: Date = Date()
    var sourceName: String
    var sourcePath: String
    var mode: DistributionMode
    var recipients: [String]
    var watermarkPreview: String
    var outputPaths: [String]
    var auditCSVPath: String?
    var totalBytes: Int64
    var perRecipientPassword: Bool
    var config: WatermarkConfig

    var primaryRevealURL: URL? {
        if let csv = auditCSVPath, !csv.isEmpty {
            return URL(fileURLWithPath: csv)
        }
        if let first = outputPaths.first, !first.isEmpty {
            return URL(fileURLWithPath: first)
        }
        return nil
    }

    var formattedSize: String {
        ByteCountFormatter.string(fromByteCount: totalBytes, countStyle: .file)
    }

    var formattedTimestamp: String {
        let f = DateFormatter()
        f.dateFormat = "yyyy.MM.dd HH:mm"
        return f.string(from: timestamp)
    }
}

/// 纯离线 JSON 历史记录持久化（保存于 ~/Library/Application Support/OctoMark/history.json）。
enum DistributionHistoryStore {
    private static let maxEntries = 100

    private static var storeURL: URL? {
        guard let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first else {
            return nil
        }
        return base.appendingPathComponent("OctoMark", isDirectory: true)
            .appendingPathComponent("history.json")
    }

    static func load() -> [DistributionHistoryEntry] {
        guard let url = storeURL,
              let data = try? Data(contentsOf: url),
              let decoded = try? JSONDecoder().decode([DistributionHistoryEntry].self, from: data)
        else {
            return []
        }
        return decoded
    }

    static func save(_ entries: [DistributionHistoryEntry]) {
        guard let url = storeURL else { return }
        let trimmed = Array(entries.prefix(maxEntries))
        do {
            try FileManager.default.createDirectory(
                at: url.deletingLastPathComponent(),
                withIntermediateDirectories: true
            )
            let encoder = JSONEncoder()
            encoder.outputFormatting = [.prettyPrinted, .sortedKeys]
            let data = try encoder.encode(trimmed)
            try data.write(to: url, options: .atomic)
        } catch {
            // 历史写入失败不阻塞正常导出
        }
    }
}
