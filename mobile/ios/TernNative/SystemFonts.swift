import CoreText
import Ternnative
import UIKit

/// SystemFonts measures text in the system font (SF Pro) for Go's layout,
/// with CoreText, as UILabel draws it: font-family: system-ui and
/// -apple-system name it. Keys are "<family>/<weight>/<normal|italic>",
/// family system-ui, ui-monospace (SF Mono, the monospaced system font:
/// also monospace and SF Mono) or Menlo.
public final class SystemFonts: NSObject, TernnativeFontsProtocol {
    public static let shared = SystemFonts()

    private static let weights: [(Int, UIFont.Weight)] = [
        (100, .ultraLight), (200, .thin), (300, .light), (400, .regular), (500, .medium),
        (600, .semibold), (700, .bold), (800, .heavy), (900, .black),
    ]

    private struct Key: Hashable {
        let key: String
        let size: Double
    }
    private static var cache: [Key: UIFont] = [:]
    private var attrs: [Key: [NSAttributedString.Key: Any]] = [:]

    /// font returns the system font for a key at a size.
    public static func font(_ key: String, _ size: Double) -> UIFont {
        let k = Key(key: key, size: size)
        if let f = cache[k] { return f }
        let parts = key.split(separator: "/")
        let w = parts.count > 1 ? Int(parts[1]) ?? 400 : 400
        let weight = weights.min { abs($0.0 - w) < abs($1.0 - w) }!.1
        let italic = parts.count > 2 && parts[2] == "italic"
        var f: UIFont
        switch parts.first ?? "" {
        case "ui-monospace":
            f = UIFont.monospacedSystemFont(ofSize: size, weight: weight)
        case "Menlo":
            f = UIFont(name: w >= 600 ? "Menlo-Bold" : "Menlo-Regular", size: size) ?? .monospacedSystemFont(ofSize: size, weight: weight)
        default:
            f = UIFont.systemFont(ofSize: size, weight: weight)
        }
        if italic {
            if parts.first == "Menlo", let m = UIFont(name: w >= 600 ? "Menlo-BoldItalic" : "Menlo-Italic", size: size) {
                f = m
            } else if let d = f.fontDescriptor.withSymbolicTraits(f.fontDescriptor.symbolicTraits.union(.traitItalic)) {
                f = UIFont(descriptor: d, size: size)
            }
        }
        cache[k] = f
        return f
    }

    private var prepared: DispatchGroup?
    private var facesJSON: String?

    /// prepare measures the faces on another thread, for faces: the host
    /// calls it at launch, while UIKit sets up the window.
    public func prepare() {
        guard prepared == nil else { return }
        let g = DispatchGroup()
        prepared = g
        DispatchQueue.global(qos: .userInteractive).async(group: g) {
            self.facesJSON = self.measureFaces()
        }
    }

    /// faces describes the faces, with metrics in ems, as JSON (mobile.FontFace).
    public func faces() -> String {
        if let g = prepared {
            g.wait()
            prepared = nil
        }
        if let f = facesJSON { return f }
        facesJSON = measureFaces()
        return facesJSON!
    }

    private func measureFaces() -> String {
        var out: [[String: Any]] = []
        // Menlo has a regular and a bold face; the system fonts every weight.
        let all = Self.weights.map(\.0)
        for (family, weights) in [("system-ui", all), ("ui-monospace", all), ("Menlo", [400, 700])] {
            for w in weights {
                for italic in [false, true] {
                    let f = Self.font("\(family)/\(w)/\(italic ? "italic" : "normal")", 100)
                    let ct = f as CTFont
                    out.append([
                        "Family": family, "Weight": w, "Italic": italic,
                        "Ascent": f.ascender / 100, "Descent": -f.descender / 100, "LineGap": f.leading / 100,
                        "CapHeight": f.capHeight / 100,
                        "UnderlinePos": -CTFontGetUnderlinePosition(ct) / 100,
                        "UnderlineThick": CTFontGetUnderlineThickness(ct) / 100,
                    ])
                }
            }
        }
        let data = try! JSONSerialization.data(withJSONObject: out)
        return String(decoding: data, as: UTF8.self)
    }

    /// width measures text in a face at a size, in points.
    public func width(_ key: String?, size: Double, text: String?) -> Double {
        guard let key, let text, !text.isEmpty else { return 0 }
        let k = Key(key: key, size: size)
        let a: [NSAttributedString.Key: Any]
        if let cached = attrs[k] {
            a = cached
        } else {
            a = [.font: Self.font(key, size)]
            attrs[k] = a
        }
        let line = CTLineCreateWithAttributedString(NSAttributedString(string: text, attributes: a))
        return CTLineGetTypographicBounds(line, nil, nil, nil)
    }
}
