import Darwin
import ObjectiveC
import QuartzCore
import UIKit

// BenchProbe measures the Tern Native app (examples/native-todo) and the
// React Native app (bench/react-native-todo) in the same way. Both apps
// compile this file unchanged and call BenchProbe.install() at launch; it
// does nothing unless the app was launched with -probe.
//
// It knows nothing about either framework. It looks at UIKit only:
//
//   - Input: it hooks UIApplication.sendEvent, so it sees every touch and
//     key event when the app receives it, before any framework does.
//   - Results: the "status label" is the text both apps show above their
//     list ("3 offen · 4 insgesamt" on the todo screen, "0 Zeichen · 143 ✓"
//     on the 1000-row screen). Ticking, deleting and typing all change it.
//     A run-loop observer checks it at the end of every main-thread run-loop
//     pass (kCFRunLoopBeforeWaiting, where Core Animation commits the
//     frame), so "commit" is when the change was handed to the render
//     server. "frame" is the target time of the next display refresh after
//     that commit.
//   - Scrolling: while a touch is down or the biggest scroll view moves, a
//     CADisplayLink counts refreshes and late ones, and counts the rows
//     ("Zeile N" labels) inside the visible part of the list, to see frames
//     where rows were missing (blank).
//
// Each result is one JSON line in Documents/probe.jsonl and in the log.
final class BenchProbe: NSObject {
    static let enabled = ProcessInfo.processInfo.arguments.contains("-probe") || watch
    static let shared = BenchProbe()
    static let watch = ProcessInfo.processInfo.arguments.contains("-probe-watch")
    private var watched: String?

    /// install starts the probe if the app was launched with -probe. Call it
    /// as early as possible, before the first view is shown.
    static func install() {
        guard enabled else { return }
        shared.start()
    }

    private struct Pending {
        var kind: String
        var t0: CFTimeInterval
        var before: String?
        var commit: CFTimeInterval = 0
        var after: String?
    }

    private var observer: CFRunLoopObserver?
    private weak var status: UIView?
    private var firstSeen = false
    private var pending: Pending?
    private var frameWaiters: [(after: CFTimeInterval, f: (CFTimeInterval) -> Void)] = []
    private var link: CADisplayLink?
    private var scroll = ScrollStats()
    private var touchesDown = 0
    private var lastKind = ""
    private var typing: [Character] = []
    private var typeTimer: Timer?

    private let file: FileHandle? = {
        let dir = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
        let url = dir.appendingPathComponent("probe.jsonl")
        FileManager.default.createFile(atPath: url.path, contents: nil)
        return try? FileHandle(forWritingTo: url)
    }()

    private func start() {
        BenchProbe.swizzleSendEvent()
        let obs = CFRunLoopObserverCreateWithHandler(nil, CFRunLoopActivity.beforeWaiting.rawValue | CFRunLoopActivity.exit.rawValue, true, 2_100_000) { [weak self] _, _ in
            self?.runLoopPass()
        }
        CFRunLoopAddObserver(CFRunLoopGetMain(), obs, .commonModes)
        observer = obs
        emit(["event": "install", "since_start_ms": BenchProbe.sinceProcessStart() * 1000])
    }

    // MARK: Input

    fileprivate func willSend(_ event: UIEvent) {
        let now = CACurrentMediaTime()
        switch event.type {
        case .touches:
            guard let touches = event.allTouches else { return }
            for t in touches {
                switch t.phase {
                case .began:
                    touchesDown += 1
                    startLink()
                    scroll.touch()
                case .ended, .cancelled:
                    touchesDown = max(0, touchesDown - 1)
                    if t.phase == .ended, !scroll.dragged { begin("tap", now) }
                    if t.phase == .ended, t.view is UITextField, let text = Self.argument("-probe-type") {
                        // In-process typing: once the field has the keyboard,
                        // insert the text one character at a time, as the
                        // keyboard does.
                        // Launch arguments can't hold spaces through the driver: _ is a space.
                        typing = Array(text.replacingOccurrences(of: "_", with: " "))
                        typeTimer?.invalidate()
                        typeTimer = Timer.scheduledTimer(withTimeInterval: 1.5, repeats: false) { [weak self] _ in self?.typeNext() }
                    }
                case .moved:
                    scroll.dragged = true
                default: break
                }
            }
        case .presses:
            begin("key", now)
        default: break
        }
    }

