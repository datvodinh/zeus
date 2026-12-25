import Foundation

public enum Trial {
    private static let names = Set((ProcessInfo.processInfo.environment["TRIAL"] ?? "").split(separator: ",").map(String.init))
    public static func on(_ name: String) -> Bool { names.contains(name) }
    public static func says(_ words: @autoclosure () -> String) {
        guard on("log") else { return }
        NSLog("TRIAL %.4f %@", ProcessInfo.processInfo.systemUptime, words())
    }
}
