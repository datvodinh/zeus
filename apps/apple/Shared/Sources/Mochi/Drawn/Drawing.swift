import CoreGraphics

struct Paper: Hashable, Sendable {
    var pixels: Int
    var dots: Double
    var dark: Bool

    var scale: Double { Double(pixels) / Places.view.size }
}

struct Shot: Hashable, Sendable {
    var look: HeadLook
    var paper: Paper
}

enum Part: Int, CaseIterable, Sendable { case pool, body, asleep, eyes, hat, under, leaving, shade, item }

enum Art: Hashable, Sendable {
    case glow(Glow)
    case cut(Cut, turn: Int)
    case eyes(Eyes)
}

struct Sprite: Sendable {
    var art: Art
    var at: CGAffineTransform
    var strength: Double
    var snaps = false
    var hop = 0
}

struct Drawing {
    private struct Placed {
        let file: String
        let at: CGAffineTransform
        let box: CGRect
        let shows: CGRect
        let strength: Double
    }

    private struct Held {
        let name: String
        let grown: Double
        let y: Double
        let roll: Double
    }

    private static let middle = EyePlace.middle
    private static let body = CGRect(x: Places.body.x, y: Places.body.y, width: Places.body.size, height: Places.body.size)
    private static let sheet = CGRect(x: 0, y: 0, width: 448, height: 448)
    private static let seen = (
        awake: CGRect(x: 88, y: 150, width: 272, height: 274), asleep: CGRect(x: 64, y: 258, width: 320, height: 174),
        top: CGRect(x: 88, y: 38, width: 272, height: 226), worn: CGRect(x: 66, y: 156, width: 316, height: 292)
    )

    let shot: Shot
    private let k: Double
    private var eyePlace: EyePlace
    private var cuts: [String: Cut.Fit] = [:]

    init(_ shot: Shot) {
        self.shot = shot
        k = shot.paper.scale
        eyePlace = EyePlace(shot)
    }

    mutating func sprites(_ head: Head) -> [Sprite?] {
        var parts = [Sprite?](repeating: nil, count: Part.allCases.count)
        let page = page(head)
        let stands = stands(head, page)
        parts[Part.pool.rawValue] = pool(head, page)
        if head.flat < 1 { parts[Part.body.rawValue] = cut(awake(head, stands), upright: 0, turn: bend(head)) }
        if head.flat > 0 { parts[Part.asleep.rawValue] = cut(asleep(head, stands), upright: 1) }
        parts[Part.eyes.rawValue] = eyePlace.sprite(head, stands)
        if let hat = hat(head, page, stands) { parts[Part.hat.rawValue] = cut(hat, turn: Int(head.hat.spin)) }
        if let going = head.leaving {
            let held = Held(name: going.item, grown: going.grown, y: going.y, roll: going.roll)
            parts[Part.under.rawValue] = shade(held, head, page)
            parts[Part.leaving.rawValue] = item(held, head, page).flatMap { cut($0) }
        }
        let held = Held(
            name: head.look.item, grown: head.tool.grown.value, y: head.tool.y.value + head.tool.rise, roll: head.tool.roll.value)
        parts[Part.shade.rawValue] = shade(held, head, page)
        parts[Part.item.rawValue] = item(held, head, page).flatMap { cut($0) }
        return parts
    }

    private func page(_ head: Head) -> CGAffineTransform {
        CGAffineTransform(a: k, b: 0, c: 0, d: k, tx: -(Places.view.x + head.aside) * k, ty: -Places.view.y * k)
    }

    private func stands(_ head: Head, _ page: CGAffineTransform) -> CGAffineTransform {
        CGAffineTransform(a: 1, b: 0, c: -head.body.lean.value, d: 1, tx: 0, ty: 0)
            .concatenating(
                page.translatedBy(x: Self.middle, y: Places.floor - head.lift * 116).rotated(by: head.body.roll.value * (1 - head.flat))
            )
            .scaledBy(x: wide(head), y: 1 + head.body.sy.value)
            .translatedBy(x: -Self.middle, y: -Places.floor)
    }

    private func wide(_ head: Head) -> Double { 1 - head.body.sy.value * 0.55 }

    private func faded(_ head: Head) -> Double { 1 - 0.35 * head.dim }

    private func pool(_ head: Head, _ page: CGAffineTransform) -> Sprite? {
        guard let pair = Places.pools[shot.look.color] ?? Places.pools["clear"] else { return nil }
        let high = 1 - min(0.55, head.lift * 1.5)
        let reach = mix(104, 138, head.flat) * wide(head) * (0.72 + 0.28 * high)
        return glow(
            Glow(tint: shot.paper.dark ? pair.dark : pair.light, middle: 0.62, soft: 0.55),
            page.translatedBy(x: Self.middle, y: Places.floor + 1).scaledBy(x: reach, y: reach * 0.085),
            (shot.paper.dark ? 0.3 : 0.34) * high * (1 - 0.5 * head.dim))
    }

    private func glow(_ glow: Glow, _ at: CGAffineTransform, _ strength: Double) -> Sprite {
        Sprite(art: .glow(glow), at: at.scaledBy(x: 2, y: 2).translatedBy(x: -0.5, y: -0.5), strength: strength)
    }

