// swift-tools-version: 6.0
import Foundation
import PackageDescription

// SwiftPM refuses the whole package while the xcframework is missing, and building it needs Xcode, so without it the
// package keeps only the targets that do not link it: `swift test` then runs with the Command Line Tools alone.
let core = FileManager.default.fileExists(atPath: Context.packageDirectory + "/CoreFFI.xcframework")

// CoreFFI.xcframework is built by `mise run //apps/apple:core` (cargo xtask apple) and is not committed;
// Sources/CoreFFI/gen holds the generated UniFFI bindings (client_core.swift, ffi.swift).
let client: [Target] = [
    .binaryTarget(name: "CoreFFIBinary", path: "CoreFFI.xcframework"),
    .target(name: "CoreFFI", dependencies: ["CoreFFIBinary"]),
    .target(name: "ClientKit", dependencies: ["AppRules", "CoreFFI", "Wire", .product(name: "SwiftProtobuf", package: "swift-protobuf")]),
]

let package = Package(
    name: "Shared",
    platforms: [.iOS("26.0"), .macOS("26.0")],
    products: (core
        ? [.library(name: "Shared", targets: ["AppRules", "ClientKit", "CoreFFI", "Wire", "Tokens", "Components", "Mochi", "DesignSystem", "Glance"])]
        : []) + [
            .library(name: "Glance", targets: ["Glance", "Tokens", "Components", "Mochi"]),
        ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-protobuf.git", exact: "1.39.0"),
    ],
    targets: [
        // Foundation only: navigation rules and formatting, tested by `swift test` without the app.
        .target(name: "AppRules"),
        .testTarget(name: "AppRulesTests", dependencies: ["AppRules"]),
        .target(name: "Tokens"),
        .target(name: "Components", dependencies: ["Tokens"]),
        // Glass, the mascot: its moods, eyes, springs and pictures.
        .target(name: "Mochi", dependencies: ["Components"], resources: [.copy("Pictures")]),
        .testTarget(name: "MochiTests", dependencies: ["Mochi"]),
        // Theme, type, rows, buttons and sheets. It cannot reach the client.
        .target(name: "DesignSystem", dependencies: ["AppRules", "Tokens", "Components", "Mochi"]),
        .target(name: "Wire", dependencies: [.product(name: "SwiftProtobuf", package: "swift-protobuf")]),
        .target(name: "Glance"),
    ] + (core ? client : [])
)
