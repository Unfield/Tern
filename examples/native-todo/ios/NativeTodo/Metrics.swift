import Darwin
import QuartzCore
import Ternnative
import UIKit

/// Metrics logs what the spike measures, to the console and to
/// Documents/tern.log (read it with `xcrun simctl get_app_container`).
enum Metrics {
    static let bench = ProcessInfo.processInfo.arguments.contains("-bench")
    static var quiet = false

    static func argument(_ name: String) -> String? {
        let args = ProcessInfo.processInfo.arguments
        guard let i = args.firstIndex(of: name), i + 1 < args.count else { return nil }
        return args[i + 1]
    }

    /// processStart is when the kernel started the process.
    static let processStart: Double = {
        var info = kinfo_proc()
        var size = MemoryLayout<kinfo_proc>.stride
        var mib: [Int32] = [CTL_KERN, KERN_PROC, KERN_PROC_PID, getpid()]
        sysctl(&mib, 4, &info, &size, nil, 0)
        let t = info.kp_proc.p_un.__p_starttime
        return Double(t.tv_sec) + Double(t.tv_usec) / 1e6
    }()

    static func sinceStart() -> Double {
        var now = timeval()
        gettimeofday(&now, nil)
        return Double(now.tv_sec) + Double(now.tv_usec) / 1e6 - processStart
    }

    static func mark(_ what: String) {
        log("+\(ms(sinceStart())) ms since process start: \(what)")
    }

    /// firstFrame calls done on the first display refresh after now, when
    /// the views applied so far are on screen.
    static func firstFrame(_ done: @escaping () -> Void) {
        let link = Ticker { link in
            link.invalidate()
            mark("first frame")
            log("memory: \(memoryMB()) MB; go \(TernnativeMemory())")
            done()
        }
        link.start()
    }

    static func memoryMB() -> String {
        var info = task_vm_info_data_t()
        var count = mach_msg_type_number_t(MemoryLayout<task_vm_info_data_t>.size / MemoryLayout<natural_t>.size)
        let kr = withUnsafeMutablePointer(to: &info) {
            $0.withMemoryRebound(to: integer_t.self, capacity: Int(count)) {
                task_info(mach_task_self_, task_flavor_t(TASK_VM_INFO), $0, &count)
            }
        }
        guard kr == KERN_SUCCESS else { return "?" }
        return String(format: "%.1f", Double(info.phys_footprint) / 1_048_576)
    }

    static func ms(_ s: Double) -> String { String(format: "%.2f", s * 1000) }

    private static let file: FileHandle? = {
        // Not on a Mac, where Documents is the user's own folder.
        if ProcessInfo.processInfo.isMacCatalystApp { return nil }
        let dir = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
        let url = dir.appendingPathComponent("tern.log")
        FileManager.default.createFile(atPath: url.path, contents: nil)
        return try? FileHandle(forWritingTo: url)
    }()

    static func log(_ line: String) {
        print("tern: \(line)")
        file?.write(Data((line + "\n").utf8))
    }
}

/// Ticker is a CADisplayLink with a closure, at the display's highest
/// rate (120 Hz on ProMotion).
final class Ticker: NSObject {
    private var link: CADisplayLink?
    private let tick: (Ticker) -> Void
    var timestamp: CFTimeInterval { link?.timestamp ?? 0 }
    var duration: CFTimeInterval { link?.duration ?? 0 }
    var target: CFTimeInterval { link?.targetTimestamp ?? 0 }

    init(_ tick: @escaping (Ticker) -> Void) { self.tick = tick }

    func start() {
        let l = CADisplayLink(target: self, selector: #selector(fire))
        let maxFPS = Float(UIScreen.main.maximumFramesPerSecond)
        l.preferredFrameRateRange = CAFrameRateRange(minimum: maxFPS, maximum: maxFPS, preferred: maxFPS)
        l.add(to: .main, forMode: .common)
        link = l
    }

    func invalidate() {
        link?.invalidate()
        link = nil
    }

    @objc private func fire() { tick(self) }
}

/// Bench runs with -bench: on the todo list (500 by default) toggles,
/// typing and deleting the first todo; then on the 1000-row list typing in
/// the note field, ticking rows and scrolling, and memory.
final class Bench {
    let host: TernHostController
    init(host: TernHostController) { self.host = host }

    func run() {
        DispatchQueue.main.asyncAfter(deadline: .now() + 1) { self.todos() }
    }

    private func sorted<T: UIView>(_ type: T.Type) -> [T] {
        host.views.values.compactMap { $0 as? T }.sorted {
            $0.convert($0.bounds.origin, to: nil).y < $1.convert($1.bounds.origin, to: nil).y
        }
    }

