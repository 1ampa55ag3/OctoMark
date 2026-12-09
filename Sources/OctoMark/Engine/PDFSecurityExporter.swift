import CoreGraphics
import Foundation
import ImageIO
import PDFKit
import Security
import UniformTypeIdentifiers

enum ExportError: LocalizedError {
    case unreadableSource
    case lockedSource
    case emptyDocument
    case emptyRecipients
    case contextCreationFailed(URL)
    case pageRenderFailed(Int)
    case imageEncodeFailed(Int)
    case commitFailed(String)
    case cancelled

    var errorDescription: String? {
        switch self {
        case .unreadableSource: "无法读取源 PDF 文件，请确认文件完整且未损坏。"
        case .lockedSource: "源 PDF 受打开密码保护，请先解锁后再加水印。"
        case .emptyDocument: "源 PDF 不包含任何页面。"
        case .emptyRecipients: "请至少保留一个已勾选的接收对象。"
        case .contextCreationFailed(let url): "无法写入目标位置：\(url.lastPathComponent)，请检查目录写入权限。"
        case .pageRenderFailed(let page): "第 \(page) 页渲染烧录失败。"
        case .imageEncodeFailed(let page): "第 \(page) 页高清编码失败。"
        case .commitFailed(let msg): "保存输出文件失败：\(msg)"
        case .cancelled: "已取消导出。"
        }
    }
}

/// 原生 PDF 像素级烧录 + AES-128 权限加密 + 批量溯源分发引擎（支持一人一密与分发台账 CSV）。
enum PDFSecurityExporter {
    static func exportSingle(
        sourceURL: URL,
        destinationURL: URL,
        config: WatermarkConfig,
        recipient: String? = nil,
        onProgress: @escaping @Sendable (ExportProgress) -> Void
    ) throws -> ExportResult {
        let startedAt = CFAbsoluteTimeGetCurrent()
        let outURL = try renderDocument(
            sourceURL: sourceURL,
            destinationURL: destinationURL,
            config: config,
            recipient: recipient,
            trackingCode: nil,
            overrideOpenPassword: nil,
            unitOffset: 0,
            totalUnits: nil,
            labelPrefix: nil,
            onProgress: onProgress
        )
        let bytes = fileSize(of: outURL)
        return ExportResult(
            outputURLs: [outURL],
            auditCSVURL: nil,
            elapsedSeconds: CFAbsoluteTimeGetCurrent() - startedAt,
            totalBytes: bytes
        )
    }

