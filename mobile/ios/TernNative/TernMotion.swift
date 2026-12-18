import UIKit

// Animations Go computes (mobile/motion.go): a patch's An is entries
// separated by ";", each "channel duration delay values", the values
// sampled evenly over the duration. Core Animation runs them: nothing
// of Go or JavaScript runs while they play.

struct TernChannel {
    let name: String
    let dur: Double
    let delay: Double
    let values: [Double]

    static func parse(_ an: String?) -> [TernChannel] {
        guard let an, !an.isEmpty else { return [] }
        return an.split(separator: ";").compactMap { e in
            let f = e.split(separator: " ", maxSplits: 3)
            guard f.count == 4, let d = Double(f[1]), let l = Double(f[2]) else { return nil }
            let vs = f[3].split(separator: ",").compactMap { Double($0) }
            return vs.count >= 2 ? TernChannel(name: String(f[0]), dur: d, delay: l, values: vs) : nil
        }
    }
}

/// The state of a view a progress channel animates from.
struct TernBefore {
    let alpha: CGFloat
    let color: CGColor?
    let transform: CATransform3D
    let position: CGPoint
    let size: CGSize
    /// The rotation the view's transform asked for, in degrees.
    let turn: Double?

    init(_ v: UIView) {
        turn = v.layer.value(forKey: "tern.turn") as? Double
        let p = v.layer.presentation() ?? v.layer
        alpha = CGFloat(p.opacity)
        color = p.backgroundColor
        transform = p.transform
        position = p.position
        size = p.bounds.size
    }
}

extension TernScreen {
    /// play runs keyframe channels (o, x, y, sx, sy, r, h, w) on v. keep
    /// leaves it at the last frame (an outro); done runs when they end.
    func play(_ v: UIView, _ an: String?, keep: Bool, done: (() -> Void)? = nil) {
        let cs = TernChannel.parse(an)
        guard !cs.isEmpty else {
            done?()
            return
        }
        let now = CACurrentMediaTime()
        CATransaction.begin()
        CATransaction.setCompletionBlock {
            if !keep { v.layer.mask = nil }
            done?()
        }
        func animation(_ path: String, _ values: [Any], _ c: TernChannel) -> CAKeyframeAnimation {
            let a = CAKeyframeAnimation(keyPath: path)
            a.values = values
            a.duration = c.dur
            a.beginTime = now + c.delay
            a.calculationMode = .linear
            a.fillMode = keep ? .both : .backwards
            a.isRemovedOnCompletion = !keep
            return a
        }
        let by = Dictionary(cs.map { ($0.name, $0) }, uniquingKeysWith: { a, _ in a })
        if let o = by["o"] {
            let base = v.alpha
            v.layer.add(animation("opacity", o.values.map { Float(base * $0) }, o), forKey: "tern.o")
        }
        let moves = ["x", "y", "sx", "sy", "r"].compactMap { by[$0] }
        if let m = moves.first {
            let n = m.values.count
            let base = v.layer.transform
            var frames: [NSValue] = []
            for i in 0..<n {
                func at(_ k: String, _ rest: Double) -> Double {
                    guard let c = by[k], i < c.values.count else { return rest }
                    return c.values[i]
                }
                var t = CATransform3DMakeScale(at("sx", 1), at("sy", 1), 1)
                t = CATransform3DConcat(t, CATransform3DMakeRotation(at("r", 0) * .pi / 180, 0, 0, 1))
                t = CATransform3DConcat(t, CATransform3DMakeTranslation(at("x", 0), at("y", 0), 0))
                frames.append(NSValue(caTransform3D: CATransform3DConcat(t, base)))
            }
            v.layer.add(animation("transform", frames, m), forKey: "tern.t")
        }
        if by["h"] != nil || by["w"] != nil {
            let c = by["h"] ?? by["w"]!
            let mask = CALayer()
            mask.backgroundColor = UIColor.black.cgColor
            mask.anchorPoint = .zero
            let size = v.bounds.size
            mask.frame = CGRect(origin: .zero, size: size)
            var rects: [NSValue] = []
            for i in 0..<c.values.count {
                let fh = by["h"].map { i < $0.values.count ? $0.values[i] : 1 } ?? 1
                let fw = by["w"].map { i < $0.values.count ? $0.values[i] : 1 } ?? 1
                rects.append(NSValue(cgRect: CGRect(x: 0, y: 0, width: size.width * fw, height: size.height * fh)))
            }
            if keep, let last = rects.last { mask.bounds = last.cgRectValue }
            v.layer.mask = mask
            mask.add(animation("bounds", rects, c), forKey: "tern.h")
        }
        CATransaction.commit()
    }