    private func todos() {
        Metrics.quiet = true
        var toggles: [(Double, Double, Int)] = []
        for _ in 0..<5 {
            let checks = sorted(TernButton.self).filter { ($0.accessibilityLabel ?? "") == "" || $0.accessibilityLabel == "✓" }
            for b in checks.prefix(4) { toggles.append(host.send(b.node, "click")) }
        }
        var typing: [(Double, Double, Int)] = []
        if let field = sorted(TernField.self).first {
            var text = ""
            for ch in "Milch kaufen" {
                text.append(ch)
                field.text = text
                typing.append(host.send(field.node, "input", ["value": text]))
            }
        }
        var deletes: [(Double, Double, Int)] = []
        // The delete button is the rows' swipe action.
        for _ in 0..<5 {
            if let node = host.swipeAction("Löschen") {
                deletes.append(host.send(node, "click"))
            }
        }
        report("todos toggle", toggles)
        report("todos type", typing)
        report("todos delete first", deletes)
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) { self.rows() }
    }

    private func rows() {
        guard let tab = sorted(TernButton.self).first(where: { $0.accessibilityLabel?.hasSuffix("Zeilen") ?? false }) else {
            Metrics.log("bench: no list tab")
            return
        }
        report("rows open", [host.send(tab.node, "click")])
        Metrics.log("rows: \(host.views.count) views, memory \(Metrics.memoryMB()) MB; go \(TernnativeMemory())")
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) {
            var typing: [(Double, Double, Int)] = []
            if let field = self.sorted(TernField.self).first {
                var text = ""
                for ch in "Hallo Welt, 1000 Zeilen" {
                    text.append(ch)
                    field.text = text
                    typing.append(self.host.send(field.node, "input", ["value": text]))
                }
            }
            var ticks: [(Double, Double, Int)] = []
            for c in self.sorted(TernCheck.self).prefix(10) {
                ticks.append(self.host.send(c.node, "change", ["checked": !c.checked]))
            }
            Metrics.quiet = false
            self.report("rows type", typing)
            self.report("rows tick", ticks)
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) { self.scrollTest() }
        }
    }

    private func report(_ name: String, _ xs: [(Double, Double, Int)]) {
        guard !xs.isEmpty else { return }
        let total = xs.map { $0.0 + $0.1 }.sorted()
        let gos = xs.map { $0.0 }.sorted()
        let apply = xs.map { $0.1 }.reduce(0, +) / Double(xs.count)
        let patches = Double(xs.map { $0.2 }.reduce(0, +)) / Double(xs.count)
        Metrics.log(
            "bench \(name) x\(xs.count): go median \(Metrics.ms(gos[gos.count / 2])) ms max \(Metrics.ms(gos.last!)) ms, total median \(Metrics.ms(total[total.count / 2])) ms max \(Metrics.ms(total.last!)) ms, apply \(Metrics.ms(apply)) ms avg, \(String(format: "%.1f", patches)) patches avg"
        )
    }

    /// scrollTest scrolls the long list to the bottom and back in 8 s, one
    /// step per display refresh, and counts the refreshes that came late.
    private func scrollTest() {
        guard let scroll = sorted(TernScroll.self).first else { return }
        let maxY = max(0, scroll.contentSize.height - scroll.bounds.height)
        let length = 8.0
        var start: CFTimeInterval = 0
        var last: CFTimeInterval = 0
        var frames = 0
        var dropped = 0
        var worst: CFTimeInterval = 0
        var work: [Double] = []
        var maxViews = 0
        let ticker = Ticker { t in
            if start == 0 {
                start = t.timestamp
                last = t.timestamp
                return
            }
            let dt = t.timestamp - last
            last = t.timestamp
            frames += 1
            worst = max(worst, dt)
            if t.duration > 0 { dropped += max(0, Int((dt / t.duration).rounded()) - 1) }
            let p = (t.timestamp - start) / length
            if p >= 1 {
                let refresh = t.duration
                t.invalidate()
                scroll.contentOffset.y = 0
                let w = work.sorted()
                Metrics.log(
                    "bench scroll: \(Int(maxY)) pt down and up in \(Int(length)) s, \(frames) frames, \(dropped) dropped, worst \(Metrics.ms(worst)) ms (refresh \(Metrics.ms(refresh)) ms), work per frame median \(Metrics.ms(w[w.count / 2])) ms max \(Metrics.ms(w.last ?? 0)) ms, at most \(maxViews) views"
                )
                Metrics.log("memory after bench: \(Metrics.memoryMB()) MB; go \(TernnativeMemory())")
                DispatchQueue.main.asyncAfter(deadline: .now() + 2) {
                    Metrics.log("memory 2 s after bench: \(Metrics.memoryMB()) MB; go \(TernnativeMemory())")
                }
                return
            }
            let tri = p < 0.5 ? p * 2 : (1 - p) * 2
            let t0 = CACurrentMediaTime()
            scroll.contentOffset.y = maxY * tri
            work.append(CACurrentMediaTime() - t0)
            maxViews = max(maxViews, self.host.views.count)
        }
        ticker.start()
    }
}
