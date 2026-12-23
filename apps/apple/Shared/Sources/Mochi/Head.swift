import Foundation

struct HeadLook: Equatable {
    var hat = "classic"
    var color = "clear"
    var item = ""
    var mood = Mood.ready
    var still = true
    var hand = false
}

struct Head {
    struct Body {
        var sy = Spring(0)
        var lean = Spring(0)
        var roll = Spring(0)
        var ears = Spring(0)
    }

    struct Hat {
        var y = Spring(0)
        var on = Spring(1)
        var roll = 0.0
        var spin = 0.0
        var speed = 0.0
    }

    struct Tool {
        var grown = Spring(1)
        var y = 0.0
        var roll = 0.0
        var sway = 0.0
        var use = 0.0
        var used = 0.0
    }

    struct Leaving {
        var item: String
        var grown: Double
        var y: Double
        var roll: Double
    }

    struct Shown {
        var hat = true
        var item = true
    }

    private(set) var look: HeadLook
    private(set) var mood: Mood
    private(set) var pose: Pose
    private(set) var open = (1.0, 1.0)
    private(set) var body = Body()
    private(set) var hat = Hat()
    private(set) var tool = Tool()
    private(set) var leaving: Leaving?
    private(set) var lift = 0.0
    private(set) var dim = 0.0
    private(set) var flat: Double
    private(set) var aside: Double
    private(set) var t = 0.0
    private var turn = 1.0

    init(_ look: HeadLook) {
        self.look = look
        mood = look.mood
        flat = look.mood == .sleep ? 1 : 0
        pose = look.mood.pose(0.1)
        aside = Self.room(look)
    }

    private static func room(_ look: HeadLook) -> Double {
        look.hand || (Places.spots[look.item]?.x ?? 0) > 300 ? 22 : 0
    }

    mutating func change(_ next: HeadLook, calm: Bool) {
        let was = look
        look = next
        if next.item != was.item {
            if !was.item.isEmpty, tool.grown.value > 0.1 {
                leaving = Leaving(item: was.item, grown: min(1, tool.grown.value), y: tool.y, roll: tool.roll)
            }
            tool.grown.rest(0)
        }
        if next.hat != was.hat { hat.on.rest(0) }
        if next.mood != was.mood {
            turn = 0
            if calm || next.still { arrive() }
        }
    }

    private mutating func arrive() {
        mood = look.mood
        t = 0
        turn = 1
        flat = look.mood == .sleep ? 1 : 0
    }

    mutating func beat(_ seconds: Double, calm: Bool, shown: Shown = Shown(), toward: (x: Double, z: Double)? = nil) {
        let rest = calm || look.still
        let dt = rest ? 0 : seconds
        if rest, mood != look.mood { arrive() }
        t += dt
        var lids = 1.0
        if turn < 1 {
            let before = turn
            turn = min(1, before + dt / 0.3)
            if before < 0.3, turn >= 0.3 {
                mood = look.mood
                t = 0
                body.sy.velocity -= 0.9
            }
            lids = turn < 0.3 ? 1 - 0.8 * turn / 0.3 : 0.2 + 0.8 * min(1, (turn - 0.3) / 0.35)
        }
        pose = mood.pose(rest ? 0.1 : t, toward: toward)
        open = (max(0.05, pose.eyes[0].open * lids), max(0.05, pose.eyes[1].open * lids))
        moveBody(dt)
        moveHat(dt, shown: shown.hat)
        moveTool(dt, rest: rest, shown: shown.item)
    }

    private mutating func moveBody(_ dt: Double) {
        let wants = (sy: pose.sy, lean: pose.lean, roll: pose.roll)
        if dt > 0 {
            body.sy.pull(to: wants.sy, stiff: 210, damp: 15, seconds: dt)
            body.lean.pull(to: wants.lean, stiff: 210, damp: 15, seconds: dt)
            body.roll.pull(to: wants.roll, stiff: 210, damp: 15, seconds: dt)
            body.ears.pull(to: pose.ears - body.lean.velocity * 0.5, stiff: 210, damp: 15, seconds: dt)
        } else {
            body.sy.rest(wants.sy)
            body.lean.rest(wants.lean)
            body.roll.rest(wants.roll)
            body.ears.rest(pose.ears)
        }
        let asleep = look.mood == .sleep ? 1.0 : 0
        lift = mix(lift, pose.lift, dt > 0 ? near(40, dt) : 1)
        dim = mix(dim, pose.dim, dt > 0 ? near(9, dt) : 1)
        flat = mix(flat, asleep, dt > 0 ? near(13, dt) : 1)
        if abs(flat - asleep) < 0.004 { flat = asleep }
    }