    /// 批量溯源分发：支持每份独立追踪编号（#001…）、一人一密及自动生成 UTF-8 BOM Excel 分发台账 CSV。
    static func exportBatch(
        sourceURL: URL,
        destinationDirectory: URL,
        recipients: [String],
        config: WatermarkConfig,
        onProgress: @escaping @Sendable (ExportProgress) -> Void
    ) throws -> ExportResult {
        let startedAt = CFAbsoluteTimeGetCurrent()
        guard let probeDoc = PDFDocument(url: sourceURL) else {
            throw ExportError.unreadableSource
        }
        if probeDoc.isLocked { throw ExportError.lockedSource }
        let pageCount = probeDoc.pageCount
        guard pageCount > 0 else { throw ExportError.emptyDocument }

        let cleanedRecipients = deduplicatedRecipients(from: recipients)
        guard !cleanedRecipients.isEmpty else {
            throw ExportError.emptyRecipients
        }

        let baseName = sanitizeFilename(sourceURL.deletingPathExtension().lastPathComponent, fallback: "document")
        let totalUnits = cleanedRecipients.count * pageCount
        var outputs: [URL] = []
        var ledger: [AuditLedgerEntry] = []
        var totalBytes: Int64 = 0

        let timeFormatter = DateFormatter()
        timeFormatter.dateFormat = "yyyy-MM-dd HH:mm:ss"

        for (rIndex, recipient) in cleanedRecipients.enumerated() {
            if Task.isCancelled { throw ExportError.cancelled }

            let trackingCode = config.includeTrackingCode
                ? String(format: "#%03d", rIndex + 1)
                : ""
            let individualPassword: String? = config.perRecipientPassword
                ? generateReadablePassword(length: 6)
                : nil
            let effectiveOpenPassword = individualPassword
                ?? config.openPassword.trimmingCharacters(in: .whitespacesAndNewlines)

            let safeName = sanitizeFilename(recipient, fallback: "对象\(rIndex + 1)")
            let codeSuffix = trackingCode.isEmpty ? "" : "-\(trackingCode.dropFirst())"
            let candidate = uniqueOutputURL(
                in: destinationDirectory,
                preferredBaseName: "\(baseName)-\(safeName)\(codeSuffix)",
                avoiding: sourceURL
            )

            let outURL = try renderDocument(
                sourceURL: sourceURL,
                destinationURL: candidate,
                config: config,
                recipient: recipient,
                trackingCode: trackingCode.isEmpty ? nil : trackingCode,
                overrideOpenPassword: individualPassword,
                unitOffset: rIndex * pageCount,
                totalUnits: totalUnits,
                labelPrefix: "[\(rIndex + 1)/\(cleanedRecipients.count) \(recipient)] ",
                onProgress: onProgress
            )

            outputs.append(outURL)
            totalBytes += fileSize(of: outURL)

            let resolvedWatermark = config
                .resolvedLines(recipient: recipient, trackingCode: trackingCode.isEmpty ? nil : trackingCode)
                .joined(separator: " / ")
            ledger.append(AuditLedgerEntry(
                index: rIndex + 1,
                recipient: recipient,
                trackingCode: trackingCode.isEmpty ? "-" : trackingCode,
                watermarkText: resolvedWatermark,
                fileName: outURL.lastPathComponent,
                openPassword: effectiveOpenPassword.isEmpty ? "无（直接阅读）" : effectiveOpenPassword,
                exportedAt: timeFormatter.string(from: Date())
            ))
        }

        var csvURL: URL?
        if config.generateAuditCSV && !ledger.isEmpty {
            let tsFormatter = DateFormatter()
            tsFormatter.dateFormat = "yyyyMMdd_HHmm"
            let csvTarget = destinationDirectory.appendingPathComponent(
                "\(baseName)-分发台账_\(tsFormatter.string(from: Date())).csv"
            )
            try writeAuditCSV(entries: ledger, to: csvTarget, config: config)
            csvURL = csvTarget
        }

        return ExportResult(
            outputURLs: outputs,
            auditCSVURL: csvURL,
            elapsedSeconds: CFAbsoluteTimeGetCurrent() - startedAt,
            totalBytes: totalBytes
        )
    }

    static func deduplicatedRecipients(from rawList: [String]) -> [String] {
        var seen = Set<String>()
        var result: [String] = []
        for item in rawList {
            let trimmed = item.trimmingCharacters(in: .whitespacesAndNewlines)
            if !trimmed.isEmpty && seen.insert(trimmed).inserted {
                result.append(trimmed)
            }
        }
        return result
    }

    private static func writeAuditCSV(
        entries: [AuditLedgerEntry],
        to url: URL,
        config: WatermarkConfig
    ) throws {
        let protectionSummary = [
            config.flattenAntiRemoval ? "像素烧录防去除" : "矢量水印",
            config.lockPermissions ? (config.allowsPrinting ? "AES-128禁改禁复制(可打印)" : "AES-128禁改禁复制禁打印") : "未加权限锁"
        ].joined(separator: " + ")

        var lines: [String] = [
            "序号,接收对象,追踪编号,实际水印文案,输出文件名,阅读密码,防护策略,导出时间"
        ]
        for entry in entries {
            let cols = [
                "\(entry.index)",
                csvCell(entry.recipient),
                csvCell(entry.trackingCode),
                csvCell(entry.watermarkText),
                csvCell(entry.fileName),
                csvCell(entry.openPassword),
                csvCell(protectionSummary),
                csvCell(entry.exportedAt)
            ]
            lines.append(cols.joined(separator: ","))
        }

        // UTF-8 with BOM：确保 macOS/Windows Excel 双击直接正确识别中文不乱码
        let bom = Data([0xEF, 0xBB, 0xBF])
        let body = Data((lines.joined(separator: "\r\n") + "\r\n").utf8)
        var fullData = Data()
        fullData.append(bom)
        fullData.append(body)
        try fullData.write(to: url, options: .atomic)
    }

    /// CSV 安全转义（防止逗号/换行错列，并规避表格公式注入）。
    private static func csvCell(_ raw: String) -> String {
        var val = raw
        if let first = val.first, "=+-@".contains(first) {
            val = "'" + val
        }
        let escaped = val.replacingOccurrences(of: "\"", with: "\"\"")
        return "\"\(escaped)\""
    }

