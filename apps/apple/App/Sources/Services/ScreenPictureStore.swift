#if os(iOS)
    import AppRules
    import ClientKit
    import Foundation
    import Observation

    /// The newest picture of each computer's own screen, on this device only: readable while it is unlocked, left out
    /// of backups, gone on switch-off, unpair and sign-out (security.md). The file's date is when it was taken.
    @MainActor
    @Observable
    final class ScreenPictureStore {
        static let shared = ScreenPictureStore()

        struct Picture {
            let image: PlatformImage
            let takenMs: Int64
        }

        private(set) var revision = 0
        @ObservationIgnored private var memory: [String: Picture] = [:]
        @ObservationIgnored private var folderMade = false

        nonisolated private static var folder: URL {
            let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first ?? FileManager.default.temporaryDirectory
            return base.appending(path: "ScreenPictures", directoryHint: .isDirectory)
        }

        private var folder: URL { Self.folder }

        private func file(_ machine: String) -> URL {
            let name = machine.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? "machine"
            return folder.appending(path: "\(name).jpg", directoryHint: .notDirectory)
        }

        func picture(_ machine: String) -> Picture? {
            _ = revision
            if let hit = memory[machine] { return hit }
            let url = file(machine)
            guard let data = try? Data(contentsOf: url), let image = PlatformImage(data: data) else { return nil }
            let date = (try? url.resourceValues(forKeys: [.contentModificationDateKey]))?.contentModificationDate
            let p = Picture(image: image, takenMs: Int64((date?.timeIntervalSince1970 ?? 0) * 1000))
            memory[machine] = p
            return p
        }

        /// Keeps a picture the person's screen sent, when it is newer than the one kept.
        func ingest(_ machine: String, jpeg: Data, takenMs: Int64) {
            guard PictureRules.accepts(stored: picture(machine)?.takenMs, incoming: takenMs), let image = PlatformImage(data: jpeg) else { return }
            memory[machine] = Picture(image: image, takenMs: takenMs)
            write(machine, jpeg, takenMs)
            revision += 1
        }

        func delete(_ machine: String) {
            let had = memory.removeValue(forKey: machine) != nil
            let url = file(machine)
            let onDisk = FileManager.default.fileExists(atPath: url.path)
            try? FileManager.default.removeItem(at: url)
            if had || onDisk { revision += 1 }
        }

        func deleteAll() {
            memory = [:]
            Self.wipeFiles()
            folderMade = false
            revision += 1
        }

        /// Removes every kept picture from disk, from any thread (the test reset runs before the app has a window).
        nonisolated static func wipeFiles() {
            try? FileManager.default.removeItem(at: folder)
        }

        /// Drops the pictures of machines that are no longer paired.
        func prune(paired: Set<String>) {
            let names = (try? FileManager.default.contentsOfDirectory(atPath: folder.path)) ?? []
            let stored = Set(names.compactMap { $0.hasSuffix(".jpg") ? String($0.dropLast(4)).removingPercentEncoding : nil })
            for gone in PictureRules.stale(stored: stored.union(memory.keys), paired: paired) { delete(gone) }
        }

        private func write(_ machine: String, _ jpeg: Data, _ takenMs: Int64) {
            let fm = FileManager.default
            if !folderMade {
                try? fm.createDirectory(at: folder, withIntermediateDirectories: true, attributes: [.protectionKey: FileProtectionType.complete])
                var dir = folder
                var values = URLResourceValues()
                values.isExcludedFromBackup = true
                try? dir.setResourceValues(values)
                folderMade = true
            }
            var url = file(machine)
            // Complete protection makes a write fail while the phone is locked; the picture then lives in memory only.
            guard (try? jpeg.write(to: url, options: [.atomic, .completeFileProtection])) != nil else { return }
            var values = URLResourceValues()
            values.isExcludedFromBackup = true
            try? url.setResourceValues(values)
            try? fm.setAttributes([.modificationDate: Date(timeIntervalSince1970: Double(takenMs) / 1000)], ofItemAtPath: url.path)
        }
    }
#endif
