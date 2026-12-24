import Foundation

public enum GlanceStore {
    public static var group: String? { Bundle.main.object(forInfoDictionaryKey: "AppGroup") as? String }

    public static var folder: URL? {
        group.flatMap { FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: $0) }
    }

    private static var file: URL? { folder?.appendingPathComponent("glance.json") }

    public static func read() -> Glance? {
        guard let file, let data = try? Data(contentsOf: file) else { return nil }
        return try? JSONDecoder().decode(Glance.self, from: data)
    }

    public static func write(_ glance: Glance) {
        guard let file, let data = try? JSONEncoder().encode(glance) else { return }
        try? data.write(to: file, options: .atomic)
    }

    public static func frameURL(_ name: String) -> URL? { folder?.appendingPathComponent(name) }

    public static func writeFrame(_ jpeg: Data, thread: String) -> String? {
        let name = "frame-\(thread.filter { $0.isLetter || $0.isNumber || $0 == "_" }).jpg"
        guard let place = frameURL(name) else { return nil }
        return (try? jpeg.write(to: place, options: .atomic)) != nil ? name : nil
    }

    public static func clear() {
        guard let folder, let items = try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil) else { return }
        for item in items where item.lastPathComponent == "glance.json" || item.lastPathComponent.hasPrefix("frame-") {
            try? FileManager.default.removeItem(at: item)
        }
    }
}

public enum GlanceLink {
    public static var scheme: String {
        let id = Bundle.main.bundleIdentifier ?? "app"
        return (id.hasSuffix(".widgets") ? String(id.dropLast(8)) : id).lowercased()
    }

    public static var inbox: URL? { URL(string: "\(scheme)://inbox") }
    public static func approval(_ id: String) -> URL? { URL(string: "\(scheme)://approval/\(id)") }
    public static func thread(_ id: String) -> URL? { URL(string: "\(scheme)://thread/\(id)") }
}
