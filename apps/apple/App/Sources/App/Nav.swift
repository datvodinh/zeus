import AppRules
import ClientKit
import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var phoneTab: PhoneTab?
}

enum ProjectPart: Hashable { case main, look, code, machines }

struct ProjectPopover: Equatable {
    let project: String
    var part = ProjectPart.main
}

enum FullPage: Hashable, Codable, Identifiable {
    case screen(String)
    case file(FileSpot)
    case artifact(String, String)
    case change(ChangeTarget)

    var id: Self { self }

    init?(_ route: Route) {
        switch route {
        case .file(let spot): self = .file(spot)
        case .artifact(let project, let name): self = .artifact(project, name)
        case .change(let target): self = .change(target)
        default: return nil
        }
    }
}

struct ScheduleDraftIn: Identifiable, Equatable {
    let project: String
    var id: String { project }
}

@MainActor
@Observable
final class Nav {
    var tab: PhoneTab = .projects
    var projectsPath: [Route] = []
    var inboxPath: [Route] = []
    var agendaPath: [Route] = []
    var machinesPath: [Route] = []
    var agentsPath: [Route] = []
    var keysPath: [Route] = []
    var searchPath: [Route] = []

    /// What a phone's Machines tab shows. The desk has a place for each.
    var part = MachinesPart.machines
    var overviewTab = OverviewTab.threads
    var inboxItem: String? { didSet { inboxNext = nil } }
    /// What is open in the Inbox once `inboxItem` has left it.
    var inboxNext: String?
    var archived = false
    var query = ""
    var searching = false
    /// What you look for among the machines and among the keys.
    var machineWords = ""
    var keyWords = ""

    let gate = Gate()
    var account = false
    var settingsPath: [SettingsPage] = []
    var saysIn: String?
    var newProject = false
    var addMachine = false
    var addingFile: String?
    var newSchedule: ScheduleDraftIn?
    var projectSettings: ProjectPopover?
    var threadPlan: String?
    var full: FullPage?
    var pip: String?
    var control: String?
    var addConnection = false
    var showsKeys = false

    var found: FoundMessage?
    var target: ThreadTarget?
    var threadWords = ""
    var threadFrom = ""
    var focusComposer = 0
    var driving = false
    private(set) var zooms: [Route: String] = [:]

    private(set) var desk = Nav.onMac
    /// The project you are in, or were in when the app was closed. It is known before the first picture: the app opened the
    /// first project for a moment, and that one stayed.
    var lastProject: String? = Nav.left { didSet { went = true } }
    /// Whether you were in a project since the app started.
    @ObservationIgnored private(set) var went = false
    private var side = DeskSide(kept: !UserDefaults.standard.bool(forKey: "sideHidden"))
    private(set) var narrow = false
    private var panes: [PhoneTab: Bool] = [:]
    private var barsAway: Set<PhoneTab> = []
    @ObservationIgnored private var kept: [String: Kept] = [:]
    private var offers: [String: Route] = [:]
    @ObservationIgnored var projectOf: (String) -> String? = { _ in nil }
    /// Whether the Inbox has anything to list, also while that is not known yet.
    var waits: () -> Bool = { true }
    @ObservationIgnored var fronts: (() -> Void)?

    private struct Kept {
        var pages: [Route]
        var tab: OverviewTab
    }

    private static var left: String? { UserDefaults.standard.string(forKey: "lastProject").flatMap { $0.isEmpty ? nil : $0 } }

    private static let onMac: Bool = {
        #if os(macOS)
            true
        #else
            false
        #endif
    }()

