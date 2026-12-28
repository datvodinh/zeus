import AppRules
import DesignSystem
import SwiftUI

struct TimeCell: View {
    let label: String
    @Binding var hour: Int
    @Binding var minute: Int
    var id = ""

    var body: some View {
        DateCell(label: label, value: Fmt.clock(hour: hour, minute: minute), date: date, parts: .hourAndMinute, id: id)
    }

    private var date: Binding<Date> {
        Binding {
            Calendar.current.date(bySettingHour: hour, minute: minute, second: 0, of: .now) ?? .now
        } set: { now in
            let at = Calendar.current.dateComponents([.hour, .minute], from: now)
            hour = at.hour ?? hour
            minute = at.minute ?? minute
        }
    }
}

struct DateCell: View {
    let label: String
    let value: String
    @Binding var date: Date
    var from: Date?
    let parts: DatePickerComponents
    var id = ""

    var body: some View {
        #if os(iOS)
            Cell(label) {
                Text(value)
                    .monospacedDigit()
                    .frame(minWidth: 120, minHeight: 36, alignment: .trailing)
                    .accessibilityHidden(true)
                    .overlay(alignment: .trailing) { picker.datePickerStyle(.compact).colorMultiply(.clear) }
            }
        #else
            Cell(label) { picker.datePickerStyle(.field).fixedSize() }
        #endif
    }

    private var picker: some View {
        Group {
            if let from {
                DatePicker(label, selection: $date, in: from..., displayedComponents: parts)
            } else {
                DatePicker(label, selection: $date, displayedComponents: parts)
            }
        }
        .labelsHidden()
        .tint(Theme.accent)
        .accessibilityLabel(label)
        .accessibilityValue(value)
        .accessibilityIdentifier(id)
    }
}
