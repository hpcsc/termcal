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

func fail(_ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(1)
}

func write<T: Encodable>(_ value: T) {
    do {
        FileHandle.standardOutput.write(try JSONEncoder().encode(value))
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

switch CommandLine.arguments.dropFirst().first {
case "calendars":
    write(openStore().calendars(for: .event).map(CalendarRecord.init))
default:
    fail("usage: termcal-eventkit calendars")
}
