// Package stategit names where a project keeps its durable state in its repository (ADR 0009). These are the only
// places the product's name is written in Go: `mise run rename` rewrites them with product.json (phase 9).
package stategit

// Folder is the folder of the repository that holds the project's state: memory, schedules, policy, summaries.
const Folder = ".zeus"

// IntegrationBranch is the branch threads start from and open pull requests against, which the coordinator merges
// into by itself. Only a person merges it into the default branch.
const IntegrationBranch = "zeus/integration"
