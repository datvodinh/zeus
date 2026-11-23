// swift-tools-version: 6.0
import Foundation
import PackageDescription

// CoreFFI.xcframework is built by `cargo xtask apple` and is not committed.
// Until it exists, the CoreFFI target builds without the Rust core so Tokens and Components still compile.
let xcframework = "CoreFFI.xcframework"
let hasCore = FileManager.default.fileExists(
    atPath: URL(fileURLWithPath: #filePath).deletingLastPathComponent().appendingPathComponent(xcframework).path
)

var targets: [Target] = [
    .target(name: "Tokens"),
    .target(name: "Components", dependencies: ["Tokens"]),
    .target(name: "CoreFFI", dependencies: hasCore ? ["CoreFFIBinary"] : []),
    .testTarget(name: "SharedTests", dependencies: ["Components"]),
]
if hasCore {
    targets.append(.binaryTarget(name: "CoreFFIBinary", path: xcframework))
}

let package = Package(
    name: "Shared",
    platforms: [.iOS("26.0"), .macOS("26.0")],
    products: [.library(name: "Shared", targets: ["CoreFFI", "Tokens", "Components"])],
    targets: targets
)
