# MAP: cammap-share

The whole-system relational diagram for this project lives in
docs/relational-map/ as readable markdown:

- inventory.md — every node and wire in one document
- nodes.md — the nodes: modules, doors, and stores, each marked
  LIVE, PLANNED, or ABSENT with its source file
- wires.md — the wires: how the nodes connect, traced both ways

The diagram is built from the code. When a change moves a node or a
wire, the diagram is refreshed in the same commit (see
docs/RULES.md).
