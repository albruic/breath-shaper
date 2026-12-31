import CoreMIDI
import Foundation

/// The CoreMIDI side: lists the ports, reads from one, and sends to another or to our own virtual
/// port, which other apps see as "Breath Shaper".
final class MIDIPorts {
    struct Endpoint {
        enum Kind { case wired, bluetooth, network, app }
        var name: String
        let ref: MIDIEndpointRef
        let kind: Kind
    }

    /// Told on the main queue that a port has appeared, changed or gone.
    var onChange: (() -> Void)?

    private var client = MIDIClientRef()
    private var outPort = MIDIPortRef()
    private(set) var virtualSource = MIDIEndpointRef()

    init() {
        check("client", MIDIClientCreateWithBlock("Breath Shaper" as CFString, &client) { [weak self] _ in
            DispatchQueue.main.async { self?.onChange?() }
        })
        check("output port", MIDIOutputPortCreate(client, "Breath Shaper Out" as CFString, &outPort))
        // Exists for as long as the app does, so that a synth app stays connected to it. iOS refuses it
        // to apps that do not declare the "audio" background mode.
        check("virtual port", MIDISourceCreate(client, "Breath Shaper" as CFString, &virtualSource))
        // A fixed ID lets other apps recognise the port the next time. If it is taken, CoreMIDI keeps
        // the one it chose.
        MIDIObjectSetIntegerProperty(virtualSource, kMIDIPropertyUniqueID, 0x4253_6F75) // "BSou"
    }

    // ---- lists ----

    func sources() -> [Endpoint] { endpoints(MIDIGetNumberOfSources(), MIDIGetSource) }
    func destinations() -> [Endpoint] { endpoints(MIDIGetNumberOfDestinations(), MIDIGetDestination) }

    private func endpoints(_ count: Int, _ get: (Int) -> MIDIEndpointRef) -> [Endpoint] {
        (0..<count).compactMap { i in
            let ref = get(i)
            if ref == 0 || ref == virtualSource { return nil }
            let driver = string(ref, kMIDIPropertyDriverOwner)?.lowercased() ?? ""
            let kind: Endpoint.Kind = driver.isEmpty ? .app
                : driver.contains("bluetooth") ? .bluetooth
                : driver.contains("rtp") || driver.contains("network") ? .network : .wired
            // iOS always lists its network session, even when it is switched off.
            if kind == .network && !MIDINetworkSession.default().isEnabled { return nil }
            let name = string(ref, kMIDIPropertyDisplayName) ?? string(ref, kMIDIPropertyName) ?? "MIDI \(i + 1)"
            return Endpoint(name: name, ref: ref, kind: kind)
        }
    }

    private func string(_ object: MIDIObjectRef, _ property: CFString) -> String? {
        var value: Unmanaged<CFString>?
        guard MIDIObjectGetStringProperty(object, property, &value) == noErr, let v = value else { return nil }
        let s = (v.takeRetainedValue() as String).trimmingCharacters(in: .whitespaces)
        return s.isEmpty ? nil : s
    }

    // ---- connections ----

    /// Reads from a source until the port returned here is closed. Messages arrive on CoreMIDI's own
    /// high-priority thread.
    func open(_ source: Endpoint, _ receive: @escaping ([UInt8]) -> Void) -> MIDIPortRef? {
        var parser = StreamParser() // used on CoreMIDI's thread only
        var port = MIDIPortRef()
        let created = MIDIInputPortCreateWithBlock(client, "Breath Shaper In" as CFString, &port) { packets, _ in
            for packet in packets.unsafeSequence() {
                let data = UnsafeRawPointer(packet) + MemoryLayout<MIDIPacket>.offset(of: \MIDIPacket.data)!
                parser.feed(UnsafeRawBufferPointer(start: data, count: Int(packet.pointee.length)), receive)
            }
        }
        guard check("input port", created) else { return nil }
        guard check("connection to \(source.name)", MIDIPortConnectSource(port, source.ref, nil)) else {
            MIDIPortDispose(port)
            return nil
        }
        return port
    }

    func close(_ port: MIDIPortRef) {
        MIDIPortDispose(port) // also disconnects it
    }

    /// Sends to a destination, or to our virtual port if there is none.
    func output(to destination: Endpoint?) -> Processor.Output {
        let port = outPort, source = virtualSource
        return { message in
            var list = MIDIPacketList()
            withUnsafeMutablePointer(to: &list) { p in
                let first = MIDIPacketListInit(p)
                _ = MIDIPacketListAdd(p, MemoryLayout<MIDIPacketList>.size, first, 0, message.count, message)
                if let d = destination { MIDISend(port, d.ref, p) } else { MIDIReceived(source, p) }
            }
        }
    }

    @discardableResult
    private func check(_ what: String, _ status: OSStatus) -> Bool {
        if status != noErr { NSLog("Breath Shaper: %@: CoreMIDI error %d", what, Int(status)) }
        return status == noErr
    }
}
