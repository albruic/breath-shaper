import CoreBluetooth
import Foundation

/// Finds Bluetooth MIDI instruments and plays one of them, without Apple's Bluetooth MIDI driver.
///
/// That driver (CABTMIDICentralViewController) would show the instrument to every app: a synth app that
/// listens to all MIDI inputs would then play each note twice, once from the instrument and once
/// from us. Here only Breath Shaper hears it. The connection also comes back by itself when the
/// instrument is switched on again. An instrument connected with Apple's driver by another app still
/// works: it is in the list of CoreMIDI sources.
final class BluetoothMIDI: NSObject, CBCentralManagerDelegate, CBPeripheralDelegate {
    enum Link { case up, down, failed, denied }

    // Told on the main queue
    var onFound: ((_ name: String, _ id: UUID) -> Void)?
    var onSearch: ((_ status: String) -> Void)? // the texts of the page: bt_scanning, bt_found...
    var onLink: ((_ link: Link, _ id: UUID) -> Void)?
    /// Called on the Bluetooth queue with each MIDI message.
    var onMessage: (([UInt8]) -> Void)?

    private static let service = CBUUID(string: "03B80E5A-EDE8-4B33-A751-6CE34EC4C700")
    private static let characteristic = CBUUID(string: "7772E5DB-3868-4112-A1A9-F2669D106BF3")
    /// Some instruments do not announce the MIDI service: recognise them by name.
    private static let names = "midi|travel|odisei|sax|clari|flute|\\bwind|aerophone|\\bewi|\\bnu(rad|evi|vi)|sylphyo|warbl|robkoo"
    private static let searchSeconds = 12.0

    // Everything below belongs to this queue. It is not the main one: the window must not delay a note.
    private let queue = DispatchQueue(label: "Breath Shaper Bluetooth", qos: .userInteractive)
    private var central: CBCentralManager? // made when first needed: this is when iOS asks for permission
    private var searching = false, scanStarted = false, found = false
    private var seen: [UUID: CBPeripheral] = [:]
    private var wanted: UUID? // the instrument to play
    private var instrument: CBPeripheral?
    private var linked = false
    private var parser = BluetoothParser()

    // ---- requests, from any thread ----

    func search() {
        queue.async { [self] in
            if searching { return }
            searching = true
            found = false
            say("bt_scanning")
            wakeUp()
        }
    }

    /// Connects to an instrument, now or as soon as it is switched on, until disconnect().
    func connect(_ id: UUID) {
        queue.async { [self] in
            if wanted == id && linked { return tell(.up) }
            release()
            wanted = id
            wakeUp()
        }
    }

    func disconnect() {
        queue.async { [self] in
            wanted = nil
            release()
        }
    }

    // ---- on the queue ----

    private func say(_ status: String) { DispatchQueue.main.async { self.onSearch?(status) } }
    private func tell(_ link: Link) {
        guard let id = wanted else { return }
        DispatchQueue.main.async { self.onLink?(link, id) }
    }

    private func wakeUp() {
        if let c = central {
            centralManagerDidUpdateState(c)
        } else {
            central = CBCentralManager(delegate: self, queue: queue, options: [CBCentralManagerOptionShowPowerAlertKey: false])
        }
    }

    func centralManagerDidUpdateState(_ c: CBCentralManager) {
        switch c.state {
        case .poweredOn:
            if searching { startScan(c) }
            if wanted != nil && instrument == nil { reach(c) }
        case .unknown, .resetting:
            lost()
        default:
            let denied = c.state == .unauthorized
            if searching {
                searching = false
                scanStarted = false
                say(denied ? "bt_denied" : "bt_off")
            }
            lost()
            if denied { tell(.denied) }
        }
    }

    /// Bluetooth has stopped: iOS has forgotten its connections.
    private func lost() {
        instrument = nil
        seen = [:]
        if linked {
            linked = false
            tell(.down)
        }
    }

    private func startScan(_ c: CBCentralManager) {
        if scanStarted { return }
        scanStarted = true
        // An instrument that iOS is already connected to does not announce itself any more.
        for p in c.retrieveConnectedPeripherals(withServices: [Self.service]) { report(p, p.name) }
        c.scanForPeripherals(withServices: nil)
        queue.asyncAfter(deadline: .now() + Self.searchSeconds) { [self] in
            if !scanStarted { return }
            searching = false
            scanStarted = false
            if c.state == .poweredOn {
                c.stopScan()
                if wanted != nil && instrument == nil { reach(c) } // may need the scan itself
            }
            say(found ? "bt_found" : "bt_none")
        }
    }

