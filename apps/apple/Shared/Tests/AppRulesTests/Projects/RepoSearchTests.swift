import Testing

@testable import AppRules

private let all = [
    RepoSearch.Repo(name: "acme/web-shop"),
    RepoSearch.Repo(name: "acme/shop"),
    RepoSearch.Repo(name: "acme/shop-api", takenBy: "p1"),
    RepoSearch.Repo(name: "north/billing")
]

private func find(_ query: String, called: String? = "launch-site", near: Set<String> = []) -> RepoSearch.Found {
    RepoSearch.find(all, owners: ["acme", "north"], query: query, called: called) { near.contains($0) }
}

@Test func withoutWordsTheRepositoriesOnYourMachinesStandFirstAndTakenOnesLast() {
    let found = find("", near: ["north/billing"])
    #expect(found.groups.map(\.head) == ["On your machines", "Others", "Used by another project"])
    #expect(found.free.map(\.name) == ["north/billing", "acme/web-shop", "acme/shop"])
    #expect(find("").groups.first?.head == "Your repositories")
}

@Test func aWordRanksTheExactNameFirst() {
    #expect(find("shop").free.map(\.name) == ["acme/shop", "acme/web-shop"])
    #expect(find("web sh").free.map(\.name) == ["acme/web-shop"])
}

@Test func aPastedLinkFindsItsRepositoryAndOffersNoNewOne() {
    #expect(find("https://github.com/acme/shop.git").free.map(\.name) == ["acme/shop"])
    #expect(find("git@github.com:acme/shop").link == "acme/shop")
    let none = find("https://github.com/other/thing/pull/3")
    #expect(none.link == "other/thing")
    #expect(none.free.isEmpty && none.make.isEmpty)
}

@Test func aNewRepositoryIsOfferedForEachOwnerThatHasNoneOfThatName() {
    #expect(find("").make == [.init(owner: "acme", name: "launch-site"), .init(owner: "north", name: "launch-site")])
    #expect(find("Shop").make == [.init(owner: "north", name: "shop")])
    #expect(find("north/Pay desk").make == [.init(owner: "north", name: "pay-desk")])
    #expect(find("shop", called: nil).make.isEmpty)
}

@Test func theFoundLettersAndTheOwnerAreToldApart() {
    let pieces = RepoSearch.pieces("acme/web-shop", "shop")
    #expect(pieces.map(\.text) == ["acme/", "web-", "shop"])
    #expect(pieces.map(\.found) == [false, false, true])
    #expect(pieces.map(\.owner) == [true, false, false])
}

@Test func aProjectNameBecomesARepositoryNameAndBack() {
    #expect(RepoName.slug("  Billing web! ") == "billing-web")
    #expect(RepoName.slug("Caf\u{E9} \u{2014} menu") == "caf-menu")
    #expect(RepoName.title("acme/pricing-study") == "Pricing study")
    #expect(RepoName.line(["acme/shop", "north/shop"]) == "acme/shop, north/shop")
}
