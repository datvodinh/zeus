import ImageIO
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

extension PlatformImage {
    nonisolated static func ready(_ data: Data, most: CGFloat = 4096) async -> sending PlatformImage? {
        let options: [CFString: Any] = [
            kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
            kCGImageSourceShouldCacheImmediately: true, kCGImageSourceThumbnailMaxPixelSize: most
        ]
        guard let source = CGImageSourceCreateWithData(data as CFData, nil),
            let picture = CGImageSourceCreateThumbnailAtIndex(source, 0, options as CFDictionary)
        else { return nil }
        #if os(iOS)
            return UIImage(cgImage: picture)
        #else
            return NSImage(cgImage: picture, size: .zero)
        #endif
    }

    nonisolated static func ready(from url: URL?) async -> sending PlatformImage? {
        guard let url, let (data, _) = try? await URLSession.shared.data(from: url) else { return nil }
        return await ready(data)
    }
}
