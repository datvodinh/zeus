import DesignSystem
import SwiftUI

/// The project's name: large and centered on the iPhone, leading on the Mac. Return creates.
struct NameWell: View {
    @Binding var name: String
    var typing: FocusState<Bool>.Binding?
    let submit: () -> Void
    @Environment(\.groupFill) private var fill
    @FocusState private var own: Bool

    var body: some View {
        TextField("", text: $name, prompt: Text("Project name").foregroundStyle(Theme.text3))
            .textFieldStyle(.plain)
            .font(.scaled(size: Theme.mac ? 20 : 22, weight: Theme.mac ? .regular : .semibold))
            .foregroundStyle(Theme.text)
            .multilineTextAlignment(Theme.mac ? .leading : .center)
            .autocorrectionDisabled()
            #if os(iOS)
                .textInputAutocapitalization(.sentences)
                .submitLabel(.done)
            #endif
            .focused(typing ?? $own)
            .onSubmit(submit)
            .accessibilityLabel("Project name")
            .accessibilityIdentifier("project-name")
            .padding(.horizontal, 16)
            .frame(height: Theme.mac ? 54 : CGFloat(60).grown)
            .frame(maxWidth: .infinity)
            .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(fill ?? Theme.group))
            .contentShape(Rectangle())
            .onTapGesture { (typing ?? $own).wrappedValue = true }
    }
}
