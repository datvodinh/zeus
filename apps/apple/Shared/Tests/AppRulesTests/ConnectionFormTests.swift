import AppRules
import Testing

/// Add and Edit Connection take what the broker takes: a description, hosts unless agents see the values, and each
/// row a variable with a value, or one already stored. What the broker alone can judge (a host's shape) it refuses.
struct ConnectionFormTests {
    private func form(
        name: String = "stripe", description: String = "Stripe, test mode", rows: [ValueRow] = [ValueRow(key: "STRIPE_API_KEY", value: "sk_test_1")],
        hosts: String = "api.stripe.com", plain: Bool = false
    ) -> ConnectionForm {
        ConnectionForm(name: name, description: description, rows: rows, hosts: hosts, plain: plain)
    }

    @Test func variableNames() {
        for ok in ["STRIPE_API_KEY", "_X", "A", "A1_B2", String(repeating: "A", count: 64)] { #expect(ConnectionForm.keyOK(ok), "\(ok)") }
        for bad in ["", "stripe", "1KEY", "API-KEY", "API KEY", "ÄPI", String(repeating: "A", count: 65)] {
            #expect(!ConnectionForm.keyOK(bad), "\(bad)")
        }
    }

    @Test func hostsAreSplitOnSpacesAndCommasInLowerCase() {
        #expect(ConnectionForm.hosts("api.stripe.com") == ["api.stripe.com"])
        #expect(ConnectionForm.hosts(" API.Stripe.com, *.supabase.co\nfiles.stripe.com ,, ") == ["api.stripe.com", "*.supabase.co", "files.stripe.com"])
        #expect(ConnectionForm.hosts("  , ").isEmpty)
    }

    @Test func aFullFormIsReady() {
        #expect(form().ready)
        #expect(form(hosts: "", plain: true).ready)
    }

    @Test func whatEachMissingPartHolds() {
        #expect(!form(name: "  ").ready)
        #expect(!form(description: " \n").ready)
        #expect(!form(hosts: " , ").ready)
        #expect(!form(rows: []).ready)
        #expect(!form(rows: [ValueRow(key: "stripe_key", value: "x")]).ready)
        #expect(!form(rows: [ValueRow(key: "STRIPE_API_KEY", value: "  ")]).ready)
    }

    @Test func aStoredRowLeftEmptyKeepsItsValue() {
        let kept = ValueRow(key: "STRIPE_API_KEY", value: "", hint: "4242")
        #expect(form(rows: [kept]).ready)
        #expect(form(rows: [ValueRow(key: "STRIPE_API_KEY", value: "", hint: "")]).ready)
        #expect(!form(rows: [kept, ValueRow(key: "STRIPE_WEBHOOK", value: "")]).ready)
    }

    @Test func theBadKeyWordsShowOnlyForATypedBadKey() {
        #expect(!form(rows: [ValueRow(key: "", value: "")]).badKey)
        #expect(form(rows: [ValueRow(key: "stripe", value: "")]).badKey)
        #expect(!form().badKey)
    }

    @Test func whatIsSent() {
        let f = form(
            name: " stripe ", description: " Stripe, test mode \n",
            rows: [ValueRow(key: " STRIPE_API_KEY ", value: " sk_test_1 "), ValueRow(key: "STRIPE_WEBHOOK", value: "", hint: "9f00")],
            hosts: "API.stripe.com files.stripe.com")
        #expect(f.sent.name == "stripe")
        #expect(f.sent.description == "Stripe, test mode")
        #expect(f.sent.values.map(\.key) == ["STRIPE_API_KEY", "STRIPE_WEBHOOK"])
        #expect(f.sent.values.map(\.value) == ["sk_test_1", ""])
        #expect(f.sent.hosts == ["api.stripe.com", "files.stripe.com"])
        #expect(!f.sent.plain)
        // Agents see the values: the hosts typed before the switch are not sent.
        var p = f
        p.plain = true
        #expect(p.sent.hosts.isEmpty)
        #expect(p.sent.plain)
    }

    @Test func editStartsFromTheStoredKeys() {
        let f = ConnectionForm.editing(
            name: "stripe", description: "Stripe", keys: [("STRIPE_API_KEY", "4242"), ("STRIPE_WEBHOOK", "")],
            hosts: ["api.stripe.com", "files.stripe.com"], plain: false)
        #expect(f.rows == [ValueRow(key: "STRIPE_API_KEY", value: "", hint: "4242"), ValueRow(key: "STRIPE_WEBHOOK", value: "", hint: "")])
        #expect(f.hosts == "api.stripe.com, files.stripe.com")
        #expect(f.ready)
        #expect(ConnectionForm.keep(f.rows[0]) == "Keep \u{2022}\u{2022}\u{2022}\u{2022}4242")
        #expect(ConnectionForm.keep(f.rows[1]) == "Keep")
        #expect(ConnectionForm.keep(ValueRow(key: "", value: "")) == "Value")
    }
}
