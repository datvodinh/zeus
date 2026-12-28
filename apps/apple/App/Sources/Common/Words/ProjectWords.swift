import AppRules
import ClientKit
import Components
import Mochi

extension Project {
    var look: Look { Look(id: id, avatar: avatar) }

    var asks: Bool { openQuestions > 0 || needsYou > 0 }

    var needsRepository: Bool { repository.isEmpty && lostWith.isEmpty }

    var mood: Mood? {
        if archived { return nil }
        if asks { return .ask }
        return activeThreads > 0 ? .work : nil
    }

    var lastAt: Int64 { hasLastMessage && lastMessage.atMs > 0 ? lastMessage.atMs : createdMs }

    var lastWords: String {
        let words = hasLastMessage ? Preview.words(lastMessage.text) : ""
        guard !words.isEmpty else { return repository }
        switch lastMessage.from {
        case "user": return "You: \(words)"
        case "thread" where !lastMessage.threadTitle.isEmpty: return "\(lastMessage.threadTitle): \(words)"
        default: return words
        }
    }
}

extension AppModel {
    func name(of project: String) -> String { self.project(project)?.name ?? archived.first { $0.id == project }?.name ?? "The project" }

    func look(_ project: String) -> Look {
        self.project(project)?.look ?? archived.first { $0.id == project }?.look ?? Look(id: project, avatar: "")
    }
}