    private func typeNext() {
        guard !typing.isEmpty else {
            emit(["event": "typed"])
            DispatchQueue.main.asyncAfter(deadline: .now() + 2) { self.memory("after bench") }
            return
        }
        guard let field = Self.firstResponder(in: Self.windows()) as? UIKeyInput else {
            emit(["event": "error", "what": "no first responder to type into"])
            return
        }
        let ch = typing.removeFirst()
        begin("type", CACurrentMediaTime())
        field.insertText(String(ch))
        typeTimer = Timer.scheduledTimer(withTimeInterval: 0.3, repeats: false) { [weak self] _ in self?.typeNext() }
    }

    private func begin(_ kind: String, _ t0: CFTimeInterval) {
        if let p = pending, p.commit == 0 {
            emit(["event": p.kind, "result": "superseded"])
        }
        pending = Pending(kind: kind, t0: t0, before: statusText())
    }

    // MARK: Run loop

    private func runLoopPass() {
        let now = CACurrentMediaTime()
        if !firstSeen {
            guard let text = statusText(), !text.isEmpty else { return }
            firstSeen = true
            lastKind = Self.kind(text)
            let commitSinceStart = BenchProbe.sinceProcessStart()
            waitFrame { [weak self] _ in
                guard let self else { return }
                self.emit([
                    "event": "first_frame", "status": text,
                    "commit_since_start_ms": commitSinceStart * 1000,
                    "frame_since_start_ms": BenchProbe.sinceProcessStart() * 1000,
                    "wall": Date().timeIntervalSince1970,
                    "footprint_mb": BenchProbe.footprintMB(),
                ])
                DispatchQueue.main.asyncAfter(deadline: .now() + 3) { self.memory("idle") }
            }
            return
        }
        if pending == nil, BenchProbe.watch {
            // -probe-watch (the dev loop): every change of the status line,
            // with the Mac's clock (the simulator shares it).
            let text = statusText()
            if text != watched {
                watched = text
                emit(["event": "status_changed", "status": text ?? "", "wall": Date().timeIntervalSince1970])
            }
            return
        }
        guard var p = pending, p.commit == 0 else { return }
        let text = statusText()
        if text != p.before {
            p.commit = now
            p.after = text
            pending = p
            waitFrame { [weak self] target in
                guard let self else { return }
                self.emit([
                    "event": p.kind, "before": p.before ?? "", "after": p.after ?? "",
                    "commit_ms": (p.commit - p.t0) * 1000, "frame_ms": (target - p.t0) * 1000,
                    "cpu_ms": BenchProbe.cpuMS(), "t": p.t0,
                ])
                if self.pending?.t0 == p.t0 { self.pending = nil }
                let k = Self.kind(p.after ?? "")
                if k != self.lastKind {
                    self.lastKind = k
                    DispatchQueue.main.asyncAfter(deadline: .now() + 2) { self.memory("screen " + k) }
                }
            }
        } else if now - p.t0 > 3 {
            emit(["event": p.kind, "result": "no change", "before": p.before ?? ""])
            pending = nil
        }
    }

    // MARK: Frames and scrolling

    /// waitFrame calls f with the target time of the first display refresh
    /// that comes after now.
    private func waitFrame(_ f: @escaping (CFTimeInterval) -> Void) {
        frameWaiters.append((CACurrentMediaTime(), f))
        startLink()
    }

