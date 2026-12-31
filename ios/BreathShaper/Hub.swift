import CoreMIDI
import Foundation

/// The heart of the app: settings, ports and the running connection
/// instrument -> Processor -> virtual port or another device. Main thread only, except the MIDI
/// messages themselves, which go from the instrument's thread straight through the Processor.
final class Hub {
    static let shared = Hub()
    /// The output choice that sends to our own virtual port. Same name as in the other versions.
    static let virtualOut = "Breath Shaper (virtual output)"
    private static let bluetoothSuffix = " (Bluetooth)"

    /// Told that state() has changed.
    var onChange: (() -> Void)?

    /// A place to read from or write to: a CoreMIDI port, or a Bluetooth instrument we know.
    private struct Port {
        var name: String
        var endpoint: MIDIPorts.Endpoint?
        var bluetooth: UUID?
    }

    let processor: Processor
    private let midi = MIDIPorts(), bluetooth = BluetoothMIDI(), keepAlive = KeepAlive()
    private let clock: ProcessorClock
    private let folder: URL
    private var known: [String: UUID] = [:] // Bluetooth instruments found by a search

    private var wanted = false // the user wants to play: reconnect when the instrument comes back
    private var stopped = false // the user pressed Stop: do not start by ourselves
    private var generation = 0 // makes late events of an abandoned connection harmless
    private var input: (port: MIDIPortRef, endpoint: MIDIPorts.Endpoint)?
    private var bluetoothID: UUID? // the Bluetooth instrument we play, or wait for
    private var output: MIDIPorts.Endpoint?
    private var changePending = false

    private(set) var running = false
    private(set) var statusKey = ""
    private var statusArg = "", bluetoothStatus = ""

    init(folder: URL? = nil) {
        self.folder = folder ?? FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        var s = Settings()
        s.apply(Self.read(self.folder, "settings.json"))
        for (name, id) in Self.read(self.folder, "bluetooth.json") {
            if let id = id as? String { known[name] = UUID(uuidString: id) }
        }
        processor = Processor(s)
        clock = ProcessorClock(processor)
        clock.start()
        midi.onChange = { [weak self] in self?.portsChanged() }
        bluetooth.onMessage = { [processor] in processor.handle($0) }
        bluetooth.onFound = { [weak self] name, id in self?.found(name, id) }
        bluetooth.onSearch = { [weak self] status in
            self?.bluetoothStatus = status
            self?.changed()
        }
        bluetooth.onLink = { [weak self] link, id in self?.bluetoothLink(link, id) }
    }

    // ---- settings ----

    /// Same files as the desktop versions.
    private static func read(_ folder: URL, _ file: String) -> [String: Any] {
        guard let data = try? Data(contentsOf: folder.appendingPathComponent(file)) else { return [:] }
        return (try? JSONSerialization.jsonObject(with: data)) as? [String: Any] ?? [:]
    }

    private func write(_ json: [String: Any], _ file: String) {
        do {
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            let data = try JSONSerialization.data(withJSONObject: json, options: [.prettyPrinted, .sortedKeys])
            try data.write(to: folder.appendingPathComponent(file), options: .atomic)
        } catch {
            NSLog("Breath Shaper: %@ not saved: %@", file, String(describing: error))
        }
    }

    private func save() { write(processor.settings.json, "settings.json") }

    /// Changes some settings (ports excepted) and returns them all.
    func change(_ json: [String: Any]) -> [String: Any] {
        var patch = json
        patch["in_port"] = nil
        patch["out_port"] = nil
        processor.update { $0.apply(patch) }
        save()
        return processor.settings.json
    }

    private func setPorts(_ input: String, _ output: String) {
        processor.update {
            $0.in_port = input
            $0.out_port = output
        }
        save()
    }

    // ---- what the window shows ----

    func state() -> [String: Any] {
        let s = processor.settings
        return ["version": Bundle.main.infoDictionary?["CFBundleShortVersionString"] ?? "", "os": "ios",
                "settings": s.json, "inputs": inputs().map(\.name), "outputs": outputs().map(\.name),
                "running": running, "status": running ? "\(s.in_port) → \(s.out_port)" : "",
                "status_key": statusKey, "status_arg": statusArg, "bt": bluetoothStatus]
    }

    func monitor() -> [String: Any] {
        let m = processor.monitor
        return ["in": m.breathIn, "out": m.breathOut, "vel_in": m.velIn, "vel_out": m.velOut,
                "notes": m.notes, "note": m.note, "other": m.other]
    }

    private func setStatus(_ key: String, _ arg: String = "") {
        running = false
        statusKey = key
        statusArg = arg
        changed()
    }

    private func changed() {
        if changePending { return } // one call for many changes
        changePending = true
        DispatchQueue.main.async {
            self.changePending = false
            self.onChange?()
        }
    }

    // ---- ports ----

    private func inputs() -> [Port] {
        let sources = midi.sources().map { e -> Port in
            Port(name: e.kind == .bluetooth ? e.name + Self.bluetoothSuffix : e.name, endpoint: e)
        }
        let own = known.sorted { $0.key < $1.key }.map { Port(name: $0.key + Self.bluetoothSuffix, bluetooth: $0.value) }
        let names = Set(own.map(\.name))
        return Self.uniqueNames(sources.filter { $0.endpoint?.kind == .wired } + own
            + sources.filter { $0.endpoint?.kind != .wired && !names.contains($0.name) })
    }

