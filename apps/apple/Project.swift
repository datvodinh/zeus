import ProjectDescription

// Names and IDs come from the environment so the product name stays in product.json only.
// `mise run //apps/apple:open` exports them from product.json. Signing uses the team ID from
// APPLE_TEAM_ID (TUIST_APPLE_TEAM_ID); certificates and keys never live in the repo.
let bundlePrefix = Environment.bundleIdPrefix.getString(default: "io.example.app")
let displayName = Environment.displayName.getString(default: "App")
let teamId = Environment.appleTeamId.getString(default: "")

let baseSettings: SettingsDictionary = [
    "SWIFT_VERSION": "6.0",
    "SWIFT_STRICT_CONCURRENCY": "complete",
    "DEVELOPMENT_TEAM": .string(teamId),
    "CODE_SIGN_STYLE": "Automatic",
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
            infoPlist: .extendingDefault(with: [
                "CFBundleDisplayName": .string(displayName),
                "UILaunchScreen": [:],
            ]),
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
            infoPlist: .extendingDefault(with: [
                "NSExtension": ["NSExtensionPointIdentifier": "com.apple.widgetkit-extension"],
            ]),
            sources: ["Widgets/Sources/**"],
            dependencies: [.package(product: "Shared")]
        ),
    ]
)
