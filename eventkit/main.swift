import EventKit
import Foundation

struct CalendarRecord: Encodable {
    let id: String
    let name: String
    let account: String
    let colour: String
    let readOnly: Bool

    init(_ calendar: EKCalendar) {
        id = calendar.calendarIdentifier
        name = calendar.title
        account = calendar.source?.title ?? ""
        colour = CalendarRecord.hex(calendar.cgColor)
        readOnly = !calendar.allowsContentModifications
    }

    private static func hex(_ colour: CGColor?) -> String {
        guard let space = CGColorSpace(name: CGColorSpace.sRGB),
            let parts = colour?.converted(to: space, intent: .defaultIntent, options: nil)?.components,
            parts.count >= 3
        else { return "" }
        let bytes = parts.prefix(3).map { Int((min(max($0, 0), 1) * 255).rounded()) }
        return String(format: "#%02x%02x%02x", bytes[0], bytes[1], bytes[2])
    }
}

struct RecurrenceRecord: Encodable {
    let frequency: String
    let interval: Int
    let weekdays: [Int]

    init(_ rule: EKRecurrenceRule) {
        switch rule.frequency {
        case .daily: frequency = "daily"
        case .weekly: frequency = "weekly"
        case .monthly: frequency = "monthly"
        case .yearly: frequency = "yearly"
        @unknown default: frequency = ""
        }
        interval = rule.interval
        weekdays = (rule.daysOfTheWeek ?? []).map { $0.dayOfTheWeek.rawValue - 1 }
    }
}

struct EventRecord: Encodable {
    let id: String
    let calendar: String
    let title: String
    let start: Int
    let end: Int
    let allDay: Bool
    let guests: Int
    let organizer: String
    let organizedByMe: Bool
    let series: String
    let recurrence: RecurrenceRecord?

    init(_ event: EKEvent) {
        id = EventKey(event).text
        calendar = event.calendar?.calendarIdentifier ?? ""
        title = event.title ?? ""
        start = Int(event.startDate.timeIntervalSince1970)
        end = Int(event.endDate.timeIntervalSince1970)
        allDay = event.isAllDay
        guests = (event.attendees ?? []).filter { $0.participantType == .person && !$0.isCurrentUser }.count
        organizer = event.organizer?.name ?? ""
        organizedByMe = event.organizer?.isCurrentUser ?? true
        series = event.hasRecurrenceRules || event.isDetached
            ? "\(calendar)|\(EventRecord.seriesOf(event.calendarItemExternalIdentifier ?? event.calendarItemIdentifier))"
            : ""
        recurrence = event.recurrenceRules?.first.map(RecurrenceRecord.init)
    }

    // EventKit adds /RID=<date> to the id of a changed instance. Google starts a new series,
    // <id>_R<date>@google.com, when a person changes "this and following events".
    private static func seriesOf(_ identifier: String) -> String {
        identifier.replacingOccurrences(
            of: "/RID=.*$|_R[0-9]{8}(T[0-9]{6})?(?=@)", with: "", options: .regularExpression)
    }
}

struct EventKey {
    let start: Int
    let occurrence: Int
    let identifier: String

    init(_ event: EKEvent) {
        start = Int(event.startDate.timeIntervalSince1970)
        occurrence = Int((event.occurrenceDate ?? event.startDate).timeIntervalSince1970)
        identifier = event.eventIdentifier ?? ""
    }

    var text: String { "\(start)|\(occurrence)|\(identifier)" }
}

func fail(_ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(1)
}

func write<T: Encodable>(_ value: T) {
    do {
        FileHandle.standardOutput.write(try JSONEncoder().encode(value) + Data("\n".utf8))
    } catch {
        fail("cannot encode the answer: \(error.localizedDescription)")
    }
}

// macOS gives calendar access to the app that started this process. A terminal without
// NSCalendarsFullAccessUsageDescription cannot get it, so the helper must ask as itself.
func askForAccessAsItself() {
    let started = "TERMCAL_EVENTKIT_STARTED"
    guard getenv(started) == nil,
        let path = Bundle.main.executablePath,
        let symbol = dlsym(UnsafeMutableRawPointer(bitPattern: -2), "responsibility_spawnattrs_setdisclaim")
    else { return }
    typealias SetDisclaim = @convention(c) (UnsafeMutablePointer<posix_spawnattr_t?>, Int32) -> Int32
    var attributes: posix_spawnattr_t?
    guard posix_spawnattr_init(&attributes) == 0,
        posix_spawnattr_setflags(&attributes, Int16(POSIX_SPAWN_SETEXEC)) == 0,
        unsafeBitCast(symbol, to: SetDisclaim.self)(&attributes, 1) == 0
    else { return }
    setenv(started, "1", 1)
    posix_spawn(nil, path, nil, &attributes, CommandLine.unsafeArgv, environ)
}

func openStore() -> EKEventStore {
    let store = EKEventStore()
    let answered = DispatchSemaphore(value: 0)
    var granted = false
    var problem: Error?
    store.requestFullAccessToEvents { allowed, error in
        granted = allowed
        problem = error
        answered.signal()
    }
    answered.wait()
    if granted { return store }
    let reason = problem.map { " (\($0.localizedDescription))" } ?? ""
    fail("termcal has no access to your calendars\(reason). "
        + "Allow termcal in System Settings > Privacy & Security > Calendars.")
}

askForAccessAsItself()

let arguments = Array(CommandLine.arguments.dropFirst())
switch arguments.first {
case "calendars":
    write(openStore().calendars(for: .event).map(CalendarRecord.init))
case "events" where arguments.count == 3:
    guard let from = TimeInterval(arguments[1]), let to = TimeInterval(arguments[2]) else {
        fail("the start and the end must be seconds since 1970")
    }
    let store = openStore()
    let range = store.predicateForEvents(
        withStart: Date(timeIntervalSince1970: from), end: Date(timeIntervalSince1970: to), calendars: nil)
    write(store.events(matching: range).map(EventRecord.init))
default:
    fail("usage: termcal-eventkit calendars | events <start> <end>")
}
