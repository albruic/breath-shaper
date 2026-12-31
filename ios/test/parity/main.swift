// The Swift side of the comparison: see main.go.
import Foundation

let p = Processor(Settings())
p.setOutput { print($0.map { String(format: "%02x", $0) }.joined()) }
var bluetooth = BluetoothParser()

while let l = readLine() {
    let arg = String(l.dropFirst(2))
    let bytes = { arg.split(separator: " ").map { UInt8($0, radix: 16)! } }
    switch l.first {
    case "S":
        let json = try! JSONSerialization.jsonObject(with: arg.data(using: .utf8)!) as! [String: Any]
        p.update { $0.apply(json) }
    case "M": p.handle(bytes())
    case "K": bluetooth.feed(bytes()) { p.handle($0) }
    default: p.step(Double(arg)!)
    }
    let m = p.monitor, s = p.settings
    let list = { (a: [Int]) in "[" + a.map(String.init).joined(separator: " ") + "]" }
    print("= \(m.breathIn) \(m.breathOut) \(m.velIn) \(m.velOut) \(m.notes) \(list(m.other)) \(list(m.note)) \(s.keep_from) \(s.keep_to) \(s.block_cc)")
}
