import AppKit
import Foundation
import Observation
import PDFKit
import SwiftUI
import UniformTypeIdentifiers

@MainActor
@Observable
final class WatermarkViewModel {
    // MARK: - 源文档状态
    var sourceURL: URL?
    var pageCount: Int = 0
    var currentPageIndex: Int = 0
    var sourceFileSizeText: String = ""
    var currentPageSizeText: String = ""
    var currentPageLogicalSize: CGSize = CGSize(width: 595, height: 842)

    // MARK: - 水印与批量分发状态
    var distributionMode: DistributionMode = .single
    var config: WatermarkConfig = WatermarkConfig()

    /// 结构化接收对象列表（支持单条勾选、删除、粘贴导入、CSV 导入与常用组复用）
    var recipients: [BatchRecipient] = []
    var savedPresetGroups: [RecipientPresetGroup] = RecipientPresetStore.load()
    var batchPreviewIndex: Int = 0
    var isBatchSheetPresented: Bool = false

    // MARK: - 字体目录与本地分发历史
    let availableFonts: [WatermarkFontOption] = WatermarkFontCatalog.availableOptions
    var history: [DistributionHistoryEntry] = DistributionHistoryStore.load()
    var isHistorySheetPresented: Bool = false

    // MARK: - 零闪烁底页缓存
    var basePageImage: NSImage?
    var previewZoom: CGFloat = 1.0

    // MARK: - 导出与状态反馈
    var isExporting: Bool = false
    var exportProgress: ExportProgress?
    var lastResult: ExportResult?
    var errorMessage: String?
    var exportSuccessPulse: Int = 0

    private var loadedDocument: PDFDocument?
    private var pageCache: [Int: (image: NSImage, logicalSize: CGSize)] = [:]
    private var pageLoadTask: Task<Void, Never>?
    private var exportTask: Task<Void, Never>?

    var enabledRecipientNames: [String] {
        PDFSecurityExporter.deduplicatedRecipients(
            from: recipients.filter(\.isEnabled).map(\.name)
        )
    }

    var activePreviewRecipient: String? {
        guard distributionMode == .batch else { return nil }
        let list = enabledRecipientNames
        guard !list.isEmpty else { return "示例对象" }
        let safeIndex = min(max(batchPreviewIndex, 0), list.count - 1)
        return list[safeIndex]
    }

    var activePreviewTrackingCode: String? {
        guard distributionMode == .batch, config.includeTrackingCode else { return nil }
        let list = enabledRecipientNames
        let safeIndex = list.isEmpty ? 0 : min(max(batchPreviewIndex, 0), list.count - 1)
        return String(format: "#%03d", safeIndex + 1)
    }

    var canExport: Bool {
        guard sourceURL != nil, pageCount > 0, !isExporting else { return false }
        if distributionMode == .batch {
            return !enabledRecipientNames.isEmpty
        }
        return true
    }

    var documentWindowTitle: String {
        sourceURL?.lastPathComponent ?? ""
    }

    var documentWindowSubtitle: String {
        guard sourceURL != nil else { return "" }
        var parts = ["\(pageCount) 页", sourceFileSizeText]
        if !currentPageSizeText.isEmpty {
            parts.append(currentPageSizeText)
        }
        return parts.joined(separator: " · ")
    }

    // MARK: - 批量名单管理能力
    @discardableResult
    func appendRecipients(fromRawText rawText: String) -> Int {
        let parsed = RecipientParser.parse(rawText)
        guard !parsed.isEmpty else { return 0 }
        let existing = Set(recipients.map { $0.name })
        var added = 0
        for name in parsed where !existing.contains(name) {
            recipients.append(BatchRecipient(name: name, isEnabled: true))
            added += 1
        }
        clampBatchPreviewIndex()
        return added
    }

    @discardableResult
    func pasteRecipientsFromClipboard() -> Int {
        guard let str = NSPasteboard.general.string(forType: .string) else { return 0 }
        return appendRecipients(fromRawText: str)
    }

