import Foundation
import SwiftUI

public enum Trial {
    private static let names = Set((ProcessInfo.processInfo.environment["TRIAL"] ?? "").split(separator: ",").map(String.init))
    public static func off(_ name: String) -> Bool { names.contains(name) || names.contains("all") }
    public static func on(_ name: String) -> Bool { names.contains("+" + name) }
}

extension View {
    @ViewBuilder public func unless<Out: View>(_ name: String, @ViewBuilder _ change: (Self) -> Out) -> some View {
        if Trial.off(name) { self } else { change(self) }
    }
}
