import CoreMIDI
import WebKit
import XCTest
@testable import BreathShaper

/// Real CoreMIDI, with a virtual instrument on one side and a listening app on the other. The
/// processing itself is compared with the Go version by test/run.sh.
final class HubTests: XCTestCase {
    static let instrumentName = "Test Clarinet"
    var client = MIDIClientRef(), instrument = MIDIEndpointRef(), ear = MIDIPortRef()
    let lock = NSLock()
    var messages: [[UInt8]] = []
    var folder: URL!
    var hub: Hub!

    override func setUpWithError() throws {
        XCTAssertEqual(MIDIClientCreateWithBlock("Test" as CFString, &client, nil), noErr)
        plugIn()
        folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        hub = Hub(folder: folder)
        var parser = StreamParser()
        XCTAssertEqual(MIDIInputPortCreateWithBlock(client, "Ear" as CFString, &ear) { list, _ in
            for p in list.unsafeSequence() {
                let data = UnsafeRawPointer(p) + MemoryLayout<MIDIPacket>.offset(of: \MIDIPacket.data)!
                parser.feed(UnsafeRawBufferPointer(start: data, count: Int(p.pointee.length))) { m in
                    self.lock.lock()
                    self.messages.append(m)
                    self.lock.unlock()
                }
            }
        }, noErr)
        var found = 0
        for i in 0..<MIDIGetNumberOfSources() where name(MIDIGetSource(i)) == "Breath Shaper" {
            XCTAssertEqual(MIDIPortConnectSource(ear, MIDIGetSource(i), nil), noErr)
            found += 1
        }
        XCTAssertGreaterThan(found, 0, "other apps cannot see the virtual port")
    }

    override func tearDown() {
        hub.stop()
        MIDIClientDispose(client)
    }

    func name(_ e: MIDIEndpointRef) -> String {
        var s: Unmanaged<CFString>?
        MIDIObjectGetStringProperty(e, kMIDIPropertyName, &s)
        return s?.takeRetainedValue() as String? ?? ""
    }

    func plugIn() { XCTAssertEqual(MIDISourceCreate(client, Self.instrumentName as CFString, &instrument), noErr) }

    func play(_ bytes: UInt8...) {
        var list = MIDIPacketList()
        let p = MIDIPacketListInit(&list)
        _ = MIDIPacketListAdd(&list, MemoryLayout<MIDIPacketList>.size, p, 0, bytes.count, bytes)
        XCTAssertEqual(MIDIReceived(instrument, &list), noErr)
    }

    func heard(_ m: [UInt8]) -> Bool {
        lock.lock()
        defer { lock.unlock() }
        return messages.contains(m)
    }

    /// Lets the main thread work until something is true.
    func wait(_ what: String, _ condition: () -> Bool, line: UInt = #line) {
        let end = Date() + 10
        while !condition() && Date() < end { RunLoop.main.run(until: Date() + 0.01) }
        XCTAssertTrue(condition(), "\(what); state: \(hub.state()); heard: \(messages)", line: line)
    }

    func start() {
        hub.start(Self.instrumentName, Hub.virtualOut)
        wait("runs") { hub.running }
    }

    func testPlayAndStop() {
        start()
        play(0xB2, 2, 80, 0x92, 60, 90) // two messages in one packet
        wait("breath and note") { heard([0xB2, 2, 80]) && heard([0x92, 60, 90]) }
        XCTAssertEqual(hub.monitor()["in"] as? Int, 80)
        hub.stop()
        wait("note ended") { heard([0x82, 60, 0]) && heard([0xBF, 123, 0]) }
        XCTAssertFalse(hub.running)
    }

    func testAttackWaitGivesTheVelocityOfTheRealAttack() {
        _ = hub.change(["attack_ms": 30])
        start()
        play(0xB0, 2, 14)
        play(0x90, 60, 14)
        play(0xB0, 2, 100)
        wait("note with the velocity of the breath peak") { heard([0x90, 60, 100]) }
        XCTAssertFalse(heard([0x90, 60, 14]))
    }

