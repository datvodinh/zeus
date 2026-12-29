import ProjectDescription
import Foundation

// Names and IDs come from the environment so the product name stays in product.json only.
// `mise run //apps/apple:open` exports them from product.json. Signing uses the team ID from
// APPLE_TEAM_ID (TUIST_APPLE_TEAM_ID); certificates and keys never live in the repo.
let bundlePrefix = Environment.bundleIdPrefix.getString(default: "com.datvodinh.zeus")
let displayName = Environment.displayName.getString(default: "Zeus")
let teamId = Environment.appleTeamId.getString(default: "")
// Broker hosts the iPhone and iPad app runs passkeys and links on natively (associated domains), from
// TUIST_BROKER_HOSTS; none by default. Others use the broker's passkey page in a browser sheet.
let brokerHosts = Environment.brokerHosts.getString(default: "")
    .split(separator: ",").map { String($0).trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }
// The Mac app's pictures build under their own bundle ID (`TUIST_MAC_BUNDLE_SUFFIX=.e2e`, e2e/apple/mac/pictures.sh),
// so a test run never reads or writes what the installed app saved. Empty everywhere else.
let macBundleSuffix = Environment.macBundleSuffix.getString(default: "")
let appGroup = "group.\(bundlePrefix).shared"
let scheme = bundlePrefix.lowercased()

let baseSettings: SettingsDictionary = [
    "SWIFT_VERSION": "6.0",
    "SWIFT_STRICT_CONCURRENCY": "complete",
    // A view whose result is unused is a view nobody sees: the compiler took it for another closure.
    "OTHER_SWIFT_FLAGS": "$(inherited) -Werror NoUsage",
    "DEVELOPMENT_TEAM": .string(teamId),
    "CODE_SIGN_STYLE": "Automatic",
    // CI overrides CURRENT_PROJECT_VERSION with the next TestFlight build number.
    "MARKETING_VERSION": "1.38.1",
    "CURRENT_PROJECT_VERSION": "1",
]

// Debug builds push through the APNs sandbox, App Store builds through production.
let configurations: [Configuration] = [
    .debug(name: "Debug", settings: ["APS_ENVIRONMENT": "development"]),
    .release(name: "Release", settings: ["APS_ENVIRONMENT": "production"]),
]

// App and extension must carry the same version and build number.
let versionKeys: [String: Plist.Value] = [
    "CFBundleShortVersionString": "$(MARKETING_VERSION)",
    "CFBundleVersion": "$(CURRENT_PROJECT_VERSION)",
]

func info(_ extra: [String: Plist.Value]) -> InfoPlist {
    .extendingDefault(with: versionKeys.merging(extra) { _, new in new })
}

let appInfo: [String: Plist.Value] = [
    // The system's own sign-in question names the app by this one, which is the target's name by default.
    "CFBundleName": .string(displayName),
    "CFBundleDisplayName": .string(displayName),
    "ITSAppUsesNonExemptEncryption": false,
    "AppGroup": .string(appGroup),
    "CFBundleURLTypes": [["CFBundleURLName": .string(bundlePrefix), "CFBundleURLSchemes": [.string(scheme)]]],
    // Local brokers in development and the end-to-end tests speak plain http on localhost.
    "NSAppTransportSecurity": ["NSAllowsLocalNetworking": true],
    // The chat composer's + takes a photo to send; live screens only play video and never turn the camera on.
    "NSCameraUsageDescription": "The camera is on only while you take a photo to send in a chat.",
    // The chat composer's + picks photos to send, through the system's own picker.
    "NSPhotoLibraryUsageDescription": "Your recent photos show in the chat\u{2019}s + so you can send them.",
    // Dictation in the chat composer.
    "NSMicrophoneUsageDescription": "The microphone is on only while you dictate a message.",
    "NSSpeechRecognitionUsageDescription": "Dictation turns what you say into the message you send.",
    // Confirming a sensitive step (a real screen, a production approval) signs with a key in the Secure Enclave.
    "NSFaceIDUsageDescription": "Face ID confirms it\u{2019}s you before a sensitive step, such as showing a machine\u{2019}s real screen.",
]

let sources: SourceFilesList = ["App/Sources/**"]
let resources: ResourceFileElements = ["App/Resources/**"]