    private static func renderDocument(
        sourceURL: URL,
        destinationURL: URL,
        config: WatermarkConfig,
        recipient: String?,
        trackingCode: String?,
        overrideOpenPassword: String?,
        unitOffset: Int,
        totalUnits: Int?,
        labelPrefix: String?,
        onProgress: @escaping @Sendable (ExportProgress) -> Void
    ) throws -> URL {
        guard let document = PDFDocument(url: sourceURL) else {
            throw ExportError.unreadableSource
        }
        if document.isLocked {
            throw ExportError.lockedSource
        }
        let pageCount = document.pageCount
        guard pageCount > 0 else {
            throw ExportError.emptyDocument
        }

        let finalURL: URL
        if destinationURL.standardizedFileURL == sourceURL.standardizedFileURL {
            finalURL = uniqueOutputURL(
                in: destinationURL.deletingLastPathComponent(),
                preferredBaseName: destinationURL.deletingPathExtension().lastPathComponent + "-水印版",
                avoiding: sourceURL
            )
        } else {
            finalURL = destinationURL
        }

        let parentDir = finalURL.deletingLastPathComponent()
        try FileManager.default.createDirectory(at: parentDir, withIntermediateDirectories: true)
        let tempURL = parentDir.appendingPathComponent(".octomark_tmp_\(UUID().uuidString).pdf")

        let firstSize = document.page(at: 0).map { WatermarkRenderer.displaySize(for: $0) }
            ?? CGSize(width: 595, height: 842)
        var initialBox = CGRect(origin: .zero, size: firstSize)
        let auxInfo = buildAuxiliaryInfo(
            config: config,
            sourceURL: sourceURL,
            recipient: recipient,
            overrideOpenPassword: overrideOpenPassword
        )

        guard let pdfCtx = CGContext(tempURL as CFURL, mediaBox: &initialBox, auxInfo) else {
            throw ExportError.contextCreationFailed(finalURL)
        }

        let effectiveTotal = totalUnits ?? pageCount
        let prefix = labelPrefix ?? ""
        var succeeded = false
        defer {
            if !succeeded {
                try? FileManager.default.removeItem(at: tempURL)
            }
        }

        for index in 0..<pageCount {
            if Task.isCancelled {
                pdfCtx.closePDF()
                throw ExportError.cancelled
            }

            try autoreleasepool {
                guard let page = document.page(at: index) else {
                    throw ExportError.pageRenderFailed(index + 1)
                }
                let pageSize = WatermarkRenderer.displaySize(for: page)
                var mediaBox = CGRect(origin: .zero, size: pageSize)
                let boxData = Data(bytes: &mediaBox, count: MemoryLayout<CGRect>.size)
                let pageInfo: [CFString: Any] = [
                    kCGPDFContextMediaBox: boxData as CFData
                ]

                pdfCtx.beginPDFPage(pageInfo as CFDictionary)

                if config.flattenAntiRemoval {
                    let scale = config.qualityPreset.scale(for: pageSize)
                    guard let burned = WatermarkRenderer.renderBurnedPage(
                        page,
                        scale: scale,
                        config: config,
                        recipient: recipient,
                        trackingCode: trackingCode
                    ) else {
                        pdfCtx.endPDFPage()
                        throw ExportError.pageRenderFailed(index + 1)
                    }
                    guard let jpegBacked = encodeAsJPEGBackedImage(
                        burned,
                        quality: config.qualityPreset.jpegQuality
                    ) else {
                        pdfCtx.endPDFPage()
                        throw ExportError.imageEncodeFailed(index + 1)
                    }
                    pdfCtx.draw(jpegBacked, in: mediaBox)
                } else {
                    pdfCtx.saveGState()
                    pdfCtx.concatenate(page.transform(for: .cropBox))
                    page.draw(with: .cropBox, to: pdfCtx)
                    pdfCtx.restoreGState()

                    WatermarkRenderer.drawTiledWatermark(
                        in: pdfCtx,
                        canvasSize: pageSize,
                        config: config,
                        recipient: recipient,
                        trackingCode: trackingCode
                    )
                }

                pdfCtx.endPDFPage()
            }

            onProgress(ExportProgress(
                completedUnits: unitOffset + index + 1,
                totalUnits: effectiveTotal,
                statusMessage: "\(prefix)\(index + 1) / \(pageCount) 页"
            ))
        }

        pdfCtx.closePDF()

        do {
            if FileManager.default.fileExists(atPath: finalURL.path) {
                _ = try FileManager.default.replaceItemAt(finalURL, withItemAt: tempURL)
            } else {
                try FileManager.default.moveItem(at: tempURL, to: finalURL)
            }
            succeeded = true
        } catch {
            throw ExportError.commitFailed(error.localizedDescription)
        }

        return finalURL
    }