    private mutating func moveHat(_ dt: Double, shown: Bool) {
        let sits = lift + body.sy.value * 0.8
        let wears = look.hat != "classic"
        if dt > 0, wears {
            hat.y.pull(to: sits, stiff: 320, damp: 17, seconds: dt, steps: 1)
            hat.roll = mix(hat.roll, body.roll.value, near(13, dt))
        } else {
            hat.y.rest(sits)
            hat.roll = body.roll.value
        }
        if look.hat == "propeller" {
            hat.speed = mix(hat.speed, Places.spins[mood.rawValue] ?? 4, near(3, dt))
            hat.spin = (hat.spin + hat.speed * dt).truncatingRemainder(dividingBy: 12)
        }
        Self.grow(&hat.on, there: wears, shown: shown, stiff: 230, dt)
    }

    private static func grow(_ spring: inout Spring, there: Bool, shown: Bool, stiff: Double, _ dt: Double) {
        if dt == 0 || !there {
            spring.rest(1)
        } else if shown, spring.value != 1 || spring.velocity != 0 {
            spring.pull(to: 1, stiff: stiff, damp: 19, seconds: dt)
            if spring.settled(1) { spring.rest(1) }
        }
    }

    private mutating func moveTool(_ dt: Double, rest: Bool, shown: Bool) {
        Self.grow(&tool.grown, there: !look.item.isEmpty, shown: shown && leaving == nil, stiff: 250, dt)
        if var going = leaving {
            going.grown = dt > 0 ? going.grown - dt / 0.12 : 0
            leaving = going.grown > 0 ? going : nil
        }
        aside = dt > 0 ? mix(aside, Self.room(look), near(12, dt)) : Self.room(look)
        guard let at = Places.spots[look.item] else { return }
        let inUse = Places.madeFor[look.item] == mood.rawValue
        tool.use = mix(tool.use, inUse ? 1 : 0, dt > 0 ? near(6, dt) : 1)
        tool.sway += dt * 1.7
        tool.used += dt * (inUse ? (mood == .search ? 3.2 : 8.5) : 0)
        tool.y = 0
        tool.roll = 0
        guard at.floats else { return }
        if !rest {
            let idle = (1 - tool.use) * (1 - dim) * (1 - 0.6 * flat)
            tool.y = 3 * sin(tool.sway) * idle
            tool.roll = 0.035 * sin(tool.sway * 0.8) * idle + (mood == .search ? 0.16 : 0.12) * sin(tool.used) * tool.use
        }
        tool.y -= lift * (look.item == "balloon" ? 70 : 36)
    }

    func key(_ pixels: Int) -> Int {
        let q = Double(pixels) * 2
        var into = Hasher()
        for (i, eye) in pose.eyes.enumerated() {
            into.combine(Int(whole(eye.gaze.x * 40)))
            into.combine(Int(whole(eye.gaze.z * 40)))
            into.combine(Int(whole(eye.x * 80)))
            into.combine(Int(whole(eye.z * 80)))
            into.combine(Int(whole((i == 0 ? open.0 : open.1) * q * 0.2)))
            for at in [0, 5, 10, 15, 20, 30] where at < eye.outline.dots.count {
                into.combine(Int(whole(eye.outline.dots[at].x * Double(pixels) * 0.4)))
                into.combine(Int(whole(eye.outline.dots[at].z * Double(pixels) * 0.4)))
            }
        }
        let rest = [
            tool.y / 200, tool.roll / 3, hat.y.value, hat.roll, tool.grown.value * 0.3, (leaving?.grown ?? 0) * 0.3, hat.on.value * 0.2,
            aside / 400, body.sy.value, body.lean.value, body.roll.value, body.ears.value, lift, dim, flat,
        ]
        for value in rest { into.combine(Int(whole(value * q))) }
        into.combine(Int(hat.spin))
        into.combine(look.hat == "halo" ? Int(whole(9 * sin(t * 2.1))) : 0)
        into.combine(pixels)
        return into.finalize()
    }
}
