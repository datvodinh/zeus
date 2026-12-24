public enum TurnEnds {
    public static func words(_ reason: String) -> String {
        switch reason {
        case "", "completed", "end_turn": return ""
        case "interrupted", "cancelled": return "Stopped"
        case "limited": return "Usage limit reached"
        case "max_tokens": return "Stopped at its length limit"
        case "error": return "Ended with an error"
        default:
            let words = reason.replacing("_", with: " ")
            return words.prefix(1).uppercased() + words.dropFirst()
        }
    }
}