    private static func encodeAsJPEGBackedImage(_ cgImage: CGImage, quality: CGFloat) -> CGImage? {
        let mutableData = NSMutableData()
        guard let dest = CGImageDestinationCreateWithData(
            mutableData,
            UTType.jpeg.identifier as CFString,
            1,
            nil
        ) else {
            return nil
        }

        let options: [CFString: Any] = [
            kCGImageDestinationLossyCompressionQuality: quality
        ]
        CGImageDestinationAddImage(dest, cgImage, options as CFDictionary)
        guard CGImageDestinationFinalize(dest) else {
            return nil
        }

        guard let provider = CGDataProvider(data: mutableData as CFData) else {
            return nil
        }
        return CGImage(
            jpegDataProviderSource: provider,
            decode: nil,
            shouldInterpolate: true,
            intent: .defaultIntent
        )
    }

    private static func buildAuxiliaryInfo(
        config: WatermarkConfig,
        sourceURL: URL,
        recipient: String?,
        overrideOpenPassword: String?
    ) -> CFDictionary {
        let baseTitle = sourceURL.deletingPathExtension().lastPathComponent
        let title = if let recipient, !recipient.isEmpty {
            "\(baseTitle)（\(recipient)）"
        } else {
            baseTitle
        }

        var info: [CFString: Any] = [
            kCGPDFContextTitle: title,
            kCGPDFContextCreator: "OctoMark"
        ]

        let trimmedOpenPwd = (overrideOpenPassword ?? config.openPassword)
            .trimmingCharacters(in: .whitespacesAndNewlines)

        if config.lockPermissions || !trimmedOpenPwd.isEmpty {
            let ownerPassword = generateStrongRandomPassword(length: 28)
            info[kCGPDFContextOwnerPassword] = ownerPassword
            if !trimmedOpenPwd.isEmpty {
                info[kCGPDFContextUserPassword] = trimmedOpenPwd
            }
            var permissions: CGPDFAccessPermissions = [.allowsContentAccessibility]
            if config.allowsPrinting {
                permissions.formUnion([.allowsLowQualityPrinting, .allowsHighQualityPrinting])
            }
            info[kCGPDFContextAllowsCopying] = false
            info[kCGPDFContextAllowsPrinting] = config.allowsPrinting
            info[kCGPDFContextAccessPermissions] = permissions.rawValue
            info[kCGPDFContextEncryptionKeyLength] = 128 as CFNumber
        }

        return info as CFDictionary
    }

    private static func generateStrongRandomPassword(length: Int) -> String {
        var bytes = [UInt8](repeating: 0, count: length)
        _ = SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes)
        let alphabet = Array("ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%&*")
        return String(bytes.map { alphabet[Int($0) % alphabet.count] })
    }

    /// 易读不混淆的 6 位“一人一密”打开密码（去除 0/O/1/I/l 等易混字符）。
    private static func generateReadablePassword(length: Int) -> String {
        var bytes = [UInt8](repeating: 0, count: length)
        _ = SecRandomCopyBytes(kSecRandomDefault, bytes.count, &bytes)
        let alphabet = Array("ABCDEFGHJKLMNPQRSTUVWXYZ23456789")
        return String(bytes.map { alphabet[Int($0) % alphabet.count] })
    }

    static func sanitizeFilename(_ raw: String, fallback: String = "output") -> String {
        let forbidden = CharacterSet(charactersIn: "/:\\?%*|\"<>\r\n\t")
        var cleaned = raw.components(separatedBy: forbidden).joined(separator: "_")
            .trimmingCharacters(in: CharacterSet.whitespacesAndNewlines.union(CharacterSet(charactersIn: ".")))
        if cleaned.count > 60 {
            cleaned = String(cleaned.prefix(60))
        }
        return cleaned.isEmpty ? fallback : cleaned
    }

    static func uniqueOutputURL(in dir: URL, preferredBaseName: String, avoiding sourceURL: URL) -> URL {
        var candidate = dir.appendingPathComponent("\(preferredBaseName).pdf")
        var counter = 2
        while FileManager.default.fileExists(atPath: candidate.path)
            || candidate.standardizedFileURL == sourceURL.standardizedFileURL {
            candidate = dir.appendingPathComponent("\(preferredBaseName)_\(counter).pdf")
            counter += 1
        }
        return candidate
    }

    private static func fileSize(of url: URL) -> Int64 {
        let attrs = try? FileManager.default.attributesOfItem(atPath: url.path)
        return (attrs?[.size] as? NSNumber)?.int64Value ?? 0
    }
}
