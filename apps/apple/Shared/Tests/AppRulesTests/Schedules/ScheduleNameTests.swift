import Testing

@testable import AppRules

struct ScheduleNameTests {
    @Test(arguments: [
        ("  Back up the database.  ", "Back up the database"),
        ("Check the deploy, please!?\nThen write it down", "Check the deploy, please"),
        ("Read every open issue and sort them by how old they are", "Read every open issue and sort them by how old"),
        (String(repeating: "a", count: 60), String(repeating: "a", count: 48)),
        ("", "")
    ])
    func namesFromTheFirstLine(words: String, name: String) {
        #expect(ScheduleName.from(words) == name)
    }
}
