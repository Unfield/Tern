import UIKit

// The look of a box beyond its fill and border, as Go's layout gives it
// (mobile/views.go): transform, gradient, outline and box-shadows.

extension TernScreen {
    /// place puts v at frame, turned by its transform ("sx sy rotate skew
    /// ox oy", nil for none) about the origin ox, oy. It sets bounds and
    /// position, which a transform leaves alone, not frame.
    func place(_ v: UIView, _ frame: CGRect, _ spec: String?) {
        let n = (spec ?? "").split(separator: " ").compactMap { Double($0) }
        var t = CGAffineTransform.identity
        var anchor = CGPoint(x: 0.5, y: 0.5)
        v.layer.setValue(n.count == 6 ? n[2] : 0.0, forKey: "tern.turn")
        if n.count == 6 {
            let a = n[2] * .pi / 180, k = n[3]
            t = CGAffineTransform(a: cos(a) * n[0], b: sin(a) * n[0],
                                  c: (cos(a) * k - sin(a)) * n[1], d: (sin(a) * k + cos(a)) * n[1], tx: 0, ty: 0)
            if frame.width > 0 && frame.height > 0 {
                anchor = CGPoint(x: n[4] / frame.width, y: n[5] / frame.height)
            }
        }
        if t.isIdentity && v.transform.isIdentity && v.layer.anchorPoint == anchor {
            if v.frame != frame { v.frame = frame }
            return
        }
        if v.layer.anchorPoint != anchor { v.layer.anchorPoint = anchor }
        let b = CGRect(origin: .zero, size: frame.size)
        if v.bounds != b { v.bounds = b }
        let p = CGPoint(x: frame.minX + anchor.x * frame.width, y: frame.minY + anchor.y * frame.height)
        if v.layer.position != p { v.layer.position = p }
        if v.transform != t { v.transform = t }
    }

    /// shadow draws CSS box-shadows ("x y blur spread r g b a", several
    /// separated by ";", the first on top) around v. One is the layer's
    /// own shadow; more are sublayers masked to outside the box. A view
    /// that clips can't show them.
    func shadow(_ v: UIView, _ spec: String?, _ radius: CGFloat) {
        let all = (spec ?? "").split(separator: ";").map { $0.split(separator: " ").compactMap { Double($0) } }.filter { $0.count == 8 }
        let old = v.layer.sublayers?.filter { $0.name == "tern.shadow" } ?? []
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        defer { CATransaction.commit() }
        if all.count <= 1 {
            old.forEach { $0.removeFromSuperlayer() }
            guard let n = all.first else {
                if v.layer.shadowOpacity != 0 {
                    v.layer.shadowOpacity = 0
                    v.layer.shadowPath = nil
                }
                return
            }
            cast(v.layer, n, v.bounds, radius)
            return
        }
        v.layer.shadowOpacity = 0
        v.layer.shadowPath = nil
        var layers = old
        while layers.count < all.count {
            let l = CALayer()
            l.name = "tern.shadow"
            l.zPosition = -1
            v.layer.insertSublayer(l, at: 0)
            layers.append(l)
        }
        for l in layers[all.count...] { l.removeFromSuperlayer() }
        let box = UIBezierPath(roundedRect: v.bounds, cornerRadius: radius)
        // The last shadow is drawn first, the first on top.
        for (i, n) in all.reversed().enumerated() {
            let l = layers[i]
            l.frame = v.bounds
            cast(l, n, v.bounds, radius)
            // Only outside the box: a shadow layer is a sublayer, drawn
            // over the box's own fill.
            let reach = abs(n[0]) + abs(n[1]) + n[2] * 2 + abs(n[3]) + 4
            let m = CAShapeLayer()
            let p = UIBezierPath(rect: v.bounds.insetBy(dx: -reach, dy: -reach))
            p.append(box)
            m.path = p.cgPath
            m.fillRule = .evenOdd
            l.mask = m
        }
    }

