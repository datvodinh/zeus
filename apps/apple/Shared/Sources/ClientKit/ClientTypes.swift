import CoreFFI
import Foundation
import Observation
import SwiftProtobuf
import Wire
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

public typealias Request = Protocol_V1_Request

public typealias Response = Protocol_V1_Response

public typealias Params = Protocol_V1_Request.OneOf_Params

public typealias Result = Protocol_V1_Response.OneOf_Result

/// A screen picture: a JPEG frame from the socket. Video (LiveKit) arrives through `LiveScreens`.
public struct ScreenFrame: Sendable, Equatable {
    public var run: String
    public var jpeg: Data
    public var width: Int
    public var height: Int
    public var frame: UInt64
    public var desktop: String = ""
    public var thumb: Bool = false
}

/// One watcher of a desktop's pictures: a thumbnail tile (1 per second, 320 px) or the full view.
private struct FrameWatch {
    var thumb: Bool
    var send: (ScreenFrame) -> Void
}

@Observable
final class StreamRev {
    var n = 0
}

public enum Streams {
    public static func chat(_ project: String) -> String { "chat:\(project)" }
    public static func thread(_ id: String) -> String { "thread:\(id)" }
    public static let inbox = "inbox"
    public static let fleet = "fleet"
    /// Project rows (contract 18): project.changed whenever a row's last message, counts or flags change.
    public static let projects = "projects"
    public static func schedules(_ project: String) -> String { "schedules:\(project)" }
}
