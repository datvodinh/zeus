#if os(iOS)
    import Photos
    import SwiftUI
    import UIKit

    @MainActor
    @Observable
    final class RecentPhotos {
        private(set) var all: [PHAsset]?
        private(set) var picked: [String] = []
        private var allowed = RecentPhotos.sees(PHPhotoLibrary.authorizationStatus(for: .readWrite))

        var shows: Bool { allowed && all?.isEmpty != true }

        var chosen: [PHAsset] { picked.compactMap { id in all?.first { $0.localIdentifier == id } } }

        func load() async {
            if PHPhotoLibrary.authorizationStatus(for: .readWrite) == .notDetermined {
                let answer = await PHPhotoLibrary.requestAuthorization(for: .readWrite)
                withAnimation(.settle) { allowed = Self.sees(answer) }
            }
            if allowed { all = await Self.newest() }
        }

        func pick(_ id: String) {
            if let at = picked.firstIndex(of: id) { picked.remove(at: at) } else { picked.append(id) }
        }

        static func picture(_ asset: PHAsset, side: CGFloat) async -> UIImage? {
            let options = PHImageRequestOptions()
            options.deliveryMode = .highQualityFormat
            options.resizeMode = .fast
            options.isNetworkAccessAllowed = true
            let size = CGSize(width: side, height: side)
            return await withCheckedContinuation { back in
                PHImageManager.default().requestImage(for: asset, targetSize: size, contentMode: .aspectFill, options: options) { @Sendable image, _ in
                    back.resume(returning: image)
                }
            }
        }

        static func data(_ asset: PHAsset) async -> Data? {
            let options = PHImageRequestOptions()
            options.deliveryMode = .highQualityFormat
            options.isNetworkAccessAllowed = true
            return await withCheckedContinuation { back in
                PHImageManager.default().requestImageDataAndOrientation(for: asset, options: options) { @Sendable data, _, _, _ in
                    back.resume(returning: data)
                }
            }
        }

        static func name(_ asset: PHAsset) -> String {
            guard let named = PHAssetResource.assetResources(for: asset).first?.originalFilename else { return Outgoing.name(1, of: 1) }
            return (named as NSString).deletingPathExtension + ".jpg"
        }

        private static func sees(_ status: PHAuthorizationStatus) -> Bool { status == .authorized || status == .limited }

        nonisolated private static func newest() async -> sending [PHAsset] {
            let options = PHFetchOptions()
            options.sortDescriptors = [NSSortDescriptor(keyPath: \PHAsset.creationDate, ascending: false)]
            options.fetchLimit = 24
            let found = PHAsset.fetchAssets(with: .image, options: options)
            return (0..<found.count).map { found.object(at: $0) }
        }
    }
#endif
