import Foundation

struct HeadLook: Hashable, Sendable {
    var hat = "classic"
    var color = "clear"
    var item = ""
    var mood = Mood.ready
    var hand = false

    var room: Double { !hand && (Places.spots[item]?.x ?? 0) > 300 ? 22 : 0 }
}

struct Head: Sendable {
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
        var hover = Drift()
        var spin = 0.0
        var speed = 0.0
    }

    struct Tool {
        var grown = Spring(1)
        var y = Drift()
        var roll = Drift()
        var use = 0.0
        var rise = 0.0
    }

    struct Leaving {
        var item: String
        var grown: Double
        var y: Double
        var roll: Double
    }

    private(set) var look: HeadLook
    private(set) var rests: Bool
    private(set) var mood: Mood
    private(set) var pose: Pose
    private(set) var body = Body()
    var hat = Hat()
    private(set) var tool = Tool()
    private(set) var leaving: Leaving?
    private(set) var lift = 0.0
    private(set) var dim = 0.0
    private(set) var flat = 0.0
    private(set) var aside = 0.0
    private(set) var frame: Int
    private var turn = 1.0
    private var jumps = false

    init(_ look: HeadLook, rests: Bool, from: Double? = nil) {
        self.look = look
        self.rests = rests
        mood = look.mood
        frame = Int(whole((from ?? look.mood.still) * Mood.pace))
        pose = look.mood.pose(look.mood.still)
        body = Body(sy: Spring(pose.sy), lean: Spring(pose.lean), roll: Spring(pose.roll), ears: Spring(pose.ears))
        lift = pose.lift
        dim = pose.dim
        flat = asleep
        aside = look.room
        hat.y.rest(sits)
        hat.roll = pose.roll
        hat.speed = Self.spins(look)
        tool.use = inUse ? 1 : 0
        tool.rise = -lift * reach
    }

    static func upright(_ look: HeadLook, flat: Double) -> Self {
        var head = Self(look, rests: true)
        head.body = Body()
        head.hat = Hat()
        head.tool = Tool()
        head.lift = 0
        head.flat = flat
        return head
    }

    static func spins(_ look: HeadLook) -> Double { look.hat == "propeller" ? Places.spins[look.mood.rawValue] ?? 4 : 0 }

    var t: Double { Double(frame % mood.frames) / Mood.pace }
    var open: (Double, Double) { (max(0.05, pose.eyes[0].open * lids), max(0.05, pose.eyes[1].open * lids)) }

    private var asleep: Double { look.mood == .sleep ? 1 : 0 }
    private var sits: Double { lift + body.sy.value * 0.8 }
    private var inUse: Bool { Places.madeFor[look.item] == mood.rawValue }
    private var reach: Double { look.item == "balloon" ? 70 : 36 }

    private var lids: Double {
        if turn >= 1 { 1 } else if turn < 0.3 { 1 - 0.8 * turn / 0.3 } else { 0.2 + 0.8 * min(1, (turn - 0.3) / 0.35) }
    }

    mutating func change(_ next: HeadLook, rests: Bool) {
        if next.item != look.item {
            if !look.item.isEmpty, tool.grown.value > 0.1 {
                leaving = Leaving(item: look.item, grown: min(1, tool.grown.value), y: tool.y.value + tool.rise, roll: tool.roll.value)
            }
            tool.grown.rest(0)
        }
        if next.hat != look.hat { hat.on.rest(0) }
        if next.mood != look.mood || rests != self.rests, turn >= 0.3 { turn = (1 - lids) * 0.375 }
        look = next
        self.rests = rests
    }

    mutating func beat(toward: (x: Double, z: Double)? = nil) {
        let dt = 1 / Mood.pace
        frame += 1
        jumps = false
        if turn < 1 {
            let before = turn
            turn = min(1, before + dt / 0.3)
            if before < 0.3, turn >= 0.3 {
                mood = look.mood
                frame = 0
                jumps = true
                body.sy.velocity -= 0.9
            }
        }
        pose = mood.pose(rests && turn >= 0.3 ? mood.still : t, toward: toward)
        moveBody(dt)
        moveHat(dt)
        moveTool(dt)
    }

    private mutating func moveBody(_ dt: Double) {
        body.sy.pull(to: pose.sy, stiff: 210, damp: 15, seconds: dt)
        body.lean.pull(to: pose.lean, stiff: 210, damp: 15, seconds: dt)
        body.roll.pull(to: pose.roll, stiff: 210, damp: 15, seconds: dt)
        body.ears.pull(to: pose.ears - body.lean.velocity * 0.5, stiff: 210, damp: 15, seconds: dt)
        lift = mix(lift, pose.lift, near(40, dt))
        dim = mix(dim, pose.dim, near(9, dt))
        flat = mix(flat, asleep, near(13, dt))
        if abs(flat - asleep) < 0.004 { flat = asleep }
    }

    private mutating func moveHat(_ dt: Double) {
        hat.y.pull(to: sits, stiff: 320, damp: 17, seconds: dt, steps: 1)
        hat.roll = mix(hat.roll, body.roll.value, near(13, dt))
        hat.hover.follow(look.hat == "halo" && !rests ? 3 * sin(t * mood.turning(2.1)) : 0, dt, jumps: jumps)
        hat.speed = mix(hat.speed, Self.spins(look), near(3, dt))
        hat.spin = (hat.spin + hat.speed * dt).truncatingRemainder(dividingBy: 12)
        Self.grow(&hat.on, stiff: 230, dt)
    }

    private static func grow(_ spring: inout Spring, stiff: Double, _ dt: Double) {
        guard spring.value != 1 || spring.velocity != 0 else { return }
        spring.pull(to: 1, stiff: stiff, damp: 19, seconds: dt)
        if spring.settled(1) { spring.rest(1) }
    }

    private mutating func moveTool(_ dt: Double) {
        if var going = leaving {
            going.grown -= dt / 0.12
            leaving = going.grown > 0 ? going : nil
        } else {
            Self.grow(&tool.grown, stiff: 250, dt)
        }
        aside = mix(aside, look.room, near(12, dt))
        tool.use = mix(tool.use, inUse ? 1 : 0, near(6, dt))
        var y = 0.0
        var roll = 0.0
        if !rests, Places.spots[look.item]?.floats == true {
            let idle = (1 - tool.use) * (1 - dim) * (1 - 0.6 * flat)
            let used = inUse ? sin(t * mood.turning(mood == .search ? 3.2 : 8.5)) * tool.use : 0
            y = 3 * sin(t * mood.turning(1.7)) * idle
            roll = 0.035 * sin(t * mood.turning(1.36)) * idle + (mood == .search ? 0.16 : 0.12) * used
        }
        tool.y.follow(y, dt, jumps: jumps)
        tool.roll.follow(roll, dt, jumps: jumps)
        tool.rise = -lift * reach
    }
}
