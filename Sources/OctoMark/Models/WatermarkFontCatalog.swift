import CoreText
import Foundation

struct WatermarkFontOption: Identifiable, Hashable, Sendable {
    let id: String       // 空字符串表示系统默认，否则为 PostScript 字体名
    let label: String
}

/// 动态扫描本机已安装的常用中文字体，避免写死单一字体。
enum WatermarkFontCatalog {
    static let autoID = ""

    static let availableOptions: [WatermarkFontOption] = {
        let candidates: [(psName: String, label: String)] = [
            ("MiSans-Medium", "MiSans"),
            ("PingFangSC-Medium", "苹方"),
            ("SourceHanSansCN-Medium", "思源黑体"),
            ("HiraginoSansGB-W6", "冬青黑体"),
            ("STHeitiSC-Medium", "华文黑体"),
            ("STSongti-SC-Regular", "华文宋体"),
            ("STKaitiSC-Regular", "华文楷体"),
            ("STFangsong", "华文仿宋"),
            ("STYuanti-SC-Regular", "华文圆体"),
            ("FZLTXHK--GBK1-0", "兰亭黑"),
            ("HelveticaNeue-Medium", "Helvetica Neue"),
        ]

        var result: [WatermarkFontOption] = [
            WatermarkFontOption(id: autoID, label: "系统默认")
        ]
        var seenLabels = Set<String>()
        for item in candidates where !seenLabels.contains(item.label) {
            let desc = CTFontDescriptorCreateWithNameAndSize(item.psName as CFString, 24)
            if CTFontDescriptorCreateMatchingFontDescriptor(desc, nil) != nil {
                result.append(WatermarkFontOption(id: item.psName, label: item.label))
                seenLabels.insert(item.label)
            }
        }
        return result
    }()
}
