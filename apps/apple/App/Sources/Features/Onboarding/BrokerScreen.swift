import ClientKit
import DesignSystem
import SwiftUI

struct BrokerScreen: View {
    @Environment(AppModel.self) private var model
    @State private var text = ""
    @State private var busy = false

    private var url: URL? {
        let typed = text.trimmingCharacters(in: .whitespaces)
        guard let url = URL(string: typed.contains("://") ? typed : "https://" + typed), url.host() != nil else { return nil }
        return url
    }

    var body: some View {
        Intro(
            id: "broker", mood: .hello, title: "Where is your broker?", words: "The address of the server it runs on.", error: model.error
        ) {
            TextField("Broker address", text: $text, prompt: Text(verbatim: "https://").foregroundStyle(Theme.text3))
                .multilineTextAlignment(.center)
                .autocorrectionDisabled()
                .textContentType(.URL)
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                    .keyboardType(.URL)
                #endif
                .submitLabel(.go)
                .onSubmit(go)
                .field()
                .accessibilityIdentifier("broker-url")
            Button("Continue", action: go)
                .buttonStyle(Capsules.main.first)
                .disabled(busy || url == nil)
                .padding(.top, Kit.pick(0, pad: 10, mac: 10))
                .accessibilityIdentifier("broker-continue")
        }
        .modifier(TouchClosesKeyboard(alone: false))
        .onAppear { if text.isEmpty { text = model.broker?.absoluteString ?? "" } }
    }

    private func go() {
        guard let url, !busy else { return }
        busy = true
        model.error = ""
        Task {
            await model.use(broker: url)
            busy = false
        }
    }
}
