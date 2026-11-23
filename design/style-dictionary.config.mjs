// One source (design/tokens.json), two platforms: CSS variables for React, Swift constants for SwiftUI.
// Run from tools/: `pnpm --filter tools gen:tokens`.
export default {
  source: ["../design/tokens.json"],
  platforms: {
    css: {
      transformGroup: "css",
      buildPath: "../packages/tokens/",
      files: [{ destination: "tokens.css", format: "css/variables" }],
    },
    swift: {
      transformGroup: "ios-swift",
      buildPath: "../apps/apple/Shared/Sources/Tokens/",
      files: [{ destination: "Tokens.swift", format: "ios-swift/enum.swift", options: { className: "Tokens" } }],
    },
  },
};