    private func cast(_ l: CALayer, _ n: [Double], _ bounds: CGRect, _ radius: CGFloat) {
        l.shadowColor = UIColor(red: n[4], green: n[5], blue: n[6], alpha: 1).cgColor
        l.shadowOpacity = Float(n[7])
        l.shadowOffset = CGSize(width: n[0], height: n[1])
        l.shadowRadius = n[2] / 2
        let r = bounds.insetBy(dx: -n[3], dy: -n[3])
        l.shadowPath = UIBezierPath(roundedRect: r, cornerRadius: max(0, radius + CGFloat(n[3]))).cgPath
    }

    /// gradient draws a background gradient ("L x0 y0 x1 y1" or "R cx cy
    /// rx ry" in fractions of the view, then "position r g b a" for each
    /// stop) over the fill, under the children.
    func gradient(_ v: UIView, _ spec: String?) {
        let old = v.layer.sublayers?.first { $0.name == "tern.gradient" } as? CAGradientLayer
        let f = (spec ?? "").split(separator: " ")
        guard f.count >= 15, f[0] == "L" || f[0] == "R" else {
            old?.removeFromSuperlayer()
            return
        }
        let n = f.dropFirst().compactMap { Double($0) }
        guard n.count >= 14, (n.count - 4) % 5 == 0 else { return }
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        defer { CATransaction.commit() }
        let g = old ?? CAGradientLayer()
        if old == nil {
            g.name = "tern.gradient"
            // Under the children, which are inserted at index 0 too.
            g.zPosition = -0.5
            v.layer.insertSublayer(g, at: 0)
        }
        g.frame = v.bounds
        g.cornerRadius = v.layer.cornerRadius
        g.maskedCorners = v.layer.maskedCorners
        g.masksToBounds = true
        var colors: [CGColor] = [], at: [NSNumber] = []
        var i = 4
        while i + 4 < n.count {
            colors.append(UIColor(red: n[i + 1], green: n[i + 2], blue: n[i + 3], alpha: n[i + 4]).cgColor)
            at.append(NSNumber(value: n[i]))
            i += 5
        }
        g.colors = colors
        g.locations = at
        if f[0] == "L" {
            g.type = .axial
            let (start, end) = Self.axialPoints(n[0], n[1], n[2], n[3], v.bounds.size)
            g.startPoint = start
            g.endPoint = end
        } else {
            g.type = .radial
            g.startPoint = CGPoint(x: n[0], y: n[1])
            g.endPoint = CGPoint(x: n[0] + n[2], y: n[1] + n[3])
        }
    }

    /// axialPoints turns a linear gradient's line (from x0 y0 to x1 y1, in
    /// fractions of a box of size) into CAGradientLayer's start and end
    /// points. Core Animation lays an axial gradient out in the unit
    /// square and stretches it over the layer, so its color bands are
    /// perpendicular to the line in the unit square, not in the box: on a
    /// wide, flat box a 135deg gradient would run almost top to bottom and
    /// show only its middle colors. The end point here is chosen so that
    /// the stretched gradient has CSS's bands: each point gets the color
    /// of its projection onto the gradient line in points.
    static func axialPoints(_ x0: Double, _ y0: Double, _ x1: Double, _ y1: Double, _ size: CGSize) -> (CGPoint, CGPoint) {
        let w = Double(size.width), h = Double(size.height)
        let start = CGPoint(x: x0, y: y0)
        guard w > 0, h > 0 else { return (start, CGPoint(x: x1, y: y1)) }
        // The line in points, and the direction the unit square needs.
        let dx = (x1 - x0) * w, dy = (y1 - y0) * h
        let gx = dx * w, gy = dy * h
        let g2 = gx * gx + gy * gy
        guard g2 > 0 else { return (start, CGPoint(x: x1, y: y1)) }
        let k = (dx * dx + dy * dy) / g2
        return (start, CGPoint(x: x0 + gx * k, y: y0 + gy * k))
    }

