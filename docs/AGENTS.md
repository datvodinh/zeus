# docs

The repo's documentation. Start at `README.md` here: it maps every folder. `product/` and `engineering/` describe the
system as it is on `main`; `projects/` is work in flight; `audits/`, `research/` and `releases/` are point in time.

```sh
mise run docs            # links, headings, text GitHub would drop
mise run docs:diagrams   # the same, plus parse every Mermaid block (needs Chrome)
```

`docs:diagrams` needs `PUPPETEER_EXECUTABLE_PATH` set to an installed Chrome.

- `product/` and `engineering/` are always current: a change fixes, in the same pull request, every page it makes
  wrong (the page that describes it, `engineering/gaps.md` when it opens or closes a gap, the layout in
  `engineering/structure.md` when it adds or removes a package), and so does every README and AGENTS.md.
- `audits/` and `projects/finished/` are frozen: the pre-commit hook refuses an edit. A correction is a new dated audit.
- Diagrams are Mermaid. No pictures, screenshots or exported diagrams; `readme/` holds the root README's only media.
