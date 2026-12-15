// pair.swift LEFT.png RIGHT.png OUT.png puts two screenshots side by side
// (left: Tern Native, right: React Native), scaled to half size, with a
// gap, as a PNG. Run with: swift pair.swift a.png b.png out.png
import AppKit

let a = CommandLine.arguments
guard a.count == 4, let l = NSImage(contentsOfFile: a[1])?.cgImage(forProposedRect: nil, context: nil, hints: nil),
    let r = NSImage(contentsOfFile: a[2])?.cgImage(forProposedRect: nil, context: nil, hints: nil)
else {
    FileHandle.standardError.write("usage: pair LEFT.png RIGHT.png OUT.png\n".data(using: .utf8)!)
    exit(2)
}
let scale = 0.5
let gap = 24
let w = Int(Double(l.width) * scale), h = Int(Double(l.height) * scale)
let rw = Int(Double(r.width) * scale), rh = Int(Double(r.height) * scale)
let ctx = CGContext(data: nil, width: w + gap + rw, height: max(h, rh), bitsPerComponent: 8, bytesPerRow: 0,
    space: CGColorSpace(name: CGColorSpace.sRGB)!, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
ctx.setFillColor(CGColor(red: 1, green: 1, blue: 1, alpha: 1))
ctx.fill(CGRect(x: 0, y: 0, width: ctx.width, height: ctx.height))
ctx.interpolationQuality = .high
ctx.draw(l, in: CGRect(x: 0, y: ctx.height - h, width: w, height: h))
ctx.draw(r, in: CGRect(x: w + gap, y: ctx.height - rh, width: rw, height: rh))
let rep = NSBitmapImageRep(cgImage: ctx.makeImage()!)
try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: a[3]))
