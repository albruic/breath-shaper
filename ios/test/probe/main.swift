// Stands for the instrument and for the synth app, in a program of its own: plays "Test Clarinet"
// without a pause and listens to "Breath Shaper". Prints, for each second, how many breath messages
// came back and how long they took. Used by test/background.sh in the simulator.
import CoreMIDI
import Foundation

func now() -> Double { Double(DispatchTime.now().uptimeNanoseconds) / 1e6 }
func name(_ e: MIDIEndpointRef) -> String {
    var s: Unmanaged<CFString>?
    MIDIObjectGetStringProperty(e, kMIDIPropertyName, &s)
    return s?.takeRetainedValue() as String? ?? ""
}

setvbuf(stdout, nil, _IOLBF, 0)
let seconds = Int(CommandLine.arguments.dropFirst().first ?? "") ?? 30
let lock = NSLock()
var sentAt = [Double](repeating: 0, count: 128), delays: [Double] = []
var client = MIDIClientRef(), instrument = MIDIEndpointRef(), ear = MIDIPortRef()
var status = MIDIClientCreateWithBlock("Probe" as CFString, &client, nil)
if status == noErr { status = MIDISourceCreate(client, "Test Clarinet" as CFString, &instrument) }
if status == noErr {
    status = MIDIInputPortCreateWithBlock(client, "Ear" as CFString, &ear) { list, _ in
        let t = now()
        for p in list.unsafeSequence() where p.pointee.length == 3 && p.pointee.data.0 == 0xB0 && p.pointee.data.1 == 2 {
            lock.lock()
            delays.append(t - sentAt[Int(p.pointee.data.2)])
            lock.unlock()
        }
    }
}
if status != noErr {
    print("CoreMIDI error \(status)")
    exit(2)
}
var connected: MIDIEndpointRef = 0
var breath = 0
for second in 0..<seconds {
    if connected == 0, let s = (0..<MIDIGetNumberOfSources()).map(MIDIGetSource).first(where: { name($0) == "Breath Shaper" }) {
        MIDIPortConnectSource(ear, s, nil)
        connected = s
    }
    let end = now() + 1000
    var sent = 0
    while now() < end {
        breath = (breath + 1) % 128
        var list = MIDIPacketList()
        let p = MIDIPacketListInit(&list)
        _ = MIDIPacketListAdd(&list, MemoryLayout<MIDIPacketList>.size, p, 0, 3, [0xB0, 2, UInt8(breath)])
        lock.lock()
        sentAt[breath] = now()
        lock.unlock()
        MIDIReceived(instrument, &list)
        sent += 1
        RunLoop.main.run(until: Date() + 0.01)
    }
    lock.lock()
    let d = delays.sorted()
    delays = []
    lock.unlock()
    let times = d.isEmpty ? "" : String(format: ", median %.2f ms, longest %.2f ms", d[d.count / 2], d[d.count - 1])
    print("second \(second): sent \(sent), heard \(d.count)\(times)")
}