    func importRecipientsFromFile() {
        let panel = NSOpenPanel()
        panel.title = "导入分发名单（TXT / CSV）"
        panel.allowedContentTypes = [.plainText, .commaSeparatedText, .tabSeparatedText]
        panel.allowsMultipleSelection = false
        panel.canChooseDirectories = false
        guard panel.runModal() == .OK, let url = panel.url else { return }

        if let content = (try? String(contentsOf: url, encoding: .utf8))
            ?? (try? String(contentsOf: url, encoding: .utf16)) {
            let cleaned = content.replacingOccurrences(of: "\u{FEFF}", with: "")
            _ = appendRecipients(fromRawText: cleaned)
        }
    }

    func removeRecipient(id: UUID) {
        recipients.removeAll { $0.id == id }
        clampBatchPreviewIndex()
    }

    func clearRecipients() {
        recipients.removeAll()
        batchPreviewIndex = 0
    }

    func toggleAllRecipients(_ enabled: Bool) {
        for idx in recipients.indices {
            recipients[idx].isEnabled = enabled
        }
        clampBatchPreviewIndex()
    }

    func saveCurrentAsPresetGroup(title: String) {
        let cleanTitle = title.trimmingCharacters(in: .whitespacesAndNewlines)
        let names = enabledRecipientNames
        guard !cleanTitle.isEmpty, !names.isEmpty else { return }
        if let existingIdx = savedPresetGroups.firstIndex(where: { $0.title == cleanTitle }) {
            savedPresetGroups[existingIdx].names = names
        } else {
            savedPresetGroups.insert(RecipientPresetGroup(title: cleanTitle, names: names), at: 0)
        }
        RecipientPresetStore.save(savedPresetGroups)
    }

    func applyPresetGroup(_ group: RecipientPresetGroup) {
        recipients = group.names.map { BatchRecipient(name: $0, isEnabled: true) }
        batchPreviewIndex = 0
    }

    func deletePresetGroup(id: UUID) {
        savedPresetGroups.removeAll { $0.id == id }
        RecipientPresetStore.save(savedPresetGroups)
    }

    func clampBatchPreviewIndex() {
        let count = enabledRecipientNames.count
        if count == 0 {
            batchPreviewIndex = 0
        } else if batchPreviewIndex >= count {
            batchPreviewIndex = count - 1
        }
    }

    // MARK: - 打开与导航
    func openDocumentPicker() {
        guard !isExporting else {
            errorMessage = "正在导出中，请先等待完成或取消当前导出。"
            return
        }
        let panel = NSOpenPanel()
        panel.title = "选择要添加水印的 PDF 文档"
        panel.allowedContentTypes = [.pdf]
        panel.allowsMultipleSelection = false
        panel.canChooseDirectories = false
        if panel.runModal() == .OK, let url = panel.url {
            loadPDF(from: url)
        }
    }

    func loadPDF(from url: URL) {
        guard !isExporting else {
            errorMessage = "正在导出中，请先等待完成或取消后再切换文档。"
            return
        }
        errorMessage = nil
        lastResult = nil

        guard url.pathExtension.lowercased() == "pdf" else {
            withAnimation(DesignTokens.snappySpring) {
                errorMessage = "请选择标准 .pdf 格式文件。"
            }
            return
        }
        guard FileManager.default.isReadableFile(atPath: url.path) else {
            withAnimation(DesignTokens.snappySpring) {
                errorMessage = "无法读取该文件，请检查访问权限。"
            }
            return
        }
        guard let doc = PDFDocument(url: url) else {
            withAnimation(DesignTokens.snappySpring) {
                errorMessage = "PDF 文件已损坏或格式不受支持。"
            }
            return
        }
        if doc.isLocked {
            withAnimation(DesignTokens.snappySpring) {
                errorMessage = "该 PDF 受打开密码保护，请先解锁后再加水印。"
            }
            return
        }
        guard doc.pageCount > 0 else {
            withAnimation(DesignTokens.snappySpring) {
                errorMessage = "该 PDF 不包含任何页面。"
            }
            return
        }

        pageLoadTask?.cancel()
        pageCache.removeAll()

        sourceURL = url
        loadedDocument = doc
        pageCount = doc.pageCount
        currentPageIndex = 0
        previewZoom = 1.0

        let bytes = (try? FileManager.default.attributesOfItem(atPath: url.path)[.size] as? NSNumber)?.int64Value ?? 0
        sourceFileSizeText = ByteCountFormatter.string(fromByteCount: bytes, countStyle: .file)
        loadBasePage(at: 0)
    }