    private func outputs() -> [Port] {
        Self.uniqueNames([Port(name: Self.virtualOut)] + midi.destinations().map { Port(name: $0.name, endpoint: $0) })
    }

    /// Adds " #2", " #3"... to repeated names so that each port can be told apart.
    private static func uniqueNames(_ list: [Port]) -> [Port] {
        var seen: [String: Int] = [:]
        return list.map { p in
            let n = (seen[p.name] ?? 0) + 1
            seen[p.name] = n
            var p = p
            if n > 1 { p.name += " #\(n)" }
            return p
        }
    }

    private static func find(_ list: [Port], _ name: String) -> Port? {
        func base(_ n: String) -> String { n.range(of: " #[0-9]+$", options: .regularExpression).map { String(n[..<$0.lowerBound]) } ?? n }
        return list.first { $0.name == name } ?? list.first { base($0.name) == base(name) }
    }

    /// CoreMIDI says that something has changed: is our connection still there? Is there a new instrument?
    private func portsChanged() {
        if running {
            let gone = input.map { i in !midi.sources().contains { $0.ref == i.endpoint.ref } } ?? false
                || output.map { o in !midi.destinations().contains { $0.ref == o.ref } } ?? false
            if gone { connect() } // finds the instrument again, or waits for it
        } else if wanted && statusKey == "a_waiting" && bluetoothID == nil {
            connect()
        } else if !stopped {
            autoStart()
        }
        changed()
    }

    // ---- connection ----

    /// Starts with the given ports, on the user's request.
    func start(_ input: String, _ output: String) {
        setPorts(input, output)
        stopped = false
        wanted = true
        connect()
    }

    /// Starts by itself when the app opens or when an instrument is plugged in: with the saved ports
    /// or, the first time, with the only wired instrument there is.
    func autoStart() {
        if wanted || running { return }
        let s = processor.settings
        var name = s.in_port
        if name.isEmpty {
            let wired = inputs().filter { $0.endpoint?.kind == .wired }
            if wired.count != 1 { return } // several: the user chooses
            name = wired[0].name
        }
        setPorts(name, s.out_port.isEmpty ? Self.virtualOut : s.out_port)
        wanted = true
        connect()
    }

    func stop() {
        stopped = true
        wanted = false
        disconnect()
        keepAlive.stop()
        setStatus("")
    }

    private func connect() {
        let s = processor.settings
        let from = Self.find(inputs(), s.in_port), to = Self.find(outputs(), s.out_port)
        disconnect(keepBluetooth: from?.bluetooth)
        if s.in_port.isEmpty || s.out_port.isEmpty {
            wanted = false
            return setStatus("a_choose")
        }
        guard let from = from else { return setStatus("a_waiting", s.in_port) }
        guard let to = to else { return setStatus("a_waiting", s.out_port) }
        output = to.endpoint
        if let id = from.bluetooth {
            setStatus("a_connecting", from.name)
            let g = generation
            DispatchQueue.main.asyncAfter(deadline: .now() + 8) { [self] in
                if g == generation && !running && statusKey == "a_connecting" { setStatus("a_waiting", from.name) }
            }
            bluetoothID = id
            bluetooth.connect(id) // goes on in bluetoothLink()
        } else if let e = from.endpoint, let port = midi.open(e, { [processor] in processor.handle($0) }) {
            input = (port, e)
            begin()
        } else {
            wanted = false
            setStatus("a_openfail", from.name)
        }
    }

    private func bluetoothLink(_ link: BluetoothMIDI.Link, _ id: UUID) {
        guard wanted, id == bluetoothID else { return }
        let name = processor.settings.in_port
        switch link {
        case .up:
            begin()
        case .down: // BluetoothMIDI reconnects by itself
            endOutput()
            setStatus("a_waiting", name)
        case .failed, .denied:
            wanted = false
            disconnect()
            setStatus(link == .denied ? "bt_denied" : "a_openfail", name)
        }
    }

    /// The instrument is there: plays.
    private func begin() {
        if running { return }
        processor.setOutput(midi.output(to: output))
        keepAlive.start()
        statusKey = ""
        statusArg = ""
        running = true
        changed()
    }

    /// Ends what is sounding.
    private func endOutput() {
        if !running { return }
        running = false
        processor.setOutput(nil) // ends the notes being played
        let send = midi.output(to: output)
        for ch in 0..<16 { send([0xB0 | UInt8(ch), 123, 0]) } // all notes off, to be sure
        keepAlive.stop(after: 600) // the instrument may come back while the synth app is in front
    }

    private func disconnect(keepBluetooth: UUID? = nil) {
        generation += 1
        if let i = input { midi.close(i.port) }
        input = nil
        bluetoothID = nil
        endOutput()
        output = nil
        if keepBluetooth == nil { bluetooth.disconnect() }
    }

    // ---- Bluetooth search ----

    func searchBluetooth() { bluetooth.search() }

    /// Remembers an instrument found by a search.
    private func found(_ name: String, _ id: UUID) {
        if known[name] == id { return }
        known[name] = id
        write(known.mapValues(\.uuidString), "bluetooth.json")
        changed()
    }
}
