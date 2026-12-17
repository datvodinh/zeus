// One source (design/tokens.json), two platforms: CSS variables for React, SwiftUI values for the Apple app.
// Run from tools/: `pnpm --filter tools gen:tokens`.
export default {
  hooks: {
    transforms: {
      "size/swift/px": {
        type: "value",
        filter: (t) => (t.$type ?? t.type) === "dimension",
        transform: (t) => `CGFloat(${parseFloat(t.$value ?? t.value)})`,
      },
      "time/swift/seconds": {
        type: "value",
        filter: (t) => (t.$type ?? t.type) === "duration",
        transform: (t) => `Double(${parseFloat(t.$value ?? t.value) / 1000})`,
      },
    },
  },
  source: ["../design/tokens.json"],
  platforms: {
    css: {
      transformGroup: "css",
      buildPath: "../apps/pwa/packages/tokens/",
      files: [{ destination: "tokens.gen.css", format: "css/variables" }],
    },
    swift: {
      transforms: ["attribute/cti", "name/camel", "color/ColorSwiftUI", "size/swift/px", "time/swift/seconds"],
      buildPath: "../apps/apple/Shared/Sources/Tokens/",
      files: [
        {
          destination: "Tokens.gen.swift",
          format: "ios-swift/enum.swift",
          options: { className: "Tokens", import: ["SwiftUI"] },
        },
      ],
    },
  },
};
