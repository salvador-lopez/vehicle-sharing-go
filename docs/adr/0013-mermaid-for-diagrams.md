# 0013. Mermaid for diagrams

- Status: Accepted
- Date: 2026-12-22

## Context

The docs used ASCII art for architecture and flow diagrams. They are hard to edit by hand
(aligning boxes and arrows) and don't scale to new diagrams such as TLS handshakes or
certificate chains. We want diagrams that are easy to update manually, readable in a diff,
and rendered where the docs are read (GitHub and GoLand).

Options compared: Mermaid, PlantUML, D2, Structurizr DSL, draw.io and Excalidraw.
PlantUML, D2 and Structurizr need a render step and committed images that can drift from
their source. draw.io and Excalidraw are visual editors whose files produce unreadable diffs.

## Decision

Use **[Mermaid](https://mermaid.js.org/)** code blocks (```` ```mermaid ````) inside the
Markdown files for every diagram: `flowchart` for components and hops, `sequenceDiagram`
for interactions (pipeline, TLS handshakes), and other Mermaid types when they fit.
Directory trees stay as plain text blocks.

## Consequences

- No tooling or generated images: GitHub renders the blocks natively, GoLand renders them
  in the Markdown preview (Settings → Languages & Frameworks → Markdown → enable Mermaid),
  and <https://mermaid.live> can be used as a live editor.
- Diagrams live next to the text they explain and change in the same diff.
- Limited layout control: very large diagrams should be split into several smaller ones.
- Diagrams are validated with `make docs-check`, which renders every Mermaid block with
  the Mermaid CLI (`mmdc`, Docker image) and checks relative links and anchors with
  [lychee](https://github.com/lycheeverse/lychee). Existing tools are used instead of a
  custom checker.