    func testUnplugDuringANote() {
        start()
        play(0xB0, 2, 80)
        play(0x90, 64, 90)
        wait("note") { heard([0x90, 64, 90]) }
        MIDIEndpointDispose(instrument)
        wait("note ended, waiting") { heard([0x80, 64, 0]) && hub.statusKey == "a_waiting" }
        plugIn()
        wait("plays again by itself") { hub.running }
        play(0x90, 65, 91)
        wait("note after the return") { heard([0x90, 65, 91]) }
    }

    func testStopStaysStopped() {
        start()
        hub.stop()
        MIDIEndpointDispose(instrument)
        plugIn()
        RunLoop.main.run(until: Date() + 1)
        XCTAssertFalse(hub.running)
    }

    func testSettingsAreKept() {
        start()
        let presets: [[String: Any]] = [["v": 2, "name": "Piano é", "values": ["vel_min": 30]]]
        _ = hub.change(["vel_min": 30, "curve": 1.75, "copy_cc7": true, "block_cc": "64,1", "in_port": "ignored", "presets": presets])
        hub.stop()
        let again = Hub(folder: folder).processor.settings
        XCTAssertEqual(again.vel_min, 30)
        XCTAssertEqual(again.curve, 1.75)
        XCTAssertTrue(again.copy_cc7)
        XCTAssertEqual(again.block_cc, "1, 64")
        XCTAssertEqual(again.in_port, Self.instrumentName)
        XCTAssertEqual(again.presets as NSArray, presets as NSArray)
    }

    /// The page and its way to call the app. This one uses the app's own hub.
    func testPage() {
        var web: WKWebView?
        func look(_ js: String) -> String {
            var answer: String?
            web?.evaluateJavaScript(js) { v, e in answer = v.map { "\($0)" } ?? "\(String(describing: e))" }
            let end = Date() + 5
            while web != nil && answer == nil && Date() < end { RunLoop.main.run(until: Date() + 0.01) }
            return answer ?? ""
        }
        wait("page shows the version") {
            let window = UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.windows.first }.first
            web = window?.rootViewController?.view.subviews.compactMap { $0 as? WKWebView }.first
            return look("document.getElementById('ver')?.textContent") == "v2.2.0"
        }
        XCTAssertEqual(look("document.getElementById('quit').hidden"), "1")
        XCTAssertEqual(look("document.documentElement.className"), "big")
        XCTAssertTrue(look("document.getElementById('inPort').textContent").contains(Self.instrumentName))
        XCTAssertEqual(look("document.getElementById('portHelp').textContent === t('help_ios') && OS"), "ios")
        _ = look("document.getElementById('vel_min').value = 41; document.getElementById('vel_min').dispatchEvent(new Event('input')); 0")
        wait("a slider changes the settings") { Hub.shared.processor.settings.vel_min == 41 }
        _ = Hub.shared.change(["vel_min": 1])
    }
}

final class ParserTests: XCTestCase {
    func parse(_ packets: [[UInt8]]) -> [[UInt8]] {
        var p = StreamParser(), out: [[UInt8]] = []
        for b in packets { p.feed(b) { out.append($0) } }
        return out
    }

    func testStream() {
        XCTAssertEqual(parse([[0xB0, 2, 50, 2, 51, 0x90, 60, 1]]), [[0xB0, 2, 50], [0xB0, 2, 51], [0x90, 60, 1]])
        XCTAssertEqual(parse([[0xB0, 2], [0xF8, 50]]), [[0xF8], [0xB0, 2, 50]])
        XCTAssertEqual(parse([[0xF0, 1, 2], [3, 0xF7, 0xC0, 5]]), [[0xC0, 5]])
        XCTAssertEqual(parse([[5, 6, 0xD0, 7]]), [[0xD0, 7]])
    }

    func testBluetooth() {
        var p = BluetoothParser(), out: [[UInt8]] = []
        for b: [UInt8] in [[0x98, 0x95, 0x92, 0x43, 0x01], [0x98, 0x9B, 0xB2, 0x02, 0x01], [0xB8, 0x8F, 0x82, 0x43, 0x00]] {
            p.feed(b) { out.append($0) }
        }
        XCTAssertEqual(out, [[0x92, 0x43, 1], [0xB2, 2, 1], [0x82, 0x43, 0]], "packets of a Travel Clarinet")
    }
}