    func goToPreviousPage() {
        guard currentPageIndex > 0 else { return }
        currentPageIndex -= 1
        loadBasePage(at: currentPageIndex)
    }

    func goToNextPage() {
        guard currentPageIndex + 1 < pageCount else { return }
        currentPageIndex += 1
        loadBasePage(at: currentPageIndex)
    }

    func zoomIn() {
        withAnimation(DesignTokens.snappySpring) {
            previewZoom = min(previewZoom + 0.35, 2.75)
        }
    }

    func zoomOut() {
        withAnimation(DesignTokens.snappySpring) {
            previewZoom = max(previewZoom - 0.35, 1.0)
        }
    }

    func resetZoom() {
        withAnimation(DesignTokens.snappySpring) {
            previewZoom = 1.0
        }
    }

    func resetAppearance() {
        withAnimation(DesignTokens.snappySpring) {
            config.colorChoice = .adaptive
            config.fontName = WatermarkFontCatalog.autoID
            config.opacity = 0.14
            config.angleDegrees = 20
            config.fontSize = 24
            config.density = .medium
        }
    }

    // MARK: - 分发历史记录维护
    func recordHistory(
        sourceURL: URL,
        mode: DistributionMode,
        recipients: [String],
        config: WatermarkConfig,
        result: ExportResult
    ) {
        var safeConfig = config
        safeConfig.openPassword = ""

        let sampleRecipient = mode == .batch ? recipients.first : nil
        let sampleCode = (mode == .batch && config.includeTrackingCode) ? "#001" : nil
        let preview = config.resolvedLines(recipient: sampleRecipient, trackingCode: sampleCode)
            .joined(separator: " · ")

        let entry = DistributionHistoryEntry(
            sourceName: sourceURL.lastPathComponent,
            sourcePath: sourceURL.path,
            mode: mode,
            recipients: recipients,
            watermarkPreview: preview,
            outputPaths: result.outputURLs.map(\.path),
            auditCSVPath: result.auditCSVURL?.path,
            totalBytes: result.totalBytes,
            perRecipientPassword: mode == .batch && config.perRecipientPassword,
            config: safeConfig
        )
        history.insert(entry, at: 0)
        DistributionHistoryStore.save(history)
    }

    func applyHistoryEntry(_ entry: DistributionHistoryEntry) {
        withAnimation(DesignTokens.snappySpring) {
            distributionMode = entry.mode
            config = entry.config
            if entry.mode == .batch && !entry.recipients.isEmpty {
                recipients = entry.recipients.map { BatchRecipient(name: $0, isEnabled: true) }
                batchPreviewIndex = 0
            }
            isHistorySheetPresented = false
        }
    }

    func deleteHistoryEntry(_ entry: DistributionHistoryEntry) {
        history.removeAll { $0.id == entry.id }
        DistributionHistoryStore.save(history)
    }

    func clearHistory() {
        history.removeAll()
        DistributionHistoryStore.save(history)
    }

    func revealHistoryEntry(_ entry: DistributionHistoryEntry) {
        var urls: [URL] = []
        if let csv = entry.auditCSVPath, FileManager.default.fileExists(atPath: csv) {
            urls.append(URL(fileURLWithPath: csv))
        }
        for path in entry.outputPaths where FileManager.default.fileExists(atPath: path) {
            urls.append(URL(fileURLWithPath: path))
        }
        if !urls.isEmpty {
            NSWorkspace.shared.activateFileViewerSelecting(urls)
        } else if let first = entry.primaryRevealURL {
            NSWorkspace.shared.activateFileViewerSelecting([first.deletingLastPathComponent()])
        }
    }

