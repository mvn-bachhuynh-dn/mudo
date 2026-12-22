import Foundation
import MuDoCore
import Observation
import Security

/// User settings (spec 6.5). Server list and numbers in UserDefaults, tokens in the Keychain.
@MainActor
@Observable
final class AppSettings {
    private enum Key {
        static let servers = "servers"
        static let stale = "staleMinutes"
        static let snooze = "snoozeMinutes"
        static let hideIdle = "hideIdleAfterHours"
        static let ignoredPaths = "ignoredPaths"
        static let allDisplays = "showOnAllDisplays"
        static let dodge = "dodgeOnHover"
        static let dodgeWindow = "dodgeWindowMs"
        static let autoAck = "autoAckInView"
        static let slackTeam = "slackTeamID"
        static let showKiroCrew = "showKiroCrewSessionsWithoutSlack"
        static let checkUpdates = "checkForUpdates"
        static let showAccounts = "showAccountsTab"
        static let sortAccounts = "sortAccountsUsableFirst"
        static let lastUpdateCheck = "lastUpdateCheck"
        static let latestVersion = "latestVersion"
        static let latestReleaseURL = "latestReleaseURL"
        static let skippedVersion = "skippedVersion"
    }

    @ObservationIgnored private let defaults: UserDefaults
    /// Tokens read from or written to the Keychain this launch, so each server's token
    /// is read at most once (every read can trigger a Keychain access prompt).
    @ObservationIgnored private var tokenCache: [UUID: String] = [:]
    /// Servers whose Keychain read failed; not retried until `reloadToken(for:)`.
    @ObservationIgnored private var failedReads: Set<UUID> = []

    private(set) var servers: [ServerConfig]
    /// The server added by Monitor this Mac, if any: the only one whose mudod the app manages.
    var localServer: ServerConfig? { servers.first(where: \.managedLocal) }
    /// Set when a token save or read failed; nil after a successful save.
    private(set) var keychainError: String?
    var staleMinutes: Int {
        didSet { defaults.set(staleMinutes, forKey: Key.stale) }
    }
    var snoozeMinutes: Int {
        didSet { defaults.set(snoozeMinutes, forKey: Key.snooze) }
    }

    /// Idle sessions idle this long are hidden from the list; 0 never hides them.
    var hideIdleAfterHours: Int {
        didSet { defaults.set(hideIdleAfterHours, forKey: Key.hideIdle) }
    }

    /// One widget per display; off: a single widget that can move between displays.
    var showOnAllDisplays: Bool {
        didSet { defaults.set(showOnAllDisplays, forKey: Key.allDisplays) }
    }

    /// The collapsed widget moves aside when the pointer arrives.
    var dodgeOnHover: Bool {
        didSet { defaults.set(dodgeOnHover, forKey: Key.dodge) }
    }

    /// Reaching the moved widget again within this many ms opens it (200...2000).
    var dodgeWindowMs: Int {
        didSet { defaults.set(dodgeWindowMs, forKey: Key.dodgeWindow) }
    }

    /// Acknowledge a finished session whose place is already in front of a present user.
    var autoAckInView: Bool {
        didSet { defaults.set(autoAckInView, forKey: Key.autoAck) }
    }

    /// Slack workspace ID for opening KiroCrew channels in the Slack app; "" opens them through slack.com.
    var slackTeamID: String {
        didSet { defaults.set(slackTeamID, forKey: Key.slackTeam) }
    }

    /// Also list KiroCrew sessions that have no Slack channel (dashboard, API, background).
    var showKiroCrewSessionsWithoutSlack: Bool {
        didSet { defaults.set(showKiroCrewSessionsWithoutSlack, forKey: Key.showKiroCrew) }
    }

    /// Check GitHub once a day for a newer release (never installs anything).
    var checkForUpdates: Bool {
        didSet { defaults.set(checkForUpdates, forKey: Key.checkUpdates) }
    }

    /// Time of the last successful update check.
    var lastUpdateCheck: Date? {
        didSet { defaults.set(lastUpdateCheck, forKey: Key.lastUpdateCheck) }
    }

    /// Last seen release newer than this app; nil when the latest release is not newer.
    var latestVersion: String? {
        didSet { defaults.set(latestVersion, forKey: Key.latestVersion) }
    }

    var latestReleaseURL: String? {
        didSet { defaults.set(latestReleaseURL, forKey: Key.latestReleaseURL) }
    }

    /// A version the user chose to skip: no notice for it.
    var skippedVersion: String? {
        didSet { defaults.set(skippedVersion, forKey: Key.skippedVersion) }
    }

    /// Show the Accounts tab (cswap) when `cswap` is installed.
    var showAccountsTab: Bool {
        didSet { defaults.set(showAccountsTab, forKey: Key.showAccounts) }
    }

    /// Sort the Accounts tab: active account first, accounts that need a new login last.
    var sortAccountsUsableFirst: Bool {
        didSet { defaults.set(sortAccountsUsableFirst, forKey: Key.sortAccounts) }
    }

