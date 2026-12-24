import CoreGraphics
import Foundation
import ImageIO

@MainActor
final class Pictures {
    static let shared = Pictures()

    private struct Decoded: @unchecked Sendable {
        let image: CGImage?
    }

    private struct Bend: Hashable {
        let name: String
        let side: Int
        let out: Int
    }

    private var kept: [String: CGImage] = [:]
    private var large: [String] = []
    private var asked: [String: [() -> Void]] = [:]
    private var turns: [String: [CGImage]] = [:]
    private var bends: [Bend: CGImage] = [:]

    func picture(_ name: String, small: Bool, atOnce: Bool, then: @escaping () -> Void) -> CGImage? {
        let file = small ? name + "-s" : name
        if let image = kept[file] { return image }
        if small || atOnce { return keep(file, Self.decode(file), small: small) }
        let first = asked[file] == nil
        asked[file, default: []].append(then)
        if first {
            Task {
                let found = await Task.detached(priority: .userInitiated) { Decoded(image: Self.decode(file)) }.value
                _ = keep(file, found.image, small: false)
                for tell in asked.removeValue(forKey: file) ?? [] { tell() }
            }
        }
        return nil
    }

    private func keep(_ file: String, _ image: CGImage?, small: Bool) -> CGImage? {
        guard let image else { return nil }
        kept[file] = image
        guard !small else { return image }
        large.append(file)
        if large.count > 14 { kept.removeValue(forKey: large.removeFirst()) }
        return image
    }

    nonisolated private static func decode(_ file: String) -> CGImage? {
        guard let url = Bundle.module.resourceURL?.appending(path: "Pictures/\(file).webp"),
            let source = CGImageSourceCreateWithURL(url as CFURL, nil)
        else { return nil }
        return CGImageSourceCreateImageAtIndex(source, 0, [kCGImageSourceShouldCacheImmediately: true] as CFDictionary)
    }

    func frame(_ index: Int, of image: CGImage, name: String) -> CGImage {
        let key = "\(name)\(image.width)"
        if turns[key] == nil {
            let side = image.width / 4
            turns[key] = (0..<12).compactMap {
                image.cropping(to: CGRect(x: ($0 % 4) * side, y: ($0 / 4) * side, width: side, height: side))
            }
        }
        return turns[key]?[index % 12] ?? image
    }

    func bent(_ image: CGImage, name: String, ears: Double, side: Int) -> CGImage {
        let scale = Double(side) / Places.body.size
        let key = Bend(name: name, side: side, out: Int(whole(ears * 22 * scale * 2)))
        if key.out == 0 { return image }
        if let made = bends[key] { return made }
        guard let sheet = Self.sheet(side), let flat = Self.scaled(image, side) else { return image }
        let low = Int(whole((194 - Places.body.y) * scale))
        let from = Int(whole((156 - Places.body.y) * scale))
        let half = side / 2
        func put(_ x: Int, _ y: Int, _ wide: Int, _ high: Int, by: Double) {
            guard let part = flat.cropping(to: CGRect(x: x, y: y, width: wide, height: high)) else { return }
            sheet.draw(part, in: CGRect(x: Double(x) + by, y: Double(side - y - high), width: Double(wide), height: Double(high)))
        }
        put(0, low, side, side - low, by: 0)
        for y in from..<low {
            let up = Double(low - y) / Double(low - from)
            let out = Double(key.out) / 2 * up * up
            put(0, y, half, 1, by: -out)
            put(half, y, side - half, 1, by: out)
        }
        guard let made = sheet.makeImage() else { return image }
        if bends.count > 120 { bends.removeAll() }
        bends[key] = made
        return made
    }

    private static func sheet(_ side: Int) -> CGContext? {
        guard let space = CGColorSpace(name: CGColorSpace.sRGB) else { return nil }
        let sheet = CGContext(
            data: nil, width: side, height: side, bitsPerComponent: 8, bytesPerRow: 0, space: space,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
        sheet?.interpolationQuality = .high
        return sheet
    }

    private static func scaled(_ image: CGImage, _ side: Int) -> CGImage? {
        let sheet = sheet(side)
        sheet?.draw(image, in: CGRect(x: 0, y: 0, width: side, height: side))
        return sheet?.makeImage()
    }
}
