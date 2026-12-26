import CoreGraphics
import Foundation
import ImageIO
import Synchronization

final class Pictures: Sendable {
    static let shared = Pictures()

    private struct Picture: @unchecked Sendable {
        let image: CGImage

        var bytes: Int { image.bytesPerRow * image.height }
    }

    private struct Shelf<Key: Hashable & Sendable>: Sendable {
        let most: Int
        var kept: [Key: Picture] = [:]
        var order: [Key] = []
        var bytes = 0

        mutating func keep(_ picture: Picture, _ key: Key) {
            guard kept.updateValue(picture, forKey: key) == nil else { return }
            order.append(key)
            bytes += picture.bytes
            while bytes > most, order.count > 1 {
                bytes -= kept.removeValue(forKey: order.removeFirst())?.bytes ?? 0
            }
        }
    }

    private static let glow = 96
    private let made = Mutex(Shelf<Art>(most: 40 << 20))
    private let files = Mutex(Shelf<String>(most: 20 << 20))

    func kept(_ art: Art) -> CGImage? { made.withLock { $0.kept[art] }?.image }

    func image(_ art: Art) -> CGImage? {
        if let image = kept(art) { return image }
        guard let image = make(art) else { return nil }
        let picture = Picture(image: image)
        made.withLock { $0.keep(picture, art) }
        return image
    }

    func file(_ name: String) -> CGImage? {
        if let image = files.withLock({ $0.kept[name] })?.image { return image }
        guard let url = Bundle.module.resourceURL?.appending(path: "Pictures/\(name).webp"),
            let source = CGImageSourceCreateWithURL(url as CFURL, nil),
            let image = CGImageSourceCreateImageAtIndex(source, 0, [kCGImageSourceShouldCacheImmediately: true] as CFDictionary)
        else { return nil }
        let picture = Picture(image: image)
        files.withLock { $0.keep(picture, name) }
        return image
    }

    private func make(_ art: Art) -> CGImage? {
        switch art {
        case .glow(let glow): Self.shine(glow)
        case .eyes(let eyes): Self.fill(eyes)
        case .cut(let cut, let turn):
            if cut.file.hasPrefix("body/"), turn != 0 {
                image(.cut(cut, turn: 0)).flatMap { Self.bend($0, cut, by: turn) }
            } else {
                file(cut.file).flatMap { Self.fit($0, cut, frame: turn) }
            }
        }
    }

    private static func sheet(_ wide: Int, _ high: Int) -> CGContext? {
        guard let space = CGColorSpace(name: CGColorSpace.sRGB) else { return nil }
        let sheet = CGContext(
            data: nil, width: wide, height: high, bitsPerComponent: 8, bytesPerRow: 0, space: space,
            bitmapInfo: CGImageAlphaInfo.premultipliedFirst.rawValue | CGBitmapInfo.byteOrder32Little.rawValue)
        sheet?.interpolationQuality = .high
        return sheet
    }

    private static func fit(_ image: CGImage, _ cut: Cut, frame: Int) -> CGImage? {
        let sheet = sheet(cut.wide, cut.high)
        let box = CGRect(x: cut.x, y: Double(cut.high) - cut.y - cut.height, width: cut.width, height: cut.height)
        if cut.file.hasPrefix("look/propeller") {
            let side = image.width / 4
            let part = CGRect(x: (frame % 4) * side, y: (frame / 4 % 3) * side, width: side, height: side)
            image.cropping(to: part).map { sheet?.draw($0, in: box) }
        } else {
            sheet?.draw(image, in: box)
        }
        return sheet?.makeImage()
    }

    private static func bend(_ image: CGImage, _ cut: Cut, by: Int) -> CGImage? {
        guard let sheet = sheet(cut.wide, cut.high) else { return nil }
        func row(_ y: Double) -> Int { Int(whole(cut.y + (y - Places.body.y) / Places.body.size * cut.height)) }
        func put(_ x: Int, _ y: Int, _ wide: Int, _ high: Int, by: Double) {
            guard let part = image.cropping(to: CGRect(x: x, y: y, width: wide, height: high)) else { return }
            sheet.draw(part, in: CGRect(x: Double(x) + by, y: Double(cut.high - y - high), width: Double(wide), height: Double(high)))
        }
        let low = row(194)
        let from = row(156)
        let half = Int(whole(cut.x + cut.width / 2))
        put(0, low, cut.wide, cut.high - low, by: 0)
        for y in from..<low {
            let up = Double(low - y) / Double(low - from)
            let out = Double(by) * Cut.step(cut.height / Places.body.size) * up * up
            put(0, y, half, 1, by: -out)
            put(half, y, cut.wide - half, 1, by: out)
        }
        return sheet.makeImage()
    }

    private static func shine(_ glow: Glow) -> CGImage? {
        guard let sheet = sheet(Self.glow, Self.glow), let space = CGColorSpace(name: CGColorSpace.sRGB) else { return nil }
        let tint = glow.tint
        func ink(_ alpha: Double) -> CGColor { CGColor(srgbRed: tint.red, green: tint.green, blue: tint.blue, alpha: alpha) }
        let stops = [ink(1), ink(glow.soft), ink(0)]
        guard let gradient = CGGradient(colorsSpace: space, colors: stops as CFArray, locations: [0, glow.middle, 1]) else { return nil }
        let middle = CGPoint(x: Double(Self.glow) / 2, y: Double(Self.glow) / 2)
        sheet.drawRadialGradient(gradient, startCenter: middle, startRadius: 0, endCenter: middle, endRadius: middle.x, options: [])
        return sheet.makeImage()
    }

    private static func fill(_ eyes: Eyes) -> CGImage? {
        let (wide, high) = eyes.pixels
        let ink = eyes.dark ? Places.ink.dark : Places.ink.light
        let sheet = sheet(wide, high)
        sheet?.setFillColor(CGColor(srgbRed: ink.red, green: ink.green, blue: ink.blue, alpha: 1))
        sheet?.fill(
            eyes.runs.map {
                CGRect(x: 1 + $0.x * eyes.side, y: high - 1 - ($0.y + 1) * eyes.side, width: $0.wide * eyes.side, height: eyes.side)
            })
        return sheet?.makeImage()
    }
}
