import AVFoundation

/// Keeps the app running while the synth app is in front. iOS suspends an app that is not visible
/// unless it plays audio, so this plays silence, mixed with the sound of the other apps. It is on only
/// while an instrument is connected, and for a while after it was lost.
final class KeepAlive {
    private var engine: AVAudioEngine?
    private var on = false
    private var end: DispatchWorkItem?
    private var observers: [NSObjectProtocol] = []

    init() {
        let center = NotificationCenter.default
        func watch(_ name: Notification.Name, _ action: @escaping (Notification) -> Void) {
            observers.append(center.addObserver(forName: name, object: nil, queue: .main, using: action))
        }
        // Headphones plugged in, another sample rate...
        watch(.AVAudioEngineConfigurationChange) { [weak self] n in
            if let self = self, self.on, n.object as? AVAudioEngine === self.engine { self.play() }
        }
        // After a phone call
        watch(AVAudioSession.interruptionNotification) { [weak self] n in
            let type = n.userInfo?[AVAudioSessionInterruptionTypeKey] as? UInt
            if let self = self, self.on, type == AVAudioSession.InterruptionType.ended.rawValue { self.play() }
        }
        watch(AVAudioSession.mediaServicesWereResetNotification) { [weak self] _ in
            if let self = self, self.on { self.play() }
        }
    }

    func start() {
        end?.cancel()
        end = nil
        if on && engine?.isRunning == true { return }
        on = true
        play()
    }

    func stop(after seconds: Double = 0) {
        end?.cancel()
        let work = DispatchWorkItem { [weak self] in
            guard let self = self, self.on else { return }
            self.on = false
            self.engine?.stop()
            self.engine = nil
            try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
        }
        end = work
        if seconds > 0 { DispatchQueue.main.asyncAfter(deadline: .now() + seconds, execute: work) } else { work.perform() }
    }

    private func play() {
        engine?.stop()
        engine = nil
        do {
            let session = AVAudioSession.sharedInstance()
            try session.setCategory(.playback, mode: .default, options: .mixWithOthers)
            try session.setActive(true)
            let e = AVAudioEngine()
            let silence = AVAudioSourceNode { isSilence, _, _, buffers in
                for b in UnsafeMutableAudioBufferListPointer(buffers) {
                    if let data = b.mData { memset(data, 0, Int(b.mDataByteSize)) }
                }
                isSilence.pointee = true
                return noErr
            }
            e.attach(silence)
            e.connect(silence, to: e.mainMixerNode, format: nil)
            try e.start()
            engine = e
        } catch {
            NSLog("Breath Shaper: may stop in the background: %@", String(describing: error))
        }
    }
}
