import Foundation

/// 导出进度更新快照。
struct ExportProgress: Sendable {
    let completedUnits: Int
    let totalUnits: Int
    let statusMessage: String

    var fraction: Double {
        guard totalUnits > 0 else { return 0 }
        return min(max(Double(completedUnits) / Double(totalUnits), 0), 1)
    }
}

/// 单份批量分发台账记录。
struct AuditLedgerEntry: Sendable {
    let index: Int
    let recipient: String
    let trackingCode: String
    let watermarkText: String
    let fileName: String
    let openPassword: String
    let exportedAt: String
}

/// 导出完成后的结果汇总。
struct ExportResult: Sendable {
    let outputURLs: [URL]
    let auditCSVURL: URL?
    let elapsedSeconds: Double
    let totalBytes: Int64

    var primaryRevealURL: URL? {
        outputURLs.first
    }

    var formattedSize: String {
        ByteCountFormatter.string(fromByteCount: totalBytes, countStyle: .file)
    }
}
