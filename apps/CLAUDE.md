# apps

`client/` (Vite + React, web and desktop frontend), `desktop/src-tauri/` (Tauri 2, needs WebKitGTK on Linux),
`apple/` (Tuist; macOS only). Screens follow `contract/interaction-contract.md` and `design/components.json`;
navigation stays native per platform.

New code: one screen or view per file, in the feature's folder (`apple/App/Sources/Features/<Name>/`,
`client/src/features/<name>/`), not appended to a `*Screens.swift`, `kit.tsx` or `lib.tsx` (`docs/structure.md`).
