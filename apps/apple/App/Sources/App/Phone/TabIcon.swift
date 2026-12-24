import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

@MainActor
enum TabIcon {
    static func image(_ name: String, count: Int = 0) -> Image {
        #if os(iOS)
            Image(uiImage: picture("tab-\(name)", count > 99 ? "99+" : count > 0 ? "\(count)" : ""))
        #else
            Image("tab-\(name)")
        #endif
    }

    #if os(iOS)
        private static var drawn: [String: UIImage] = [:]

        private static func picture(_ name: String, _ badge: String) -> UIImage {
            let key = "\(name) \(badge)"
            if let found = drawn[key] { return found }
            guard let icon = UIImage(named: name) else { return UIImage() }
            let made = badge.isEmpty ? icon : with(badge, on: icon)
            let picture = made.withRenderingMode(.alwaysTemplate)
            drawn[key] = picture
            return picture
        }

        private static func with(_ badge: String, on icon: UIImage) -> UIImage {
            let words = NSAttributedString(string: badge, attributes: [.font: UIFont.systemFont(ofSize: 12, weight: .bold)])
            let text = words.size()
            let high: CGFloat = 19
            let wide = max(high, text.width.rounded(.up) + 10)
            let canvas = CGSize(width: max(icon.size.width, 2 * (3 + wide + 2)), height: 42)
            let middle = CGPoint(x: canvas.width / 2, y: canvas.height / 2)
            let spot = CGRect(x: middle.x + 3, y: 2, width: wide, height: high)
            return UIGraphicsImageRenderer(size: canvas).image { picture in
                let pen = picture.cgContext
                icon.withRenderingMode(.alwaysOriginal).draw(at: CGPoint(x: middle.x - icon.size.width / 2, y: middle.y - icon.size.height / 2))
                UIBezierPath(roundedRect: spot.insetBy(dx: -2, dy: -2), cornerRadius: high / 2 + 2).fill(with: .clear, alpha: 1)
                UIBezierPath(roundedRect: spot, cornerRadius: high / 2).fill(with: .normal, alpha: 1)
                pen.setBlendMode(.destinationOut)
                words.draw(at: CGPoint(x: spot.midX - text.width / 2, y: spot.midY - text.height / 2))
            }
        }
    #endif
}
