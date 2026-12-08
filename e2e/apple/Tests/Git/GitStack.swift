import Foundation
import XCTest

// The scenarios and patches here are kept as they are sent.
// swiftlint:disable line_length

/// A code host with a project, a machine that has its repository, and pull requests as GitHub would answer them, as in
/// apps/pwa/e2e/support/git.ts.
extension Broker {
    /// Sets a pull request on the stand-in code host, as someone there would.
    func pull(_ id: String, _ pull: JSON) async throws {
        try await Stack.call("/broker/\(self.id)/pull", ["id": id, "pull": pull])
    }

    /// Stops a machine's daemon, as a computer that is turned off.
    func turnOff(_ machine: String) async throws {
        try await Stack.call("/broker/\(id)/machine/\(machine)/off", [:])
    }

    /// A project on acme/web with a coordinator and a machine that has the repository.
    @discardableResult
    func gitProject() async throws -> String {
        let r = try await self.do(["projectCreate": ["name": "Billing web", "env": "dev", "repository": "acme/web", "makeRepository": false]])
        let p = ((r["project"] as? JSON)?["project"] as? JSON)?["id"] as? String ?? ""
        try await coordinator(GitScenarios.coordinator)
        try await machine("linux-01", scenario: GitScenarios.worker, repos: ["acme/web"], harnesses: ["claude-code"])
        return p
    }
}

enum GitScenarios {
    static let coordinator = #"""
        {"rules":[
         {"match":["chat.message","start:"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code","repo":"acme/web"}}}]},
         {"match":["chat.message","which draft"],"steps":[{"mcp":"post_message","args":{"text":"[#143](pr:acme/web#143) is the one."}}]},
         {"match":["chat.message","what is open"],"steps":[{"mcp":"post_message","args":{"text":"The refund fix is [#142](pr:acme/web#142) and its checks passed.\n\nAlso today [#139](pr:acme/web#139) merged, [#143](pr:acme/web#143) is still a draft, and I closed [#137](pr:acme/web#137).\n\nThe closed one is covered by [a1b2c3d](commit:acme/web@a1b2c3d4e5)."}}]},
         {"match":["New event"],"steps":[{"sleep_ms":1}]}
        ]}
        """#

    static let worker = #"""
        {"rules":[
         {"match":["start: fix"],"steps":[
           {"tool":"Bash","input":{"command":"printf 'one\\ntwo\\n' >> README.md && mkdir -p src/billing && printf 'export const fee = 1;\\n' > src/billing/fee.ts","description":"Edit"}},
           {"mcp":"open_pull_request","args":{"title":"Refund in the invoice currency","head":"fix-rounding"}},
           {"text":"Refunds now round once, in the invoice's currency."}]},
         {"match":["start: draft"],"steps":[
           {"tool":"Bash","input":{"command":"printf 'one\\ntwo\\n' >> README.md && mkdir -p src/billing && printf 'export const fee = 1;\\n' > src/billing/fee.ts","description":"Edit"}},
           {"text":"Not pushed yet."}]},
         {"match":["Why not round each line?"],"steps":[{"text":"Each line would lose a cent."}]},
         {"match":[""],"steps":[{"text":"Okay."}]}
        ]}
        """#

    static let patch = """
        @@ -44,7 +44,8 @@ refundTotal(invoice)
           const lines = invoice.lines
           let total = 0
        -  for (const l of lines) {
        -    total += round(l.amount * l.rate)
        -  }
        +  for (const l of lines) {
        +    total += l.amount * l.rate
        +  }
        +  total = round(total, invoice.currency)
           return total
         }
        @@ -63,3 +64,5 @@ round(value, currency)
         export function round(value, currency) {
        -  return Math.round(value * 100) / 100
        +  const d = digits(currency)
        +  const f = 10 ** d
        +  return Math.round(value * f) / f
         }
        """

    static func check(_ name: String, _ conclusion: String, _ title: String = "") -> JSON {
        ["name": name, "status": "completed", "conclusion": conclusion, "html_url": "https://ci.example.com/\(name)", "output": ["title": title]]
    }

    static func file(_ name: String, _ additions: Int, _ deletions: Int, _ patch: String, _ status: String = "modified") -> JSON {
        ["filename": name, "status": status, "additions": additions, "deletions": deletions, "changes": additions + deletions, "patch": patch]
    }

    static func refund(_ over: JSON = [:]) -> JSON {
        let base: JSON = [
            "title": "Refund in the invoice currency", "head": "fix-rounding", "base": "main", "sha": "sha1",
            "files": [
                file("src/billing/refunds.ts", 7, 4, patch),
                file("src/billing/currency.ts", 1, 1, "@@ -1 +1 @@\n-export const usd = 2\n+export const usd = digits('USD')"),
                file("logo.png", 0, 0, "", "added")
            ],
            "runs": [check("e2e", "success"), check("lint", "success")]
        ]
        return base.merging(over) { _, new in new }
    }
}

// swiftlint:enable line_length
