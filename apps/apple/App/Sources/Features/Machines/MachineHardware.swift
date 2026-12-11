import ClientKit
import DesignSystem
import SwiftUI

/// A worker's Hardware group, after its sign-ins: the processor and graphics, then the load, memory and disk as meters
/// while it is online and as plain values when it is not; none for a daemon too old to say.
struct MachineHardware: View {
    @Environment(Client.self) private var client
    let machine: String

    var body: some View {
        let m = client.workers.first { $0.id == machine }
        let rows = m.map(Self.rows) ?? []
        Group {
            if !rows.isEmpty {
                Group2(head: "Hardware") {
                    ForEach(Array(rows.enumerated()), id: \.element.label) { i, r in
                        if i > 0 { Sep() }
                        if let pct = r.meter {
                            meter(r, pct)
                        } else {
                            Cell(r.label, value: r.value)
                                .accessibilityElement(children: .combine)
                                .accessibilityIdentifier(Self.id(r))
                        }
                    }
                }
                .region("machine-hardware")
            }
        }
        // The broker sends no event for a load reading, so the page asks again every 15 seconds, as the web's does.
        .task(id: machine) {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(15))
                if !Task.isCancelled { _ = try? await client.loadWorkers() }
            }
        }
    }

    static func rows(_ m: Protocol_V1_Machine) -> [HardwareRow] {
        let h = m.hardware
        return Hardware.rows(
            m.hasHardware
                ? HardwareFacts(cpu: h.cpu, cores: Int(h.cores), gpu: h.gpu, memoryBytes: h.memoryBytes, diskBytes: h.diskBytes) : nil,
            load: m.online && m.hasLoad ? LoadFacts(cpu: m.load.cpu, memory: m.load.memory, diskFreeBytes: m.load.diskFreeBytes) : nil)
    }

    /// "hardware-processor-load", for the tests.
    static func id(_ r: HardwareRow) -> String { "hardware-" + r.label.lowercased().replacingOccurrences(of: " ", with: "-") }

    private func meter(_ r: HardwareRow, _ pct: Double) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(r.label).font(Theme.F.body).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Text(r.value).font(Theme.F.sub).foregroundStyle(Theme.text2).lineLimit(1)
            }
            GeometryReader { g in
                ZStack(alignment: .leading) {
                    Capsule().fill(Theme.fill)
                    Capsule().fill(Theme.text).frame(width: g.size.width * pct / 100)
                }
            }
            .frame(height: 4)
        }
        .padding(.horizontal, Theme.S.cell)
        .padding(.vertical, 12)
        .frame(minHeight: Theme.S.cellHeight)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(Self.id(r))
    }
}
