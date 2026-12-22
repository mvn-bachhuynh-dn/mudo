import Foundation

/// How a click on a session row is turned into focus (spec 5.2).
public enum FocusPlan: Equatable, Sendable {
    case chrome(codeServer: URL, cwd: String, project: String)
    case local(TerminalInfo?, cwd: String, project: String)
    case ssh(TerminalInfo, cwd: String, project: String)
    /// `team`: the session's own workspace ID, if KiroCrew passed one; `thread`: the bot's thread.
    case slack(channel: String, team: String?, thread: String?)
    /// A KiroCrew session without a Slack channel (dashboard, API, background): nothing to focus.
    case kirocrew
    case none

    /// First match wins: Slack channel, KiroCrew without one, local server, code-server terminal, SSH, code-server fallback, nothing.
    public static func plan(server: ServerConfig, session: Session) -> FocusPlan {
        let terminal = session.terminal?.validated()
        let cwd = session.cwd, project = session.project
        if let ch = terminal?.slackChannel { 
            return .slack(channel: ch, team: terminal?.slackTeam, thread: terminal?.slackThread)
        }
        if terminal?.isKiroCrewWithoutSlack == true { return .kirocrew }
        if server.isLocal { return .local(terminal, cwd: cwd, project: project) }
        if terminal?.codeServer == true, let cs = server.codeServerURL {
            return .chrome(codeServer: cs, cwd: cwd, project: project)
        }
        if let terminal, (terminal.sshClientPort ?? 0) > 0 {
            return .ssh(terminal, cwd: cwd, project: project)
        }
        if let cs = server.codeServerURL { return .chrome(codeServer: cs, cwd: cwd, project: project) }
        return .none
    }
}