    func handleModeSwitch() {
        if distributionMode == .batch && !config.primaryText.contains("{对象}") && config.primaryText == "内部资料 严禁外传" {
            config.primaryText = "仅供 {对象} 内部专阅"
        } else if distributionMode == .single && config.primaryText == "仅供 {对象} 内部专阅" {
            config.primaryText = "内部资料 严禁外传"
        }
        clampBatchPreviewIndex()
    }

    func clearStatusBanner() {
        withAnimation(DesignTokens.snappySpring) {
            lastResult = nil
            errorMessage = nil
        }
    }

    // MARK: - 底页缓存加载（零闪烁）
    private func loadBasePage(at index: Int) {
        updatePageMeta(at: index)

        if let cached = pageCache[index] {
            currentPageLogicalSize = cached.logicalSize
            basePageImage = cached.image
            return
        }

        guard let url = sourceURL else { return }
        pageLoadTask?.cancel()
        pageLoadTask = Task { [weak self] in
            let rendered: (CGImage, CGSize)? = await Task.detached(priority: .userInitiated) {
                guard let doc = PDFDocument(url: url),
                      !doc.isLocked,
                      index < doc.pageCount,
                      let page = doc.page(at: index) else {
                    return nil
                }
                let size = WatermarkRenderer.displaySize(for: page)
                let previewScale = min(max(2200.0 / max(size.width, size.height, 1), 0.9), 2.2)
                guard let cg = WatermarkRenderer.renderBasePage(page, scale: previewScale) else {
                    return nil
                }
                return (cg, size)
            }.value

            guard !Task.isCancelled, let self, let (cg, logicalSize) = rendered else { return }
            let nsImg = NSImage(cgImage: cg, size: NSSize(width: cg.width, height: cg.height))

            if self.pageCache.count >= 8, let staleKey = self.pageCache.keys.first(where: { $0 != index }) {
                self.pageCache.removeValue(forKey: staleKey)
            }
            self.pageCache[index] = (nsImg, logicalSize)

            if self.currentPageIndex == index {
                self.currentPageLogicalSize = logicalSize
                self.basePageImage = nsImg
            }
        }
    }

    private func updatePageMeta(at index: Int) {
        guard let page = loadedDocument?.page(at: index) else {
            currentPageSizeText = ""
            return
        }
        let size = WatermarkRenderer.displaySize(for: page)
        currentPageLogicalSize = size
        currentPageSizeText = "\(Int(size.width.rounded())) × \(Int(size.height.rounded())) pt"
    }

    // MARK: - 导出单份 / 批量分发
    func startExportFlow() {
        guard let sourceURL, canExport else { return }
        withAnimation(DesignTokens.snappySpring) {
            errorMessage = nil
            lastResult = nil
        }

        switch distributionMode {
        case .single:
            let panel = NSSavePanel()
            panel.title = "导出水印 PDF"
            panel.allowedContentTypes = [.pdf]
            panel.directoryURL = sourceURL.deletingLastPathComponent()
            let base = sourceURL.deletingPathExtension().lastPathComponent
            let ts = Self.compactTimestamp()
            panel.nameFieldStringValue = "\(base)-水印版_\(ts).pdf"
            panel.canCreateDirectories = true

            if panel.runModal() == .OK, let destURL = panel.url {
                runSingleExport(sourceURL: sourceURL, destinationURL: destURL)
            }

        case .batch:
            let names = enabledRecipientNames
            guard !names.isEmpty else {
                isBatchSheetPresented = true
                return
            }
            let panel = NSOpenPanel()
            panel.title = "选择导出目录（生成 \(names.count) 份专属水印 PDF\(config.generateAuditCSV ? " + 分发台账" : "")）"
            panel.prompt = "导出到此目录"
            panel.directoryURL = sourceURL.deletingLastPathComponent()
            panel.canChooseFiles = false
            panel.canChooseDirectories = true
            panel.canCreateDirectories = true
            panel.allowsMultipleSelection = false

            if panel.runModal() == .OK, let dirURL = panel.url {
                runBatchExport(sourceURL: sourceURL, directoryURL: dirURL, recipients: names)
            }
        }
    }