    func centralManager(_ c: CBCentralManager, didDiscover p: CBPeripheral, advertisementData data: [String: Any], rssi: NSNumber) {
        if p.identifier == wanted && instrument == nil {
            if !scanStarted { c.stopScan() }
            join(c, p)
        }
        if !scanStarted { return }
        let name = data[CBAdvertisementDataLocalNameKey] as? String ?? p.name
        let services = data[CBAdvertisementDataServiceUUIDsKey] as? [CBUUID] ?? []
        if services.contains(Self.service)
            || name?.range(of: Self.names, options: [.regularExpression, .caseInsensitive]) != nil { report(p, name) }
    }

    private func report(_ p: CBPeripheral, _ name: String?) {
        found = true
        seen[p.identifier] = p
        let trimmed = (name ?? "").trimmingCharacters(in: .whitespaces)
        let id = p.identifier, shown = trimmed.isEmpty ? "MIDI \(id.uuidString.prefix(4))" : trimmed
        DispatchQueue.main.async { self.onFound?(shown, id) }
    }

    private func reach(_ c: CBCentralManager) {
        guard let id = wanted else { return }
        if let p = seen[id] ?? c.retrievePeripherals(withIdentifiers: [id]).first {
            join(c, p)
        } else if !scanStarted {
            c.scanForPeripherals(withServices: [Self.service]) // iOS has forgotten it: wait until it is seen
        }
    }

    private func join(_ c: CBCentralManager, _ p: CBPeripheral) {
        instrument = p // CoreBluetooth does not keep it for us
        p.delegate = self
        c.connect(p) // no time limit: succeeds when the instrument is switched on
    }

    private func release() {
        linked = false
        guard let p = instrument else { return }
        instrument = nil
        if central?.state == .poweredOn { central?.cancelPeripheralConnection(p) }
    }

    /// Not an instrument we can play.
    private func fail(_ why: String) {
        NSLog("Breath Shaper: Bluetooth: %@", why)
        tell(.failed)
        wanted = nil
        release()
    }

    func centralManager(_ c: CBCentralManager, didConnect p: CBPeripheral) {
        if p == instrument { p.discoverServices([Self.service]) }
    }

    func centralManager(_ c: CBCentralManager, didFailToConnect p: CBPeripheral, error: Error?) {
        again(c, p)
    }

    func centralManager(_ c: CBCentralManager, didDisconnectPeripheral p: CBPeripheral, error: Error?) {
        again(c, p)
    }

    private func again(_ c: CBCentralManager, _ p: CBPeripheral) {
        guard p == instrument else { return }
        if linked {
            linked = false
            tell(.down)
        }
        queue.asyncAfter(deadline: .now() + 0.5) { [self] in
            if p == instrument && p.state == .disconnected && c.state == .poweredOn { c.connect(p) }
        }
    }

    func peripheral(_ p: CBPeripheral, didDiscoverServices error: Error?) {
        guard p == instrument else { return }
        guard let s = p.services?.first(where: { $0.uuid == Self.service }) else {
            if error == nil { fail("no MIDI service") }
            return
        }
        p.discoverCharacteristics([Self.characteristic], for: s)
    }

    func peripheral(_ p: CBPeripheral, didDiscoverCharacteristicsFor service: CBService, error: Error?) {
        guard p == instrument else { return }
        guard let c = service.characteristics?.first(where: { $0.uuid == Self.characteristic }) else {
            if error == nil { fail("no MIDI characteristic") }
            return
        }
        // The BLE-MIDI specification asks for this read. It is also what makes iOS offer to pair with
        // an instrument that requires it.
        p.readValue(for: c)
        p.setNotifyValue(true, for: c)
    }

    func peripheral(_ p: CBPeripheral, didUpdateNotificationStateFor c: CBCharacteristic, error: Error?) {
        guard p == instrument else { return }
        if let e = error { return fail(e.localizedDescription) }
        if c.isNotifying && !linked {
            parser = BluetoothParser()
            linked = true
            tell(.up)
        }
    }

    func peripheral(_ p: CBPeripheral, didUpdateValueFor c: CBCharacteristic, error: Error?) {
        guard linked, p == instrument, let data = c.value, let receive = onMessage else { return }
        parser.feed([UInt8](data), receive)
    }

    /// The instrument has changed what it offers, for example after an update.
    func peripheral(_ p: CBPeripheral, didModifyServices invalidated: [CBService]) {
        if p == instrument && invalidated.contains(where: { $0.uuid == Self.service }) { p.discoverServices([Self.service]) }
    }
}