let project = Project(
    name: "App",
    packages: [
        .local(path: "Shared"),
    ],
    settings: .settings(base: baseSettings, configurations: configurations),
    targets: [
        .target(
            name: "App",
            destinations: [.iPhone, .iPad],
            product: .app,
            bundleId: bundlePrefix,
            deploymentTargets: .iOS("26.0"),
            infoPlist: info(appInfo.merging([
                "UILaunchScreen": ["UIColorName": "LaunchBackground"],
                // Commands and code (SIL Open Font License, App/Resources/Fonts).
                "UIAppFonts": ["JetBrainsMonoNL-Medium.ttf", "JetBrainsMonoNL-Bold.ttf"],
                "PasskeyHosts": .array(brokerHosts.map { .string($0) }),
                "NSSupportsLiveActivities": true,
                // Without it an iPhone holds the app's own animations at 60 frames a second on a 120 Hz screen.
                "CADisableMinimumFrameDurationOnPhone": true,
            ]) { _, new in new }),
            sources: sources,
            resources: resources,
            entitlements: .dictionary([
                "aps-environment": "$(APS_ENVIRONMENT)",
                "com.apple.security.application-groups": [.string(appGroup)],
                "com.apple.developer.associated-domains": .array(brokerHosts.flatMap {
                    [Plist.Value.string("webcredentials:\($0)"), .string("applinks:\($0)")]
                }),
            ]),
            dependencies: [
                .target(name: "Widgets"),
                .package(product: "Shared"),
            ]
        ),
        // The Mac app: same screens, sandboxed. Push, the App Group and native passkeys need a Mac provisioning
        // profile; until one is set up it uses the broker's passkey page and takes no pushes.
        .target(
            name: "AppMac",
            destinations: [.mac],
            product: .app,
            productName: "App",
            bundleId: bundlePrefix + macBundleSuffix,
            deploymentTargets: .macOS("26.0"),
            infoPlist: info(appInfo.merging([
                "PasskeyHosts": .array([]),
                "LSApplicationCategoryType": "public.app-category.developer-tools",
                // On the Mac the fonts sit at the top of the bundle's Resources.
                "ATSApplicationFontsPath": ".",
            ]) { _, new in new }),
            sources: sources,
            resources: resources,
            entitlements: .dictionary([
                "com.apple.security.app-sandbox": true,
                "com.apple.security.network.client": true,
                "com.apple.security.files.user-selected.read-write": true,
                // Dictation in the input bar; the system asks the first time the mic is pressed.
                "com.apple.security.device.audio-input": true,
            ]),
            dependencies: [.package(product: "Shared")]
        ),
        .target(
            name: "Widgets",
            destinations: [.iPhone, .iPad],
            product: .appExtension,
            bundleId: "\(bundlePrefix).widgets",
            deploymentTargets: .iOS("26.0"),
            infoPlist: info([
                "CFBundleDisplayName": .string(displayName),
                "AppGroup": .string(appGroup),
                "UIAppFonts": ["JetBrainsMonoNL-Medium.ttf"],
                "NSExtension": ["NSExtensionPointIdentifier": "com.apple.widgetkit-extension"],
            ]),
            sources: ["Widgets/Sources/**", "App/Sources/Intents/**"],
            resources: ["Widgets/Resources/**", "App/Resources/Fonts/JetBrainsMonoNL-Medium.ttf"],
            entitlements: .dictionary([
                "com.apple.security.application-groups": [.string(appGroup)],
            ]),
            dependencies: [.package(product: "Glance")]
        ),
        // End-to-end UI tests: they start a real broker through the e2e/go web stack and drive the app.
        .target(
            name: "AppUITests",
            destinations: [.iPhone, .iPad],
            product: .uiTests,
            bundleId: "\(bundlePrefix).uitests",
            deploymentTargets: .iOS("26.0"),
            infoPlist: .default,
            sources: ["../../e2e/apple/Tests/**"],
            dependencies: [.target(name: "App")]
        ),
        .target(
            name: "MacUITests",
            destinations: [.mac],
            product: .uiTests,
            bundleId: "\(bundlePrefix).macuitests",
            deploymentTargets: .macOS("26.0"),
            infoPlist: .default,
            sources: ["../../e2e/apple/Tests/**"],
            dependencies: [.target(name: "AppMac")]
        ),
    ],
    schemes: [
        .scheme(
            name: "App",
            buildAction: .buildAction(targets: ["App"]),
            testAction: .targets(["AppUITests"]),
            runAction: .runAction(executable: "App")
        ),
        .scheme(
            name: "AppMac",
            buildAction: .buildAction(targets: ["AppMac"]),
            testAction: .targets(["MacUITests"]),
            runAction: .runAction(executable: "AppMac")
        ),
    ]
)
