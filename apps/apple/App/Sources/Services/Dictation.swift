import AVFoundation
import DesignSystem
import Speech
import SwiftUI

/// Dictation into the composer: the microphone is on only while you dictate. Speech turns into text as you talk, and
/// the input level drives the waveform. Cancel drops it; Stop keeps the words in the field; Send sends them.
@MainActor
@Observable
final class Dictation {
    private(set) var text = ""
    private(set) var levels: [CGFloat] = Array(repeating: 0.06, count: 36)
    private(set) var on = false
    private(set) var error = ""
    @ObservationIgnored private let audio = AudioFeed()

    func start() async {
        error = ""
        text = ""
        guard await AudioFeed.allowed() else {
            error = "Allow the microphone and speech recognition in Settings to dictate."
            return
        }
        do {
            try audio.start(
                level: { [weak self] level in
                    Task { @MainActor in self?.push(level) }
                },
                words: { [weak self] words in
                    Task { @MainActor in self?.text = words }
                })
        } catch {
            self.error = "Dictation isn\u{2019}t available right now."
            return
        }
        on = true
    }

    /// Stops listening and keeps what was heard.
    @discardableResult
    func stop() -> String {
        audio.stop()
        on = false
        levels = levels.map { _ in 0.06 }
        return text
    }

    func cancel() {
        audio.cancel()
        on = false
        text = ""
    }

    private func push(_ level: CGFloat) {
        levels.removeFirst()
        levels.append(max(0.06, min(1, level)))
    }
}

/// The audio side, off the main actor: the input tap feeds the recognizer and reports a level for each buffer. Its
/// callbacks are built here, outside any actor, because the system calls them on its own queues.
private final class AudioFeed: @unchecked Sendable {
    private let engine = AVAudioEngine()
    private var request: SFSpeechAudioBufferRecognitionRequest?
    private var task: SFSpeechRecognitionTask?

    static func allowed() async -> Bool {
        let speech = await withCheckedContinuation { (c: CheckedContinuation<Bool, Never>) in
            SFSpeechRecognizer.requestAuthorization { c.resume(returning: $0 == .authorized) }
        }
        guard speech else { return false }
        return await AVAudioApplication.requestRecordPermission()
    }

    struct Unavailable: Error {}

    func start(level: @escaping @Sendable (CGFloat) -> Void, words: @escaping @Sendable (String) -> Void) throws {
        guard let recognizer = SFSpeechRecognizer(), recognizer.isAvailable else { throw Unavailable() }
        #if os(iOS)
            let session = AVAudioSession.sharedInstance()
            try session.setCategory(.record, mode: .measurement, options: .duckOthers)
            try session.setActive(true, options: .notifyOthersOnDeactivation)
        #endif
        let request = SFSpeechAudioBufferRecognitionRequest()
        request.shouldReportPartialResults = true
        self.request = request
        let input = engine.inputNode
        input.installTap(onBus: 0, bufferSize: 1024, format: input.outputFormat(forBus: 0), block: Self.tap(Feed(request: request), level))
        engine.prepare()
        try engine.start()
        task = recognizer.recognitionTask(with: request, resultHandler: Self.heard(words))
    }

    private static func heard(_ words: @escaping @Sendable (String) -> Void) -> @Sendable (SFSpeechRecognitionResult?, (any Error)?) -> Void {
        { result, _ in
            if let r = result { words(r.bestTranscription.formattedString) }
        }
    }

    /// The request, handed to the audio thread (it is fed only from there).
    private struct Feed: @unchecked Sendable {
        let request: SFSpeechAudioBufferRecognitionRequest
    }

    private static func tap(_ feed: Feed, _ level: @escaping @Sendable (CGFloat) -> Void) -> AVAudioNodeTapBlock {
        { buffer, _ in
            feed.request.append(buffer)
            guard let data = buffer.floatChannelData?[0], buffer.frameLength > 0 else { return }
            var sum: Float = 0
            for i in 0..<Int(buffer.frameLength) { sum += data[i] * data[i] }
            let rms = sqrt(sum / Float(buffer.frameLength))
            level(CGFloat(min(1, rms * 12)))
        }
    }

    func stop() {
        if engine.isRunning {
            engine.stop()
            engine.inputNode.removeTap(onBus: 0)
        }
        request?.endAudio()
        request = nil
        task?.finish()
        task = nil
        #if os(iOS)
            try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
        #endif
    }

    func cancel() {
        task?.cancel()
        task = nil
        stop()
    }
}

/// The live waveform: one capsule per recent level, centered.
struct Waveform: View {
    let levels: [CGFloat]

    var body: some View {
        HStack(alignment: .center, spacing: 3) {
            ForEach(Array(levels.enumerated()), id: \.offset) { _, l in
                Capsule().fill(Theme.text).frame(width: 3, height: max(3, 28 * l))
            }
        }
        .frame(height: 30)
        .animation(.linear(duration: 0.08), value: levels)
        .accessibilityHidden(true)
    }
}