    func cancelExport() {
        exportTask?.cancel()
    }

    func revealLastExportInFinder() {
        guard let result = lastResult else { return }
        var urls = result.outputURLs
        if let csv = result.auditCSVURL {
            urls.insert(csv, at: 0)
        }
        guard !urls.isEmpty else { return }
        NSWorkspace.shared.activateFileViewerSelecting(urls)
    }

    private func runSingleExport(sourceURL: URL, destinationURL: URL) {
        let snapshotConfig = config
        let reportProgress: @Sendable (ExportProgress) -> Void = { [weak self] progress in
            Task { @MainActor in
                self?.exportProgress = progress
            }
        }
        withAnimation(DesignTokens.snappySpring) {
            isExporting = true
            exportProgress = ExportProgress(completedUnits: 0, totalUnits: pageCount, statusMessage: "准备导出…")
        }

        exportTask = Task { [weak self] in
            do {
                let result = try await Task.detached(priority: .userInitiated) {
                    try PDFSecurityExporter.exportSingle(
                        sourceURL: sourceURL,
                        destinationURL: destinationURL,
                        config: snapshotConfig,
                        recipient: nil,
                        onProgress: reportProgress
                    )
                }.value

                await MainActor.run {
                    withAnimation(DesignTokens.snappySpring) {
                        self?.isExporting = false
                        self?.exportProgress = nil
                        self?.lastResult = result
                        self?.exportSuccessPulse += 1
                    }
                    self?.recordHistory(
                        sourceURL: sourceURL,
                        mode: .single,
                        recipients: [],
                        config: snapshotConfig,
                        result: result
                    )
                }
            } catch ExportError.cancelled {
                await MainActor.run {
                    withAnimation(DesignTokens.snappySpring) {
                        self?.isExporting = false
                        self?.exportProgress = nil
                    }
                }
            } catch {
                await MainActor.run {
                    withAnimation(DesignTokens.snappySpring) {
                        self?.isExporting = false
                        self?.exportProgress = nil
                        self?.errorMessage = error.localizedDescription
                    }
                }
            }
        }
    }

    private func runBatchExport(sourceURL: URL, directoryURL: URL, recipients: [String]) {
        let snapshotConfig = config
        let reportProgress: @Sendable (ExportProgress) -> Void = { [weak self] progress in
            Task { @MainActor in
                self?.exportProgress = progress
            }
        }
        withAnimation(DesignTokens.snappySpring) {
            isExporting = true
            exportProgress = ExportProgress(
                completedUnits: 0,
                totalUnits: recipients.count * max(pageCount, 1),
                statusMessage: "准备批量导出 \(recipients.count) 份…"
            )
        }

        exportTask = Task { [weak self] in
            do {
                let result = try await Task.detached(priority: .userInitiated) {
                    try PDFSecurityExporter.exportBatch(
                        sourceURL: sourceURL,
                        destinationDirectory: directoryURL,
                        recipients: recipients,
                        config: snapshotConfig,
                        onProgress: reportProgress
                    )
                }.value

                await MainActor.run {
                    withAnimation(DesignTokens.snappySpring) {
                        self?.isExporting = false
                        self?.exportProgress = nil
                        self?.lastResult = result
                        self?.exportSuccessPulse += 1
                    }
                    self?.recordHistory(
                        sourceURL: sourceURL,
                        mode: .batch,
                        recipients: recipients,
                        config: snapshotConfig,
                        result: result
                    )
                }
            } catch ExportError.cancelled {
                await MainActor.run {
                    withAnimation(DesignTokens.snappySpring) {
                        self?.isExporting = false
                        self?.exportProgress = nil
                    }
                }
            } catch {
                await MainActor.run {
                    withAnimation(DesignTokens.snappySpring) {
                        self?.isExporting = false
                        self?.exportProgress = nil
                        self?.errorMessage = error.localizedDescription
                    }
                }
            }
        }
    }

    private static func compactTimestamp() -> String {
        let formatter = DateFormatter()
        formatter.dateFormat = "yyyyMMdd_HHmm"
        return formatter.string(from: Date())
    }
}
