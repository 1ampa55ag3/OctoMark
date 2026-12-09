import AppKit
import SwiftUI

/// 与预设色点严格同尺寸（22×22）的自定义取色圆点按钮：
/// 彻底替代 macOS 默认 44pt 宽药丸 ColorPicker，杜绝右缘溢出不齐。
struct CustomColorDotButton: View {
    let isSelected: Bool
    let currentColor: Color
    let onColorPicked: (NSColor) -> Void

    @State private var coordinator = ColorPanelCoordinator()

    var body: some View {
        Button(action: openColorPanel) {
            ZStack {
                if isSelected {
                    Circle().fill(currentColor)
                } else {
                    Circle()
                        .fill(
                            AngularGradient(
                                colors: [.red, .orange, .yellow, .green, .cyan, .blue, .purple, .red],
                                center: .center
                            )
                        )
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
        .help("自定义水印颜色")
        .accessibilityLabel("自定义水印颜色")
    }

    private func openColorPanel() {
        let panel = NSColorPanel.shared
        panel.showsAlpha = false
        panel.color = NSColor(currentColor)
        coordinator.onChange = onColorPicked
        panel.setTarget(coordinator)
        panel.setAction(#selector(ColorPanelCoordinator.colorDidChange(_:)))
        panel.orderFront(nil)
    }
}

@MainActor
private final class ColorPanelCoordinator: NSObject {
    var onChange: ((NSColor) -> Void)?

    @objc func colorDidChange(_ sender: NSColorPanel) {
        onChange?(sender.color)
    }
}
