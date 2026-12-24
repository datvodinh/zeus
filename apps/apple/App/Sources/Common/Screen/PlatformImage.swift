import SwiftUI

#if os(iOS)
    typealias PlatformImage = UIImage

    extension Image {
        init(platform: PlatformImage) { self.init(uiImage: platform) }
    }
#else
    typealias PlatformImage = NSImage

    extension Image {
        init(platform: PlatformImage) { self.init(nsImage: platform) }
    }
#endif
