import ClientKit
import DesignSystem
import SwiftUI

/// A connection's fields in Add and Edit Connection: its name (Add only), what it is for, its values as variable and
/// value, and the hosts they are used with or Agents see the values. The description is never a secret: agents read it
/// to work out how to connect.
struct ConnectionFields: View {
    @Binding var form: ConnectionForm
    var adding = true

    var body: some View {
        if adding {
            Sec {
                TextField("Name", text: $form.name, prompt: Text("stripe"))
                    .font(Theme.F.monoBody)
                    .autocorrectionDisabled()
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                    #endif
                    .accessibilityIdentifier("conn-name")
            }
        }
        FootSec("What It Is For", foot: "Agents read this to work out how to connect. Never put a secret in it.") {
            TextField(
                "What it is for", text: $form.description,
                prompt: Text("Stripe, the shop\u{2019}s payment provider: refunds and test charges, in test mode only."),
                axis: .vertical
            )
            .lineLimit(2...6)
            .accessibilityIdentifier("conn-description")
        }
        FootSec("Values", foot: adding ? nil : "Leave a value empty to keep the one stored.") {
            ForEach(form.rows.indices, id: \.self) { i in row(i) }
            if form.badKey {
                Text("A variable is capitals, digits and _, like STRIPE_API_KEY.").font(Theme.F.sub).foregroundStyle(Theme.danger)
            }
            Button("Add a Value") { form.rows.append(ValueRow()) }
                .foregroundStyle(Theme.text)
                .accessibilityIdentifier("conn-add-value")
        }
        FootSec(
            "Where It Is Used",
            foot: form.plain
                ? "Agents get the values as they are: for a database password or a key that signs requests."
                : "Agents use the values only with these hosts."
        ) {
            if !form.plain {
                TextField("Hosts", text: $form.hosts, prompt: Text("api.stripe.com"))
                    .font(Theme.F.monoBody)
                    .autocorrectionDisabled()
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                        .keyboardType(.URL)
                    #endif
                    .accessibilityIdentifier("conn-hosts")
            }
            Toggle("Agents see the values", isOn: $form.plain)
                .accessibilityIdentifier("conn-plain")
        }
    }

    private func row(_ i: Int) -> some View {
        HStack(spacing: 10) {
            TextField(
                "Variable",
                text: Binding(get: { form.rows[i].key }, set: { form.rows[i].key = $0.uppercased() }),
                prompt: Text("STRIPE_API_KEY")
            )
            .font(Theme.F.monoBody)
            .autocorrectionDisabled()
            .accessibilityIdentifier("conn-key")
            SecureField("Value", text: $form.rows[i].value, prompt: Text(ConnectionForm.keep(form.rows[i])))
                .font(Theme.F.monoBody)
                .accessibilityIdentifier("conn-secret")
            Button {
                form.rows.remove(at: i)
            } label: {
                Image(systemName: "xmark").font(.scaled(size: 13, weight: .semibold))
            }
            .buttonStyle(.plain)
            .foregroundStyle(Theme.text2)
            .accessibilityLabel("Remove \(form.rows[i].key.isEmpty ? "this value" : form.rows[i].key)")
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("conn-value")
    }
}

/// A form section with Sec's header and a line of help under the group.
private struct FootSec<Content: View>: View {
    let head: String
    let foot: String?
    @ViewBuilder let content: Content

    init(_ head: String, foot: String?, @ViewBuilder content: () -> Content) {
        self.head = head
        self.foot = foot
        self.content = content()
    }

    var body: some View {
        Section {
            content
        } header: {
            Text(head).font(Theme.F.header).foregroundStyle(Theme.text2).textCase(nil)
        } footer: {
            if let foot { Text(foot).font(Theme.F.caption).foregroundStyle(Theme.text3) }
        }
        .listRowBackground(Theme.group)
    }
}