    private var stacks: Stacks {
        get {
            Stacks(
                tab: tab,
                [
                    .projects: projectsPath, .inbox: inboxPath, .agenda: agendaPath, .machines: machinesPath, .agents: agentsPath, .keys: keysPath,
                    .search: searchPath
                ])
        }
        set {
            if tab != newValue.tab { tab = newValue.tab }
            if projectsPath != newValue[.projects] { projectsPath = newValue[.projects] }
            if inboxPath != newValue[.inbox] { inboxPath = newValue[.inbox] }
            if agendaPath != newValue[.agenda] { agendaPath = newValue[.agenda] }
            if machinesPath != newValue[.machines] { machinesPath = newValue[.machines] }
            if agentsPath != newValue[.agents] { agentsPath = newValue[.agents] }
            if keysPath != newValue[.keys] { keysPath = newValue[.keys] }
            if searchPath != newValue[.search] { searchPath = newValue[.search] }
        }
    }

    func path(_ t: PhoneTab) -> Binding<[Route]> {
        switch t {
        case .projects: Binding(get: { self.projectsPath }, set: { self.projectsPath = $0 })
        case .inbox: Binding(get: { self.inboxPath }, set: { self.inboxPath = $0 })
        case .agenda: Binding(get: { self.agendaPath }, set: { self.agendaPath = $0 })
        case .machines: Binding(get: { self.machinesPath }, set: { self.machinesPath = $0 })
        case .agents: Binding(get: { self.agentsPath }, set: { self.agentsPath = $0 })
        case .keys: Binding(get: { self.keysPath }, set: { self.keysPath = $0 })
        case .search: Binding(get: { self.searchPath }, set: { self.searchPath = $0 })
        }
    }

    var current: [Route] { path(tab).wrappedValue }

    func barHidden(_ t: PhoneTab) -> Bool { !path(t).wrappedValue.isEmpty || barsAway.contains(t) }

    func barLags(_ t: PhoneTab) -> Bool { path(t).wrappedValue.isEmpty == barsAway.contains(t) }

    func moveBar(_ t: PhoneTab, away: Bool) {
        withAnimation(.settle) { if away { barsAway.insert(t) } else { barsAway.remove(t) } }
    }

    func top(_ r: Route) -> Bool { current.last == r && (!desk || paneShown) }

    func select(_ r: Route) {
        if desk {
            open(r)
            if sideOver { showSide(false) }
            return
        }
        if goes(to: r) { return }
        account = false
        switch r {
        case .machine, .harness, .credentials, .credential: stacks.select(.machines, [r])
        case .schedule, .scheduleRun: stacks.select(.agenda, [r])
        default: stacks.select(.projects, [r])
        }
    }

    func open(_ r: Route, from source: String? = nil) {
        zooms[r] = source
        if case .desktop = r {} else { comeForward() }
        if goes(to: r) { return }
        account = false
        if case .thread(let id) = r {
            if let target, !target.kept(opening: id) { self.target = nil }
            if pip == id { pip = nil }
        }
        if desk {
            beside(r)
        } else if current.last != r {
            moveBar(tab, away: true)
            stacks.push(r)
        }
    }

    func openThread(_ id: String, at target: ThreadTarget) {
        self.target = target
        open(.thread(id))
    }

    func newThread(in project: String, from thread: String = "", words: String = "") {
        threadWords = words
        threadFrom = thread
        open(.newThread(project))
    }

    func openOverview(_ project: String, _ tab: OverviewTab) {
        if desk {
            comeForward()
            land(on: project)
            projectsPath = []
            overviewTab = tab
            pane = true
        } else {
            overviewTab = tab
            open(.overview(project))
        }
    }

    func addFile(to project: String) {
        openOverview(project, .files)
        addingFile = project
    }

    func reveal(_ project: String, message: String) {
        found = FoundMessage(project: project, message: message)
        open(.chat(project))
    }

    func returnTo(_ r: Route) {
        if desk, case .chat = r {
            open(r)
            return
        }
        comeForward()
        if !stacks.returnTo(r) { open(r) }
    }

    private func comeForward() {
        if full != nil { full = nil }
        fronts?()
    }

    func replaceTop(with r: Route) {
        if !stacks.replaceTop(with: r) { open(r) }
    }

    func back() { stacks.back() }