    /// outline draws a CSS outline ("width offset r g b a") outside the
    /// border, following its corners.
    func outline(_ v: UIView, _ spec: String?) {
        let old = v.layer.sublayers?.first { $0.name == "tern.outline" } as? CAShapeLayer
        let n = (spec ?? "").split(separator: " ").compactMap { Double($0) }
        guard n.count == 6, n[0] > 0, n[5] > 0 else {
            old?.removeFromSuperlayer()
            return
        }
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        defer { CATransaction.commit() }
        let l = old ?? CAShapeLayer()
        if old == nil {
            l.name = "tern.outline"
            l.zPosition = 1001
            v.layer.addSublayer(l)
        }
        let grow = n[1] + n[0] / 2
        let r = v.bounds.insetBy(dx: -grow, dy: -grow)
        let radius = v.layer.cornerRadius > 0 ? max(0, v.layer.cornerRadius + grow) : 0
        l.frame = v.bounds
        l.path = UIBezierPath(roundedRect: r, cornerRadius: radius).cgPath
        l.fillColor = nil
        l.strokeColor = UIColor(red: n[2], green: n[3], blue: n[4], alpha: n[5]).cgColor
        l.lineWidth = n[0]
    }

    // position: sticky. Go places a sticky view where the flow puts it;
    // as its scroll view (or the page) scrolls, it moves down to stay
    // its top below the visible area's top, at most max points.

    /// stick notes v's sticky spec ("top max", nil for none) after
    /// configure placed it, and moves it for the current scroll.
    func stick(_ v: UIView, _ spec: String?) {
        let n = (spec ?? "").split(separator: " ").compactMap { Double($0) }
        guard n.count == 2 else {
            if stickies.remove(v) != nil { v.layer.setValue(nil, forKey: "tern.stick") }
            return
        }
        v.layer.setValue([n[0], n[1], Double(v.layer.position.y)], forKey: "tern.stick")
        stickies.insert(v)
        moveSticky(v)
    }

    /// shiftSticky moves a sticky view's place in the flow by dy (a shift).
    func shiftSticky(_ v: UIView, _ dy: CGFloat) {
        guard stickies.contains(v), var s = v.layer.value(forKey: "tern.stick") as? [Double], s.count == 3 else { return }
        s[2] += dy
        v.layer.setValue(s, forKey: "tern.stick")
        moveSticky(v)
    }

    /// restick moves the sticky views in sv as it scrolled.
    func restick(_ sv: UIScrollView) {
        for v in stickies where scroller(of: v) === sv { moveSticky(v) }
    }

    private func scroller(of v: UIView) -> UIScrollView? {
        var p = v.superview
        while let c = p {
            if c === page { return scroll }
            if let sc = c.superview as? TernScroll, sc.content === c { return sc }
            p = c.superview
        }
        return nil
    }

    private func moveSticky(_ v: UIView) {
        guard let s = v.layer.value(forKey: "tern.stick") as? [Double], s.count == 3,
              let sv = scroller(of: v), let parent = v.superview else { return }
        let content: UIView = sv === scroll ? page : (sv as? TernScroll)?.content ?? page
        var top = sv.contentOffset.y
        if sv === scroll { top += sv.adjustedContentInset.top } else if let sc = sv as? TernScroll { top += sc.edges.top }
        // Where the view's top is in the flow, in the content's coordinates.
        let flowTop = s[2] - v.layer.anchorPoint.y * v.bounds.height
        let at = parent.convert(CGPoint(x: 0, y: flowTop), to: content).y
        let shift = min(max(0, top + s[0] - at), s[1])
        let y = s[2] + shift
        if v.layer.position.y != y {
            CATransaction.begin()
            CATransaction.setDisableActions(true)
            v.layer.position.y = y
            CATransaction.commit()
        }
    }
}
