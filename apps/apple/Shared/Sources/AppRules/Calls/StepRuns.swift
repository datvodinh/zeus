public enum StepRuns {
    public static func of(_ entries: [CallWords.Entry], inTurn: Bool) -> [Range<Int>] {
        var runs: [Range<Int>] = []
        var last: String?
        for (i, entry) in entries.enumerated() {
            let kind = joins(entry, inTurn: inTurn)
            if let kind, kind == last, let run = runs.popLast() {
                runs.append(run.lowerBound..<i + 1)
            } else {
                runs.append(i..<i + 1)
            }
            last = kind
        }
        return runs
    }

    private static func joins(_ entry: CallWords.Entry, inTurn: Bool) -> String? {
        guard case .call(let call) = entry, !(inTurn && call.running), !call.failed, call.kind != "computer" else { return nil }
        return call.kind
    }
}
