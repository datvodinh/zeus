// swift-tools-version: 6.0
import PackageDescription

// CoreFFI.xcframework is built by `mise run //apps/apple:core` (cargo xtask apple) and is not committed;
// Sources/CoreFFI/gen holds the generated UniFFI bindings (client_core.swift, ffi.swift).
let package = Package(
    name: "Shared",
    platforms: [.iOS("26.0"), .macOS("26.0")],
    products: [
        .library(name: "Shared", targets: ["ClientKit", "CoreFFI", "Wire", "Tokens", "Components", "DesignSystem", "Glance"]),
        .library(name: "Glance", targets: ["Glance", "Tokens"]),
    ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-protobuf.git", exact: "1.39.0"),
    ],
    targets: [
        .target(name: "Tokens"),
        .target(name: "Components", dependencies: ["Tokens"]),
        // Theme, cells, controls, chips, Mochi and text size. Depends on Tokens only, so it cannot reach the client.
        .target(name: "DesignSystem", dependencies: ["Tokens"]),
        .binaryTarget(name: "CoreFFIBinary", path: "CoreFFI.xcframework"),
        .target(name: "CoreFFI", dependencies: ["CoreFFIBinary"]),
        .target(name: "Wire", dependencies: [.product(name: "SwiftProtobuf", package: "swift-protobuf")]),
        .target(name: "ClientKit", dependencies: ["CoreFFI", "Wire", .product(name: "SwiftProtobuf", package: "swift-protobuf")]),
        .target(name: "Glance"),
    ]
)
