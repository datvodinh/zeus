# project

Go module `example.com/app/project`: the project side (threads, chat, inbox, schedules, memory, files, ...). The broker
runs it, and so does the daemon of a computer that hosts a project. It imports only `shared`: what it needs from the
control side is an interface in `shared/seam`. `mise run //project:check`.

New code: a feature is its own package with its own `Service` type; `schedules` is the model, and `side` builds them
all. A feature never imports another feature. No package that holds only `doc.go`.