    private func startLink() {
        guard link == nil else { return }
        let l = CADisplayLink(target: self, selector: #selector(tick(_:)))
        let fps = Float(UIScreen.main.maximumFramesPerSecond)
        l.preferredFrameRateRange = CAFrameRateRange(minimum: fps, maximum: fps, preferred: fps)
        l.add(to: .main, forMode: .common)
        link = l
    }

    @objc private func tick(_ l: CADisplayLink) {
        let waiters = frameWaiters
        frameWaiters = waiters.filter { l.targetTimestamp <= $0.after }
        for w in waiters where l.targetTimestamp > w.after { w.f(l.targetTimestamp) }

        if let sv = scrollView() {
            scroll.step(l, y: sv.contentOffset.y, touching: touchesDown > 0, rows: { BenchProbe.visibleRows(sv) })
        }
        if scroll.finished(l.timestamp, touching: touchesDown > 0) {
            if scroll.frames > 0 {
                var r = scroll.report()
                r["event"] = "scroll"
                r["refresh_ms"] = l.duration * 1000
                emit(r)
                DispatchQueue.main.asyncAfter(deadline: .now() + 2) { self.memory("after scroll") }
            }
            scroll = ScrollStats()
        }
        if frameWaiters.isEmpty, touchesDown == 0, !scroll.active {
            l.invalidate()
            link = nil
        }
    }

    private weak var cachedScroll: UIScrollView?
    private func scrollView() -> UIScrollView? {
        if let s = cachedScroll, s.window != nil { return s }
        var best: UIScrollView?
        BenchProbe.walk(BenchProbe.windows()) { v in
            if let s = v as? UIScrollView, !(s is UITextView), s.contentSize.height > s.bounds.height * 2,
                s.contentSize.height > (best?.contentSize.height ?? 0)
            {
                best = s
            }
            return true
        }
        cachedScroll = best
        return best
    }

    /// visibleRows counts the "Zeile N" labels whose centre is inside the
    /// visible part of the scroll view. Subtrees outside it are skipped.
    static func visibleRows(_ sv: UIScrollView) -> Int {
        let visible = sv.bounds
        let near = visible.insetBy(dx: 0, dy: -200)
        var n = 0
        func visit(_ v: UIView) {
            for c in v.subviews where !c.isHidden && c.alpha > 0.01 {
                let r = v.convert(c.frame, to: sv)
                if !r.intersects(near) { continue }
                if let t = text(of: c) {
                    if t.hasPrefix("Zeile "), r.midY >= visible.minY, r.midY <= visible.maxY { n += 1 }
                    continue
                }
                visit(c)
            }
        }
        visit(sv)
        return n
    }

    // MARK: The status label

    private func statusText() -> String? {
        if let v = status, v.window != nil, let t = BenchProbe.text(of: v), BenchProbe.isStatus(t) { return t }
        status = nil
        var found: UIView?
        var foundY = CGFloat.greatestFiniteMagnitude
        BenchProbe.walk(BenchProbe.windows()) { v in
            if let t = BenchProbe.text(of: v), BenchProbe.isStatus(t) {
                let y = v.convert(CGPoint.zero, to: nil).y
                if y < foundY {
                    found = v
                    foundY = y
                }
                return false
            }
            return true
        }
        status = found
        return found.flatMap(BenchProbe.text(of:))
    }

    static func isStatus(_ t: String) -> Bool {
        (t.contains(" offen · ") && t.contains("insgesamt")) || t.contains(" Zeichen · ")
    }

    static func kind(_ t: String) -> String { t.contains("Zeichen") ? "rows" : "todos" }

    /// text is what a view shows as text: a UILabel's text, or the text
    /// React Native's paragraph view exposes to accessibility.
    static func text(of v: UIView) -> String? {
        if v is UITextField || v is UITextView { return nil }
        if let l = v as? UILabel { return l.text }
        if NSStringFromClass(type(of: v)).contains("Paragraph") { return v.accessibilityLabel }
        return nil
    }

    static func windows() -> [UIWindow] {
        UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.flatMap { $0.windows }
    }

    static func walk(_ roots: [UIView], _ f: (UIView) -> Bool) {
        var stack: [UIView] = roots.reversed()
        while let v = stack.popLast() {
            if v.isHidden { continue }
            if f(v) { stack.append(contentsOf: v.subviews.reversed()) }
        }
    }

    static func firstResponder(in roots: [UIView]) -> UIView? {
        var r: UIView?
        walk(roots) { v in
            if v.isFirstResponder { r = v }
            return r == nil
        }
        return r
    }

    static func argument(_ name: String) -> String? {
        let a = ProcessInfo.processInfo.arguments
        guard let i = a.firstIndex(of: name), i + 1 < a.count else { return nil }
        return a[i + 1]
    }

    // MARK: Memory, CPU, time

    private func memory(_ when: String) {
        emit(["event": "memory", "when": when, "footprint_mb": BenchProbe.footprintMB(), "cpu_ms": BenchProbe.cpuMS()])
    }

    static func footprintMB() -> Double {
        var info = task_vm_info_data_t()
        var count = mach_msg_type_number_t(MemoryLayout<task_vm_info_data_t>.size / MemoryLayout<natural_t>.size)
        let kr = withUnsafeMutablePointer(to: &info) {
            $0.withMemoryRebound(to: integer_t.self, capacity: Int(count)) {
                task_info(mach_task_self_, task_flavor_t(TASK_VM_INFO), $0, &count)
            }
        }
        return kr == KERN_SUCCESS ? Double(info.phys_footprint) / 1_048_576 : -1
    }

    /// cpuMS is the CPU time of the whole process (all threads), user and
    /// system, in milliseconds.
    static func cpuMS() -> Double {
        var u = rusage()
        getrusage(RUSAGE_SELF, &u)
        func ms(_ t: timeval) -> Double { Double(t.tv_sec) * 1000 + Double(t.tv_usec) / 1000 }
        return ms(u.ru_utime) + ms(u.ru_stime)
    }

    static let processStart: Double = {
        var info = kinfo_proc()
        var size = MemoryLayout<kinfo_proc>.stride
        var mib: [Int32] = [CTL_KERN, KERN_PROC, KERN_PROC_PID, getpid()]
        sysctl(&mib, 4, &info, &size, nil, 0)
        let t = info.kp_proc.p_un.__p_starttime
        return Double(t.tv_sec) + Double(t.tv_usec) / 1e6
    }()

    static func sinceProcessStart() -> Double {
        var now = timeval()
        gettimeofday(&now, nil)
        return Double(now.tv_sec) + Double(now.tv_usec) / 1e6 - processStart
    }

    private func emit(_ fields: [String: Any]) {
        var f = fields
        f["app"] = Bundle.main.bundleIdentifier ?? ""
        guard let data = try? JSONSerialization.data(withJSONObject: f, options: [.sortedKeys]) else { return }
        let line = String(decoding: data, as: UTF8.self)
        NSLog("BenchProbe %@", line)
        file?.write(Data((line + "\n").utf8))
    }

    // MARK: sendEvent

    private static var swizzled = false
    private static func swizzleSendEvent() {
        guard !swizzled else { return }
        swizzled = true
        let cls: AnyClass = UIApplication.self
        guard let a = class_getInstanceMethod(cls, #selector(UIApplication.sendEvent(_:))),
            let b = class_getInstanceMethod(cls, #selector(UIApplication.benchProbe_sendEvent(_:)))
        else { return }
        method_exchangeImplementations(a, b)
    }
}

extension UIApplication {
    @objc fileprivate func benchProbe_sendEvent(_ event: UIEvent) {
        BenchProbe.shared.willSend(event)
        benchProbe_sendEvent(event)  // the original, after the exchange
    }
}

/// ScrollStats counts display refreshes while the list scrolls.
private struct ScrollStats {
    var active = false
    var dragged = false
    var frames = 0
    var dropped = 0
    var worst: CFTimeInterval = 0
    var last: CFTimeInterval = 0
    var lastY: CGFloat = .nan
    var lastMove: CFTimeInterval = 0
    var firstMove: CFTimeInterval = 0
    var distance: CGFloat = 0
    var restRows = -1
    var minRows = Int.max
    var blankFrames = 0
    var cpu0: Double = 0
    var wall0: CFTimeInterval = 0

    mutating func touch() {
        if !active {
            active = true
            cpu0 = BenchProbe.cpuMS()
            wall0 = CACurrentMediaTime()
        }
        dragged = false
    }

    mutating func step(_ l: CADisplayLink, y: CGFloat, touching: Bool, rows: () -> Int) {
        let now = l.timestamp
        defer {
            last = now
            lastY = y
        }
        guard active else { return }
        if restRows < 0 { restRows = rows() }
        if lastY.isNaN { return }
        let moved = abs(y - lastY) > 0.01
        if moved {
            if firstMove == 0 { firstMove = now }
            lastMove = now
            distance += abs(y - lastY)
            frames += 1
            let dt = now - last
            worst = max(worst, dt)
            if l.duration > 0 { dropped += max(0, Int((dt / l.duration).rounded()) - 1) }
            let n = rows()
            minRows = min(minRows, n)
            if restRows > 0, n < restRows - 1 { blankFrames += 1 }
        }
    }

    func finished(_ now: CFTimeInterval, touching: Bool) -> Bool {
        guard active, !touching else { return false }
        return now - max(lastMove, wall0) > 1.0
    }

    func report() -> [String: Any] {
        [
            "frames": frames, "dropped": dropped, "worst_ms": worst * 1000,
            "moving_ms": (lastMove - firstMove) * 1000, "distance_pt": Double(distance),
            "rows_at_rest": restRows, "min_rows": minRows == Int.max ? -1 : minRows, "blank_frames": blankFrames,
            "cpu_ms": BenchProbe.cpuMS() - cpu0, "wall_ms": (CACurrentMediaTime() - wall0) * 1000,
        ]
    }
}