    private func awake(_ head: Head, _ stands: CGAffineTransform) -> Placed {
        let flat = head.flat
        let at = stands.translatedBy(x: Self.middle, y: Places.floor).scaledBy(x: 1 + 0.28 * flat, y: 1 - 0.42 * flat)
            .translatedBy(x: -Self.middle, y: -Places.floor)
        return Placed(
            file: "body/\(color)-ready", at: at, box: Self.body, shows: Self.seen.awake,
            strength: (1 - 0.5 * head.dim) * pow(1 - flat, 0.6))
    }

    private func asleep(_ head: Head, _ stands: CGAffineTransform) -> Placed {
        let awake = 1 - head.flat
        let at = stands.translatedBy(x: Self.middle, y: Places.floor).scaledBy(x: 1 - 0.2 * awake, y: 1 + 0.6 * awake)
            .translatedBy(x: -Self.middle, y: -Places.floor - 6.4)
        return Placed(file: "body/\(color)-sleep", at: at, box: Self.body, shows: Self.seen.asleep, strength: pow(head.flat, 0.6))
    }

    private var color: String { shot.look.color.isEmpty ? "clear" : shot.look.color }

    private func bend(_ head: Head) -> Int { Int(whole(head.body.ears.value * 22 * k / Cut.step(k))) }

    private func hat(_ head: Head, _ page: CGAffineTransform, _ stands: CGAffineTransform) -> Placed? {
        let name = shot.look.hat
        guard !name.isEmpty, name != "classic" else { return nil }
        let on = head.hat.on.value
        let flat = head.flat
        let strength = faded(head) * clamp(on * 1.6, 0, 1)
        if let fit = Places.worn[name] {
            func now(_ pair: (awake: Double, flat: Double)) -> Double { pair.awake + pair.flat * flat }
            let at = stands.translatedBy(x: Self.middle, y: fit.at + now(fit.dy) - 46 * (1 - on))
                .scaledBy(x: now(fit.wide), y: now(fit.high))
                .translatedBy(x: -Self.middle, y: -fit.at)
            return Placed(file: "look/\(name)", at: at, box: Self.sheet, shows: Self.seen.worn, strength: strength)
        }
        let high = mix(222.6 * (1 + head.body.sy.value), 117, flat)
        let tilt = head.body.roll.value * (1 - flat)
        let drops = clamp((head.hat.y.value - head.lift - head.body.sy.value * 0.8) * 70, -3, 16)
        let x = Self.middle + high * (sin(tilt) + head.body.lean.value) + (name == "flower" ? 26 * flat : 0)
        let y = Places.floor - 52 * (1 - on) - head.lift * 116 - high * cos(tilt) - drops + head.hat.hover.value
        let at = page.translatedBy(x: x, y: y).rotated(by: head.hat.roll + head.body.lean.value * 0.6).translatedBy(x: -Self.middle, y: -195)
        return Placed(file: "look/\(name)", at: at, box: Self.sheet, shows: Self.seen.top, strength: strength)
    }

    private func item(_ held: Held, _ head: Head, _ page: CGAffineTransform) -> Placed? {
        guard let spot = Places.spots[held.name], held.grown >= 0.01 else { return nil }
        let size = 176 * spot.scale
        let rise = spot.floats ? held.y + (held.name == "balloon" ? 34 : 48) * head.flat : 0
        var at = page.translatedBy(x: left(spot, head), y: spot.y + rise)
        if spot.floats { at = at.rotated(by: held.roll) }
        let box = CGRect(x: -spot.hold.x * size, y: -spot.hold.y * size, width: size, height: size)
        return Placed(
            file: "item/\(held.name)", at: at.scaledBy(x: held.grown, y: held.grown), box: box, shows: box,
            strength: faded(head) * min(1, held.grown * 1.5))
    }

    private func left(_ spot: Spot, _ head: Head) -> Double { spot.x + (spot.x > 300 ? 16 : 146) * head.flat }

    private func shade(_ held: Held, _ head: Head, _ page: CGAffineTransform) -> Sprite? {
        guard let spot = Places.spots[held.name], !spot.floats, held.grown >= 0.01 else { return nil }
        let under = shot.paper.dark ? Places.shades.dark : Places.shades.light
        let reach = 176 * spot.scale * held.grown * 0.44
        return glow(
            Glow(tint: under.tint, middle: 0.6, soft: under.strength.1 / under.strength.0),
            page.translatedBy(x: left(spot, head), y: spot.y - 3).scaledBy(x: reach, y: reach * 0.12),
            under.strength.0 * faded(head) * min(1, held.grown * 1.5))
    }

    private mutating func cut(_ placed: Placed, upright: Double? = nil, turn: Int = 0) -> Sprite? {
        guard let fit = cuts[placed.file] ?? fitted(placed.file, flat: upright ?? (shot.look.mood == .sleep ? 1 : 0)) else { return nil }
        cuts[placed.file] = fit
        return Sprite(art: .cut(fit.cut, turn: turn), at: fit.square.concatenating(placed.at), strength: placed.strength)
    }

    private func fitted(_ file: String, flat: Double) -> Cut.Fit? {
        let head = Head.upright(shot.look, flat: flat)
        let page = page(head)
        let stands = stands(head, page)
        let name = String(file.split(separator: "/").last ?? "")
        let rest = [
            awake(head, stands), asleep(head, stands), hat(head, page, stands),
            item(Held(name: name, grown: 1, y: 0, roll: 0), head, page)
        ].compactMap { $0 }.first { $0.file == file }
        return rest.map {
            Cut.fit(file + (shot.paper.dark ? "-dark" : "-light"), small: shot.paper.pixels <= 350, at: $0.at, box: $0.box, shows: $0.shows)
        }
    }
}