    /// css runs a CSS animation (@keyframes, a patch's ca): "@ repeat
    /// fill", then channels (o, x, y, sx, sy, r) as play has them. Go
    /// made the iterations and directions into the values, so it loops
    /// (repeat inf) or plays once; fill forwards or both keeps the last
    /// frame. The same spec again leaves it running; nil stops it.
    func css(_ v: UIView, _ spec: String?) {
        let spec = spec ?? ""
        if (v.layer.value(forKey: "tern.css") as? String ?? "") == spec { return }
        v.layer.removeAnimation(forKey: "tern.css.o")
        v.layer.removeAnimation(forKey: "tern.css.t")
        v.layer.setValue(spec.isEmpty ? nil : spec, forKey: "tern.css")
        guard spec.hasPrefix("@ "), let semi = spec.firstIndex(of: ";") else { return }
        let head = spec[spec.index(spec.startIndex, offsetBy: 2)..<semi].split(separator: " ")
        let loop = head.first == "inf"
        let fill = head.count > 1 ? String(head[1]) : "none"
        let cs = TernChannel.parse(String(spec[spec.index(after: semi)...]))
        guard !cs.isEmpty else { return }
        let now = CACurrentMediaTime()
        func animation(_ path: String, _ values: [Any], _ c: TernChannel) -> CAKeyframeAnimation {
            let a = CAKeyframeAnimation(keyPath: path)
            a.values = values
            a.duration = c.dur
            a.beginTime = now + c.delay
            a.calculationMode = .linear
            a.repeatCount = loop ? .infinity : 1
            switch fill {
            case "forwards": a.fillMode = .forwards
            case "backwards": a.fillMode = .backwards
            case "both": a.fillMode = .both
            default: a.fillMode = .removed
            }
            a.isRemovedOnCompletion = !(fill == "forwards" || fill == "both")
            return a
        }
        let by = Dictionary(cs.map { ($0.name, $0) }, uniquingKeysWith: { a, _ in a })
        if let o = by["o"] {
            let base = v.alpha
            v.layer.add(animation("opacity", o.values.map { Float(base * $0) }, o), forKey: "tern.css.o")
        }
        if let m = ["x", "y", "sx", "sy", "r"].compactMap({ by[$0] }).first {
            let base = v.layer.transform
            var frames: [NSValue] = []
            for i in 0..<m.values.count {
                func at(_ k: String, _ rest: Double) -> Double {
                    guard let c = by[k], i < c.values.count else { return rest }
                    return c.values[i]
                }
                var t = CATransform3DMakeScale(at("sx", 1), at("sy", 1), 1)
                t = CATransform3DConcat(t, CATransform3DMakeRotation(at("r", 0) * .pi / 180, 0, 0, 1))
                t = CATransform3DConcat(t, CATransform3DMakeTranslation(at("x", 0), at("y", 0), 0))
                frames.append(NSValue(caTransform3D: CATransform3DConcat(t, base)))
            }
            v.layer.add(animation("transform", frames, m), forKey: "tern.css.t")
        }
    }