    func leave(_ r: Route) { if current.last == r { back() } }

    private func goes(to r: Route) -> Bool {
        switch r {
        case .inbox: land(.inbox)
        case .inboxItem(let id):
            land(.inbox)
            inboxItem = id
        case .agenda: land(.agenda)
        case .machines:
            land(.machines)
            part = .machines
        case .agents:
            land(desk ? .agents : .machines)
            part = .agents
        case .credentials where desk: land(.keys)
        case .settings: account = true
        case .search where desk: searching = true
        case .search: land(.search)
        default: return false
        }
        return true
    }

    private func land(_ to: PhoneTab) {
        account = false
        if desk { move { tab = to } } else { stacks.select(to) }
    }
}

extension Nav {
    var pane: Bool {
        get { panes[tab] ?? false }
        set { panes[tab] = newValue }
    }

    var paneShown: Bool { !archived && Desk.paneShown(tab: tab, chat: lastProject, open: pane, pages: current) }

    var hasPane: Bool {
        switch tab {
        case .projects: lastProject != nil && !archived
        case .agenda, .machines: !current.isEmpty || offers[home] != nil
        case .inbox, .agents, .keys, .search: false
        }
    }

    var paneWide: Bool {
        switch current.last {
        case .change, .file, .artifact: true
        default: false
        }
    }

    var home: String {
        switch tab {
        case .projects: lastProject ?? ""
        case .inbox, .search: "inbox"
        case .agenda: "agenda"
        case .machines: "machines"
        case .agents: "agents"
        case .keys: "keys"
        }
    }

    /// The list a project has open in its overview. On a Mac the overviews of the projects you were in are still there.
    func overview(of project: String) -> OverviewTab { !desk || home == project ? overviewTab : kept[project]?.tab ?? .threads }

    func chat(of projects: [Project]) -> String? { Desk.chat(tab: tab, last: lastProject, projects: projects.map(\.id)) }

    /// The project marked in the sidebar.
    func opened(of projects: [Project]) -> String? { archived ? nil : chat(of: projects) }

    private func move(_ change: () -> Void) {
        kept[home] = Kept(pages: current, tab: overviewTab)
        archived = false
        change()
        let was = kept[home]
        stacks.current = was?.pages ?? []
        overviewTab = was?.tab ?? .threads
    }

    func land(on project: String) {
        guard tab != .projects || lastProject != project || archived else { return }
        if let found, !found.kept(opening: project) { self.found = nil }
        move {
            tab = .projects
            lastProject = project
        }
    }

    private func beside(_ r: Route) {
        switch r {
        case .chat(let p): land(on: p)
        case .overview(let p): openOverview(p, overviewTab)
        case .project(let p): settings(p, .main)
        case .projectMachines(let p): settings(p, .machines)
        case .archived:
            move { tab = .projects }
            archived = true
        case .desktop(let id): full = .screen(id)
        case .machine, .harness, .credential:
            move { tab = r.place ?? .machines }
            show(r)
        case .schedule where tab == .agenda: show(r)
        case .scheduleRun where tab == .agenda: push(r)
        default:
            if let p = r.project(of: projectOf), tab != .projects || lastProject != p || archived {
                land(on: p)
                projectsPath = []
            }
            push(r)
        }
    }

    private func settings(_ project: String, _ part: ProjectPart) {
        land(on: project)
        projectSettings = ProjectPopover(project: project, part: part)
    }

    private func show(_ r: Route) {
        stacks.current = [r]
        pane = true
    }

    private func push(_ r: Route) {
        if current.last != r { stacks.push(r) }
        pane = true
    }

    var paneGoesBack: Bool { paneGoesBack(on: tab) }

    func paneGoesBack(on tab: PhoneTab) -> Bool { path(tab).wrappedValue.count > (tab == .projects ? 0 : 1) }

    /// What belongs to a project stands in a column of the window. What you open of any other page floats beside it.
    var paneFloats: Bool { tab != .projects }

