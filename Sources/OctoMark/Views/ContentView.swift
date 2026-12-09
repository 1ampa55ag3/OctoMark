import SwiftUI

struct ContentView: View {
    @Bindable var viewModel: WatermarkViewModel
    @State private var columnVisibility: NavigationSplitViewVisibility = .all

    var body: some View {
        NavigationSplitView(columnVisibility: $columnVisibility) {
            ControlSidebarView(viewModel: viewModel)
                .navigationSplitViewColumnWidth(min: 288, ideal: 308, max: 350)
        } detail: {
            PreviewCanvasView(viewModel: viewModel)
                .frame(minWidth: 620, maxWidth: .infinity, maxHeight: .infinity)
                // 右侧顶栏专注显示当前打开的文档名与规格，软件名归属左侧栏顶部
                .navigationTitle(viewModel.documentWindowTitle)
                .navigationSubtitle(viewModel.documentWindowSubtitle)
                .toolbar {
                    ToolbarItem(placement: .primaryAction) {
                        Button {
                            viewModel.isHistorySheetPresented = true
                        } label: {
                            Label(
                                viewModel.history.isEmpty ? "历史" : "历史 (\(viewModel.history.count))",
                                systemImage: "clock.arrow.circlepath"
                            )
                        }
                        .help("查看本地分发历史")
                    }
                    if viewModel.sourceURL != nil {
                        ToolbarItem(placement: .primaryAction) {
                            Button("更换 PDF", systemImage: "folder", action: viewModel.openDocumentPicker)
                                .help("打开其他 PDF 文档 (⌘O)")
                                .disabled(viewModel.isExporting)
                        }
                    }
                }
                .sheet(isPresented: $viewModel.isHistorySheetPresented) {
                    HistorySheet(viewModel: viewModel)
                }
        }
        .navigationSplitViewStyle(.balanced)
        .frame(minWidth: 940, minHeight: 620)
        .onOpenURL { url in
            viewModel.loadPDF(from: url)
        }
    }
}