    /// change runs progress channels (po, pc, pt, pf) on v, from what it
    /// was (before) to what it is now.
    func change(_ v: UIView, _ an: String?, from b: TernBefore) {
        let cs = TernChannel.parse(an)
        guard !cs.isEmpty else { return }
        let now = CACurrentMediaTime()
        func animation(_ path: String, _ values: [Any], _ c: TernChannel) -> CAKeyframeAnimation {
            let a = CAKeyframeAnimation(keyPath: path)
            a.values = values
            a.duration = c.dur
            a.beginTime = now + c.delay
            a.calculationMode = .linear
            a.fillMode = .backwards
            return a
        }
        func mix(_ a: CGFloat, _ b: CGFloat, _ p: Double) -> CGFloat { a + (b - a) * p }
        for c in cs {
            switch c.name {
            case "po":
                let to = v.alpha
                v.layer.add(animation("opacity", c.values.map { Float(mix(b.alpha, to, $0)) }, c), forKey: "tern.po")
            case "pc":
                let from = UIColor(cgColor: b.color ?? UIColor.clear.cgColor)
                let to = v.backgroundColor ?? from.withAlphaComponent(0)
                var f0: CGFloat = 0, f1: CGFloat = 0, f2: CGFloat = 0, f3: CGFloat = 0
                var t0: CGFloat = 0, t1: CGFloat = 0, t2: CGFloat = 0, t3: CGFloat = 0
                from.getRed(&f0, green: &f1, blue: &f2, alpha: &f3)
                to.getRed(&t0, green: &t1, blue: &t2, alpha: &t3)
                let f = [f0, f1, f2, f3], t = [t0, t1, t2, t3]
                let vals = c.values.map { p in
                    UIColor(red: mix(f[0], t[0], p), green: mix(f[1], t[1], p), blue: mix(f[2], t[2], p), alpha: mix(f[3], t[3], p)).cgColor
                }
                v.layer.add(animation("backgroundColor", vals, c), forKey: "tern.pc")
            case "pt":
                // Scale and rotation are mixed, not the matrices: a half
                // turn mixed as matrices would pass through nothing.
                let from = parts(b.transform), to = parts(v.layer.transform)
                var dr = to.r - from.r
                if let a = b.turn, let z = v.layer.value(forKey: "tern.turn") as? Double {
                    // As CSS does: from one angle to the other, also a
                    // half turn or more.
                    dr = (z - a) * .pi / 180
                } else if dr > .pi {
                    dr -= 2 * .pi
                } else if dr < -.pi {
                    dr += 2 * .pi
                }
                let vals = c.values.map { p -> NSValue in
                    var t = CATransform3DMakeScale(mix(from.sx, to.sx, p), mix(from.sy, to.sy, p), 1)
                    t = CATransform3DConcat(t, CATransform3DMakeRotation(from.r + dr * p, 0, 0, 1))
                    return NSValue(caTransform3D: t)
                }
                v.layer.add(animation("transform", vals, c), forKey: "tern.pt")
            case "pf":
                let to = v.layer.position, size = v.layer.bounds.size
                if to != b.position {
                    let vals = c.values.map { p in NSValue(cgPoint: CGPoint(x: mix(b.position.x, to.x, p), y: mix(b.position.y, to.y, p))) }
                    v.layer.add(animation("position", vals, c), forKey: "tern.pf")
                }
                if size != b.size {
                    let vals = c.values.map { p in
                        NSValue(cgRect: CGRect(x: 0, y: 0, width: mix(b.size.width, size.width, p), height: mix(b.size.height, size.height, p)))
                    }
                    v.layer.add(animation("bounds", vals, c), forKey: "tern.pb")
                }
            default:
                break
            }
        }
    }

    private func parts(_ t: CATransform3D) -> (sx: CGFloat, sy: CGFloat, r: CGFloat) {
        let sx = hypot(t.m11, t.m12)
        let r = atan2(t.m12, t.m11)
        let det = t.m11 * t.m22 - t.m12 * t.m21
        return (sx, sx == 0 ? 0 : det / sx, r)
    }

    /// leaveAfter plays a view's outro (keyframe channels) and removes it
    /// when it ends: Go already forgot it.
    func leaveAfter(_ v: UIView, _ an: String) {
        forgetKeys(v)
        v.isUserInteractionEnabled = false
        play(v, an, keep: true) { [weak self] in
            v.removeFromSuperview()
            self?.drop(v)
        }
    }

    private func forgetKeys(_ v: UIView) {
        if let tv = v as? TernView, views[tv.key] === v { views[tv.key] = nil }
        for c in ((v as? TernScroll)?.content ?? v).subviews { forgetKeys(c) }
    }
}
