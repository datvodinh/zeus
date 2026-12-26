#if os(iOS)
    import ClientKit
    import DesignSystem
    import Photos
    import SwiftUI
    import UIKit

    struct OpensAttach: ViewModifier {
        let project: String
        @Binding var open: Bool

        func body(content: Content) -> some View {
            if Kit.wide {
                content.popover(isPresented: $open, arrowEdge: .bottom) {
                    VStack(spacing: Kit.now.gap) { AttachList(project: project) }
                        .padding(12)
                        .frame(width: 340)
                        .environment(\.ground, .sheet)
                        .presentationBackground(Theme.sheet)
                        .region("attach-sheet")
                }
            } else {
                content.sheet(isPresented: $open) { SheetPage("Add") { AttachList(project: project) }.region("attach-sheet") }
            }
        }
    }

    private struct AttachList: View {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav
        @Environment(\.dismiss) private var dismiss
        let project: String
        @State private var photos = RecentPhotos()
        @State private var adding: Adding?
        @State private var schedules = false

        var body: some View {
            if photos.shows { strip }
            Rows {
                if UIImagePickerController.isSourceTypeAvailable(.camera) { row("Camera", .camera) }
                row("Photos", .photos)
                row("Files", .files)
                row("Project Files", .project)
            }
            .modifier(Adds(project: project, adding: $adding) { dismiss() })
            .task { await photos.load() }
            .onDisappear { if schedules { nav.newSchedule = ScheduleDraftIn(project: project) } }
            last.animation(.fade, value: photos.picked.isEmpty)
        }

        private var strip: some View {
            let edge: CGFloat = Kit.pick(18, pad: 12, mac: 12)
            return ScrollView(.horizontal) {
                LazyHStack(spacing: 8) {
                    if let all = photos.all {
                        ForEach(all, id: \.localIdentifier) { asset in
                            RecentPhoto(asset: asset, on: photos.picked.contains(asset.localIdentifier)) { photos.pick(asset.localIdentifier) }
                        }
                    } else {
                        ForEach(0..<5, id: \.self) { _ in Theme.fill.frame(width: RecentPhoto.side, height: RecentPhoto.side).pictured(17) }
                    }
                }
            }
            .scrollIndicators(.never)
            .contentMargins(.horizontal, edge, for: .scrollContent)
            .frame(height: RecentPhoto.side)
            .padding(.horizontal, -edge)
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("attach-photos-strip")
        }

        private var last: some View {
            let chosen = photos.picked.count
            return ZStack {
                Rows {
                    Cell("New Schedule") {
                        schedules = true
                        dismiss()
                    }
                    .accessibilityIdentifier("composer-new-schedule")
                }
                .opacity(chosen == 0 ? 1 : 0)
                .allowsHitTesting(chosen == 0)
                .accessibilityHidden(true, isEnabled: chosen > 0)
                Button("Add \(chosen) \(chosen == 1 ? "Photo" : "Photos")", action: add)
                    .buttonStyle(.main.wide)
                    .opacity(chosen == 0 ? 0 : 1)
                    .allowsHitTesting(chosen > 0)
                    .accessibilityHidden(true, isEnabled: chosen == 0)
                    .accessibilityIdentifier("attach-add-photos")
            }
        }

        private func row(_ words: String, _ what: Adding) -> some View {
            Cell(words) { adding = what }.accessibilityIdentifier("attach-\(what == .project ? "project-files" : what.rawValue)")
        }

        private func add() {
            let chosen = photos.chosen
            Task { [model, project] in
                for asset in chosen {
                    guard let data = await RecentPhotos.data(asset) else { continue }
                    if let out = await Outgoing.photo(data, name: RecentPhotos.name(asset)) { model.attach(out, to: project) }
                }
            }
            dismiss()
        }
    }

    private struct RecentPhoto: View {
        static let side: CGFloat = 88

        @Environment(\.displayScale) private var scale
        let asset: PHAsset
        let on: Bool
        let press: () -> Void
        @State private var image: UIImage?

        var body: some View {
            Button(action: press) {
                ZStack {
                    Theme.fill
                    if let image { Image(uiImage: image).resizable().scaledToFill().transition(.opacity).accessibilityHidden(true) }
                }
                .frame(width: Self.side, height: Self.side)
                .overlay(alignment: .topTrailing) {
                    Image(systemName: on ? "checkmark.circle.fill" : "circle")
                        .font(.system(size: 21, weight: .medium))
                        .symbolRenderingMode(.palette)
                        .foregroundStyle(on ? Theme.onAccent : Theme.onPicture, on ? Theme.accent : Theme.onPicture)
                        .shadow(color: Theme.pictureScrim, radius: 2)
                        .padding(6)
                        .accessibilityHidden(true)
                }
                .pictured(17)
            }
            .buttonStyle(.press)
            .sensoryFeedback(.selection, trigger: on)
            .accessibilityLabel("Photo")
            .accessibilityAddTraits(on ? .isSelected : [])
            .accessibilityIdentifier("attach-recent")
            .task(id: asset.localIdentifier) {
                let found = await RecentPhotos.picture(asset, side: Self.side * scale)
                withAnimation(.fade) { image = found }
            }
        }
    }
#endif
