// swift-tools-version: 6.2
import PackageDescription

let package = Package(
    name: "OctoMark",
    platforms: [
        .macOS(.v26)
    ],
    products: [
        .executable(name: "OctoMark", targets: ["OctoMark"])
    ],
    targets: [
        .executableTarget(
            name: "OctoMark",
            path: "Sources/OctoMark",
            linkerSettings: [
                .linkedFramework("AppKit"),
                .linkedFramework("PDFKit"),
                .linkedFramework("CoreGraphics"),
                .linkedFramework("ImageIO"),
                .linkedFramework("UniformTypeIdentifiers")
            ]
        )
    ]
)
