import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactPage: View {
    @Environment(Client.self) private var client
    let project: String
    let name: String
    @State private var held: ArtifactVm?
    @State private var picked = false

    var body: some View {
        let chat = client.chat(project)
        let live = chat.artifacts.first { $0.name == name }
        let shown = held ?? live
        Group {
            if let live, let shown {
                ArtifactViewer(a: shown, live: live, picked: picked) { v in
                    held = v
                    picked = v.version < live.version
                }
            } else {
                Loading(ready: chat.loaded) {
                    Gone(what: .file)
                } skeleton: {
                    DocBones().screen()
                }.bar(BarName(name: "File", plain: true))
            }
        }
        .region("artifact-viewer")
        .onChange(of: live?.version, initial: true) { if held == nil { held = live } }
        .task(id: shown?.version) { if let shown { ArtifactsSeen.shared.mark(project, name, shown.version) } }
        .task(id: project) { await client.watching([Streams.chat(project)]) }
    }
}
