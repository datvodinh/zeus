import ProjectDescription

// Names and IDs come from the environment so the product name stays in product.json only.
// `mise run //apps/apple:open` exports them from product.json. Signing uses the team ID from
// APPLE_TEAM_ID (TUIST_APPLE_TEAM_ID); certificates and keys never live in the repo.
let bundlePrefix = Environment.bundleIdPrefix.getString(default: "com.datvodinh.zeus")
let displayName = Environment.displayName.getString(default: "Zeus")
let teamId = Environment.appleTeamId.getString(default: "")

let baseSettings: SettingsDictionary = [
    "SWIFT_VERSION": "6.0",
    "SWIFT_STRICT_CONCURRENCY": "complete",
    "DEVELOPMENT_TEAM": .string(teamId),
    "CODE_SIGN_STYLE": "Automatic",
    // CI overrides CURRENT_PROJECT_VERSION with the next TestFlight build number.
    "MARKETING_VERSION": "1.0",
    "CURRENT_PROJECT_VERSION": "1",
]

// App and extension must carry the same version and build number.
let versionKeys: [String: Plist.Value] = [
    "CFBundleShortVersionString": "$(MARKETING_VERSION)",
    "CFBundleVersion": "$(CURRENT_PROJECT_VERSION)",
]

let project = Project(
    name: "App",
    packages: [.local(path: "Shared")],
    settings: .settings(base: baseSettings),
    targets: [
        .target(
            name: "App",
            destinations: [.iPhone, .iPad, .mac],
            product: .app,
            bundleId: "\(bundlePrefix)",
            deploymentTargets: .multiplatform(iOS: "26.0", macOS: "26.0"),
            infoPlist: .extendingDefault(with: versionKeys.merging([
                "CFBundleDisplayName": .string(displayName),
                "UILaunchScreen": [:],
                "ITSAppUsesNonExemptEncryption": false,
            ]) { _, new in new }),
            sources: ["App/Sources/**"],
            resources: ["App/Resources/**"],
            dependencies: [
                .target(name: "Widgets", condition: .when([.ios])),
                .package(product: "Shared"),
            ]
        ),
        .target(
            name: "Widgets",
            destinations: [.iPhone, .iPad],
            product: .appExtension,
            bundleId: "\(bundlePrefix).widgets",
            deploymentTargets: .iOS("26.0"),
            infoPlist: .extendingDefault(with: versionKeys.merging([
                "CFBundleDisplayName": .string(displayName),
                "NSExtension": ["NSExtensionPointIdentifier": "com.apple.widgetkit-extension"],
            ]) { _, new in new }),
            sources: ["Widgets/Sources/**"],
            dependencies: [.package(product: "Shared")]
        ),
    ]
)
