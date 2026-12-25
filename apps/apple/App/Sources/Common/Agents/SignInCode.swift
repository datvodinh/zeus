import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

struct SignInCode: View {
    let login: LoginVm?

    private static var high: CGFloat { 182 + Role.name.line + Role.sub.line - Kit.pick(40, pad: 0, mac: 0) }

    var body: some View {
        ZStack {
            if let login {
                words(login).id(login.code).transition(.opacity)
            } else {
                bones.transition(.opacity)
            }
        }
        .frame(maxWidth: .infinity, minHeight: Self.high)
        .background(Theme.well, in: Theme.rounded(Kit.now.radius.card))
        .environment(\.ground, .card)
        .animation(.fade, value: login?.code)
    }

    private func words(_ login: LoginVm) -> some View {
        VStack(spacing: 0) {
            Text("Confirm this code at").foregroundStyle(Theme.text2)
            Text(verbatim: Fmt.page(login.url)).foregroundStyle(Theme.text).accessibilityIdentifier("sign-in-page-address")
            Text(verbatim: login.code)
                .font(Theme.code(TextScale.shared.font(Self.size)))
                .tracking(1)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
                .minimumScaleFactor(0.6)
                .accessibilityIdentifier("sign-in-code")
                .padding(.vertical, 12)
            Text("Expires in \(Text(timerInterval: left(login), countsDown: true, showsHours: false))")
                .monospacedDigit()
                .foregroundStyle(Theme.text2)
        }
        .words(.sub)
        .lineLimit(1)
        .multilineTextAlignment(.center)
        .padding(.horizontal, 14)
    }

    private var bones: some View {
        VStack(spacing: 0) {
            Bone(width: 132).frame(height: Role.sub.line)
            Bone(width: 190).frame(height: Role.sub.line)
            Bone(width: 210, height: 24, radius: 8).frame(height: Self.size * 1.32 + 24)
            Bone(width: 104).frame(height: Role.sub.line)
        }
        .accessibilityHidden(true)
    }

    private static var size: CGFloat { Kit.pick(36, pad: 34, mac: 32) }

    private func left(_ login: LoginVm) -> ClosedRange<Date> {
        let end = Date(timeIntervalSince1970: Double(login.expiresMs) / 1000)
        return min(.now, end)...end
    }
}
