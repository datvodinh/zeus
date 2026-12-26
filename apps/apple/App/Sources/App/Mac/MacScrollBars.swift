#if os(macOS)
    import Foundation

    enum MacScrollBars {
        static func stayAway() {
            let key = "AppleShowScrollBars"
            let mine = UserDefaults.standard
            let everywhere = mine.persistentDomain(forName: UserDefaults.globalDomain)?[key] as? String
            if everywhere == "Always" { mine.removeObject(forKey: key) } else { mine.set("WhenScrolling", forKey: key) }
        }
    }
#endif