    func offer(_ r: Route?, for home: String) { if offers[home] != r { offers[home] = r } }

    /// Whether the list beside the page is yours to hide: only the projects are.
    var sideFolds: Bool { DeskSide.folds(on: tab) }
    /// The projects give way for the pane in a window too narrow for both and a page.
    var sideGives: Bool { sideFolds && narrow && paneShown }
    /// Whether anything is in the list of this place, also while that is not known yet.
    private var lists: Bool {
        switch tab {
        case .inbox: waits()
        case .keys: Stores.credentials.connections?.isEmpty != true
        default: true
        }
    }
    var sideShown: Bool { side.shown(on: tab, gives: sideGives, full: lists) }
    /// Whether the list takes room from the page. Where it gives way, an iPad shows it over the page.
    var sideBeside: Bool { side.beside(on: tab, gives: sideGives, full: lists) }
    var sideOver: Bool { sideGives && sideShown }
    var sideKept: Bool { side.kept }

    func stands(in window: CGFloat) {
        let now = DeskColumns.of(mac: Self.onMac).narrow(Double(window))
        if narrow != now { narrow = now }
    }

    func showSide(_ on: Bool) {
        guard sideFolds else { return }
        guard on, sideGives, Self.onMac else {
            side.shows(on, gives: sideGives)
            return
        }
        side.shows(true, gives: false)
        pane = false
    }

    /// The pane has come or gone where the list gives way for it.
    func sideTurns() { side.turns() }

    /// The projects, at the chat you were in last.
    func selectProjects() {
        if let lastProject {
            select(.chat(lastProject))
        } else {
            comeForward()
            land(.projects)
        }
    }

    func togglePane() {
        if paneShown {
            pane = false
            return
        }
        if tab != .projects, current.isEmpty, let first = offers[home] { stacks.current = [first] }
        pane = true
    }

    /// Whether the main window says what was done, and not a sheet or a window over it.
    var says: Bool { !account && saysIn == nil }

    var escapes: Bool { EscapeStep.next(searching: searching, pane: paneShown) != .nothing }

    func escape() {
        switch EscapeStep.next(searching: searching, pane: paneShown) {
        case .palette:
            searching = false
            query = ""
        case .pane: pane = false
        case .nothing: break
        }
    }

    func forget(_ project: String) {
        let gone: (Route) -> Bool = { r in
            if case .thread(let id) = r, self.projectOf(id) == nil { return true }
            return r.project(of: self.projectOf) == project
        }
        kept[project] = nil
        if lastProject == project { lastProject = nil }
        if projectSettings?.project == project { projectSettings = nil }
        var next = stacks
        for t in PhoneTab.allCases { next[t] = Array(next[t].prefix { !gone($0) }) }
        stacks = next
    }

    func lay(_ layout: AppLayout) {
        let on = layout == .desk
        guard on != desk else { return }
        if on {
            let moved = DeskPane(phone: projectsPath)
            if let p = moved.project { lastProject = p }
            projectsPath = moved.pages
            let machines = DeskMachines(phone: machinesPath, part: part)
            machinesPath = []
            path(machines.place).wrappedValue = machines.pages
            if tab == .machines { tab = machines.place }
            panes = [.projects: moved.open, .machines: !machinesPath.isEmpty, .agenda: !agendaPath.isEmpty]
            if tab == .search { tab = .projects }
        } else {
            projectsPath = DeskPane(project: lastProject, open: panes[.projects] ?? false, pages: projectsPath).phone
            if panes[.machines] != true { machinesPath = [] }
            if panes[.agenda] != true { agendaPath = [] }
            let place = tab == .agents || tab == .keys ? tab : .machines
            let machines = DeskMachines(place: place, pages: path(place).wrappedValue)
            (part, machinesPath) = (machines.part, machines.phone)
            if tab == place { tab = .machines }
            (agentsPath, keysPath) = ([], [])
        }
        desk = on
    }
}
