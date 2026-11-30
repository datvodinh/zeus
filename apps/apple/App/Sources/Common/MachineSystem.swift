import ClientKit

extension Fmt {
    /// A computer's system as it writes itself: "macOS", "Linux", "Windows".
    static func system(_ os: String) -> String {
        ["darwin": "macOS", "macos": "macOS", "linux": "Linux", "windows": "Windows"][os] ?? os
    }
}
