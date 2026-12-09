import AppKit
import SwiftUI

@main
struct OctoMarkApp: App {
    @State private var viewModel = WatermarkViewModel()

    init() {
        // 支持轻量自检与健壮性回归测试：
        //   OctoMark --cli-test <input.pdf> <output.pdf> [recipient]
        //   OctoMark --cli-batch-test <input.pdf> <outputDir> <name1,name2,...>
        let args = CommandLine.arguments
        if let flagIdx = args.firstIndex(of: "--qa-sidebar"), args.count > flagIdx + 1 {
            let outURL = URL(fileURLWithPath: args[flagIdx + 1])
            let batchMode = args.contains("--batch")
            MainActor.assumeIsolated {
                _ = NSApplication.shared
                let vm = WatermarkViewModel()
                if batchMode {
                    vm.distributionMode = .batch
                    vm.handleModeSwitch()
                    _ = vm.appendRecipients(fromRawText: "1. 张三\n2. 李四\n王五、赵六")
                }
                let root = ControlSidebarView(viewModel: vm)
                    .frame(width: 308, height: 680)
                    .background(Color(nsColor: .windowBackgroundColor))
                let hosting = NSHostingView(rootView: root)
                hosting.frame = NSRect(x: 0, y: 0, width: 308, height: 680)
                hosting.layoutSubtreeIfNeeded()
                if let rep = hosting.bitmapImageRepForCachingDisplay(in: hosting.bounds) {
                    hosting.cacheDisplay(in: hosting.bounds, to: rep)
                    if let data = rep.representation(using: .png, properties: [:]) {
                        try? data.write(to: outURL)
                        print("[QA-SIDEBAR] OK -> \(outURL.path)")
                        Foundation.exit(0)
                    }
                }
                Foundation.exit(1)
            }
        }
        if let flagIdx = args.firstIndex(of: "--cli-test"), args.count > flagIdx + 2 {
            let src = URL(fileURLWithPath: args[flagIdx + 1])
            let dst = URL(fileURLWithPath: args[flagIdx + 2])
            let recipient = args.count > flagIdx + 3 ? args[flagIdx + 3] : nil
            var cfg = WatermarkConfig()
            cfg.primaryText = recipient == nil ? "内部资料 严禁外传" : "仅供 {对象} 内部专阅"
            cfg.includeDateField = true
            cfg.colorChoice = .blue
            do {
                let result = try PDFSecurityExporter.exportSingle(
                    sourceURL: src,
                    destinationURL: dst,
                    config: cfg,
                    recipient: recipient
                ) { _ in }
                print("[CLI] OK -> \(dst.path) (\(result.formattedSize), \(String(format: "%.2f", result.elapsedSeconds))s)")
                Foundation.exit(0)
            } catch {
                fputs("[CLI] ERROR: \(error.localizedDescription)\n", stderr)
                Foundation.exit(1)
            }
        }
        if let flagIdx = args.firstIndex(of: "--cli-batch-test"), args.count > flagIdx + 3 {
            let src = URL(fileURLWithPath: args[flagIdx + 1])
            let dir = URL(fileURLWithPath: args[flagIdx + 2])
            let rawList = args[flagIdx + 3]
            let names = RecipientParser.parse(rawList)
            var cfg = WatermarkConfig()
            cfg.primaryText = "仅供 {对象} 内部专阅"
            cfg.includeDateField = true
            cfg.includeTrackingCode = true
            cfg.generateAuditCSV = true
            cfg.perRecipientPassword = true
            cfg.colorChoice = .gray
            do {
                let result = try PDFSecurityExporter.exportBatch(
                    sourceURL: src,
                    destinationDirectory: dir,
                    recipients: names,
                    config: cfg
                ) { _ in }
                print("[CLI-BATCH] OK -> \(result.outputURLs.count) files (\(result.formattedSize), \(String(format: "%.2f", result.elapsedSeconds))s)")
                for u in result.outputURLs { print("  PDF: \(u.lastPathComponent)") }
                if let csv = result.auditCSVURL { print("  CSV: \(csv.lastPathComponent)") }
                Foundation.exit(0)
            } catch {
                fputs("[CLI-BATCH] ERROR: \(error.localizedDescription)\n", stderr)
                Foundation.exit(1)
            }
        }
    }

    var body: some Scene {
        WindowGroup("OctoMark") {
            ContentView(viewModel: viewModel)
                .onAppear {
                    let args = CommandLine.arguments
                    if let openIdx = args.firstIndex(of: "--open"), args.count > openIdx + 1 {
                        let url = URL(fileURLWithPath: args[openIdx + 1])
                        if FileManager.default.fileExists(atPath: url.path) {
                            viewModel.loadPDF(from: url)
                        }
                    }
                }
        }
        .defaultSize(width: 1200, height: 740)
        .windowToolbarStyle(.unified(showsTitle: true))
        .commands {
            CommandGroup(replacing: .newItem) {
                Button("打开 PDF…", action: viewModel.openDocumentPicker)
                    .keyboardShortcut("o", modifiers: .command)
                    .disabled(viewModel.isExporting)
            }
            CommandGroup(after: .newItem) {
                Button("导出 PDF…", action: viewModel.startExportFlow)
                    .keyboardShortcut("e", modifiers: .command)
                    .disabled(!viewModel.canExport)
            }
            CommandMenu("预览") {
                Button("上一页", action: viewModel.goToPreviousPage)
                    .keyboardShortcut(.leftArrow, modifiers: [])
                    .disabled(viewModel.currentPageIndex <= 0)
                Button("下一页", action: viewModel.goToNextPage)
                    .keyboardShortcut(.rightArrow, modifiers: [])
                    .disabled(viewModel.currentPageIndex + 1 >= viewModel.pageCount)
                Divider()
                Button("放大预览", action: viewModel.zoomIn)
                    .keyboardShortcut("+", modifiers: .command)
                    .disabled(viewModel.pageCount == 0)
                Button("缩小预览", action: viewModel.zoomOut)
                    .keyboardShortcut("-", modifiers: .command)
                    .disabled(viewModel.previewZoom <= 1.01)
                Button("适合窗口", action: viewModel.resetZoom)
                    .keyboardShortcut("0", modifiers: .command)
                    .disabled(viewModel.previewZoom <= 1.01)
            }
        }
    }
}
