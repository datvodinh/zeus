import CoreGraphics
import Foundation

enum Mouse {
    static func post(_ kind: CGEventType, _ at: CGPoint, _ clicks: Int64 = 1, _ button: CGMouseButton = .left) {
        let event = CGEvent(mouseEventSource: nil, mouseType: kind, mouseCursorPosition: at, mouseButton: button)
        event?.setIntegerValueField(.mouseEventClickState, value: clicks)
        event?.post(tap: .cghidEventTap)
        usleep(25_000)
    }

    static func move(_ to: CGPoint) {
        let from = CGEvent(source: nil)?.location ?? to
        for i in 1...12 {
            let f = Double(i) / 12
            post(.mouseMoved, CGPoint(x: from.x + (to.x - from.x) * f, y: from.y + (to.y - from.y) * f))
        }
        usleep(120_000)
    }

    static func run(_ words: [String]) -> Int32 {
        let n = words.dropFirst(2).compactMap(Double.init)
        guard words.count > 3, n.count >= 2 else { return 2 }
        let at = CGPoint(x: n[0], y: n[1])
        move(at)
        switch words[1] {
        case "click":
            for count in 1...Int64(n.count > 2 ? n[2] : 1) {
                post(.leftMouseDown, at, count)
                post(.leftMouseUp, at, count)
            }
        case "right":
            post(.rightMouseDown, at, 1, .right)
            post(.rightMouseUp, at, 1, .right)
        case "drag":
            let to = CGPoint(x: n[2], y: n[3])
            post(.leftMouseDown, at)
            for i in 1...30 {
                let f = Double(i) / 30
                post(.leftMouseDragged, CGPoint(x: at.x + (to.x - at.x) * f, y: at.y + (to.y - at.y) * f))
            }
            post(.leftMouseUp, to)
        default: break
        }
        return 0
    }
}

exit(Mouse.run(CommandLine.arguments))