    static let defaultIgnoredPaths = ["*/kirocrew-workspace/_bg*", "/tmp/*"]

    /// Glob patterns for session folders to hide, one per entry.
    var ignoredPaths: [String] {
        didSet { defaults.set(ignoredPaths, forKey: Key.ignoredPaths) }
    }

    init(defaults: UserDefaults = .standard) {
        self.defaults = defaults
        servers = defaults.data(forKey: Key.servers)
            .flatMap { try? JSONDecoder().decode([ServerConfig].self, from: $0) } ?? []
        let stale = defaults.integer(forKey: Key.stale)
        staleMinutes = stale > 0 ? stale : 5
        let snooze = defaults.integer(forKey: Key.snooze)
        snoozeMinutes = snooze > 0 ? snooze : 10
        hideIdleAfterHours = IdleFold.clampHours(defaults.object(forKey: Key.hideIdle) as? Int)
        ignoredPaths = defaults.stringArray(forKey: Key.ignoredPaths) ?? Self.defaultIgnoredPaths
        showOnAllDisplays = defaults.object(forKey: Key.allDisplays) as? Bool ?? true
        dodgeOnHover = defaults.object(forKey: Key.dodge) as? Bool ?? true
        dodgeWindowMs = Dodge.clampWindowMs(defaults.object(forKey: Key.dodgeWindow) as? Int)
        autoAckInView = defaults.object(forKey: Key.autoAck) as? Bool ?? true
        slackTeamID = defaults.string(forKey: Key.slackTeam) ?? ""
        showKiroCrewSessionsWithoutSlack = defaults.bool(forKey: Key.showKiroCrew)
        checkForUpdates = defaults.object(forKey: Key.checkUpdates) as? Bool ?? true
        showAccountsTab = defaults.object(forKey: Key.showAccounts) as? Bool ?? true
        sortAccountsUsableFirst = defaults.object(forKey: Key.sortAccounts) as? Bool ?? true
        lastUpdateCheck = defaults.object(forKey: Key.lastUpdateCheck) as? Date
        latestVersion = defaults.string(forKey: Key.latestVersion)
        latestReleaseURL = defaults.string(forKey: Key.latestReleaseURL)
        skippedVersion = defaults.string(forKey: Key.skippedVersion)
    }

    /// The server's token; "" when none is stored; nil when the Keychain read failed.
    /// Served from the in-memory cache; the Keychain is read only on first access.
    func token(for id: UUID) -> String? {
        if let cached = tokenCache[id] { return cached }
        if failedReads.contains(id) { return nil }
        return readToken(for: id)
    }

    /// Like `token(for:)`, but retries a Keychain read that failed earlier
    /// (used when Settings explicitly loads a server).
    func reloadToken(for id: UUID) -> String? {
        if let cached = tokenCache[id] { return cached }
        failedReads.remove(id)
        return readToken(for: id)
    }

    private func readToken(for id: UUID) -> String? {
        let (value, status) = Keychain.read(account: id.uuidString)
        if status == errSecSuccess || status == errSecItemNotFound {
            let token = status == errSecSuccess ? value ?? "" : ""
            tokenCache[id] = token
            return token
        }
        failedReads.insert(id)
        keychainError = "Could not read the token from the Keychain (OSStatus \(status))."
        return nil
    }

    func setToken(_ token: String, for id: UUID) {
        let status = Keychain.write(token, account: id.uuidString)
        if status == errSecSuccess {
            tokenCache[id] = token
            failedReads.remove(id)
            keychainError = nil
        } else {
            keychainError = "Could not save the token in the Keychain (OSStatus \(status))."
        }
    }

    /// `managedLocal`: added by Monitor this Mac. Re-adding a server never clears the flag.
    @discardableResult
    func add(_ draft: ServerDraft, managedLocal: Bool = false) -> ServerConfig {
        if let i = servers.firstIndex(where: { $0.daemonURL == draft.daemonURL }) {
            servers[i].name = draft.name
            if managedLocal { servers[i].managedLocal = true }
            if let cs = draft.codeServerURL { servers[i].codeServerURL = cs }
            setToken(draft.token, for: servers[i].id)
            save()
            return servers[i]
        }
        let config = ServerConfig(id: UUID(), name: draft.name, daemonURL: draft.daemonURL,
                                  codeServerURL: draft.codeServerURL, managedLocal: managedLocal)
        servers.append(config)
        setToken(draft.token, for: config.id)
        save()
        return config
    }

    /// A nil token leaves the stored token untouched.
    func update(_ config: ServerConfig, token: String?) {
        guard let i = servers.firstIndex(where: { $0.id == config.id }) else { return }
        servers[i] = config
        if let token { setToken(token, for: config.id) }
        save()
    }

    func remove(_ id: UUID) {
        servers.removeAll { $0.id == id }
        Keychain.delete(account: id.uuidString)
        tokenCache[id] = nil
        failedReads.remove(id)
        save()
    }

    private func save() {
        if let data = try? JSONEncoder().encode(servers) {
            defaults.set(data, forKey: Key.servers)
        }
    }
}
