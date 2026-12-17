import Foundation

#if DEBUG && os(iOS) && arch(arm64)
    import Darwin
    import QuartzCore

    /// Scratch, for the performance audit: while the main thread misses frames, its stack is read from a second
    /// thread every few milliseconds, so a stall names the work that made it.
    final class PerfStalls: @unchecked Sendable {
        static let shared = PerfStalls()

        private let lock = NSLock()
        private var beat = 0.0
        private var lines: [String] = []
        private var mainPort: thread_t = 0
        private var low: UInt = 0
        private var high: UInt = 0
        private let pcs = UnsafeMutablePointer<UInt>.allocate(capacity: 64)
        private var started = false

        /// Called on the main thread.
        func begin() {
            guard !started else { return }
            started = true
            mainPort = mach_thread_self()
            let me = pthread_self()
            high = UInt(bitPattern: pthread_get_stackaddr_np(me))
            low = high - UInt(pthread_get_stacksize_np(me))
            beat = CACurrentMediaTime()
            let t = Thread { [self] in watch() }
            t.name = "perf-stalls"
            t.qualityOfService = .userInitiated
            t.start()
        }

        func alive() {
            lock.lock()
            beat = CACurrentMediaTime()
            lock.unlock()
        }

        func drain() -> [String] {
            lock.lock()
            defer { lock.unlock() }
            let out = lines
            lines.removeAll(keepingCapacity: true)
            return out
        }

        /// A stall is sampled for its first 1.5 s only: past that it is the test tool reading the screen.
        private func watch() {
            var known: [UInt: String] = [:]
            while true {
                usleep(24000)
                lock.lock()
                let since = CACurrentMediaTime() - beat
                lock.unlock()
                guard since > 0.03, since < 1.5 else { continue }
                let n = capture()
                guard n > 0 else { continue }
                let stamp = Int(Date().timeIntervalSince1970 * 1000)
                var parts: [String] = []
                for i in 0..<n {
                    let pc = pcs[i]
                    if let k = known[pc] {
                        parts.append(k)
                    } else {
                        let k = name(pc)
                        known[pc] = k
                        parts.append(k)
                    }
                }
                let names = parts.joined(separator: "<")
                lock.lock()
                lines.append("\(stamp) S \(Int(since * 1000)) \(names)")
                lock.unlock()
            }
        }

        /// Nothing in here may allocate or lock: the main thread is stopped and may hold either.
        private func capture() -> Int {
            guard thread_suspend(mainPort) == KERN_SUCCESS else { return 0 }
            var state = arm_thread_state64_t()
            var count = mach_msg_type_number_t(MemoryLayout<arm_thread_state64_t>.size / MemoryLayout<natural_t>.size)
            let kr = withUnsafeMutablePointer(to: &state) {
                $0.withMemoryRebound(to: natural_t.self, capacity: Int(count)) { thread_get_state(mainPort, ARM_THREAD_STATE64, $0, &count) }
            }
            var n = 0
            if kr == KERN_SUCCESS {
                pcs[0] = UInt(state.__pc)
                pcs[1] = UInt(state.__lr)
                n = 2
                var fp = UInt(state.__fp)
                while n < 64, fp >= low, fp < high - 16, fp % 8 == 0 {
                    guard let p = UnsafePointer<UInt>(bitPattern: fp) else { break }
                    pcs[n] = p[1]
                    n += 1
                    let next = p[0]
                    if next <= fp { break }
                    fp = next
                }
            }
            thread_resume(mainPort)
            return n
        }

        private func name(_ pc: UInt) -> String {
            var info = Dl_info()
            guard pc > 4096, dladdr(UnsafeRawPointer(bitPattern: pc), &info) != 0 else { return "?" }
            let image = info.dli_fname.map { String(cString: $0).split(separator: "/").last.map(String.init) ?? "?" } ?? "?"
            guard let s = info.dli_sname else { return image }
            return "\(image)!\(String(cString: s))"
        }
    }
#endif
