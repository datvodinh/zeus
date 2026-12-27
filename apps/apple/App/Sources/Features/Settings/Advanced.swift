import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Advanced: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let s = model.settings {
            let most = Int(s.maxParallelPerSubscription), spend = Int(s.dailySpendCapUsd)
            Rows {
                PickCell(
                    "Threads at once",
                    selection: Binding(get: { most }, set: { v in model.changeSettings { $0.maxParallelPerSubscription = Int32(v) } }),
                    options: SettingsWords.numbers([1, 2, 3, 4, 5, 8], with: most), id: "threads-at-once")
                PickCell(
                    "Daily API key limit",
                    selection: Binding(get: { spend }, set: { v in model.changeSettings { $0.dailySpendCapUsd = Double(v) } }),
                    options: SettingsWords.numbers([0, 5, 10, 20, 50, 100], with: spend) { $0 == 0 ? "None" : "$\($0)" }, id: "key-spend")
                ModelCell(label: "New threads use", harness: "claude-code", model: s.defaultWorkerModel, id: "worker-model") { picked in
                    model.changeSettings { $0.defaultWorkerModel = picked }
                }
                PickCell(
                    "Time zone", selection: Binding(get: { HomeZone.shown(s.timeZone) }, set: { v in model.changeSettings { $0.timeZone = v } }),
                    options: SettingsWords.zones(with: HomeZone.shown(s.timeZone)), id: "time-zone")
            }
        }
    }
}
