# Instruction Standards

## Progressive disclosure

Organize development instructions in layers. Keep `AGENTS.md` concise: it provides the key project-specific rules and points to the relevant detailed guidance. Put the details in the corresponding standards documents:

- Keep key coding rules in `AGENTS.md` and detailed coding guidance in `docs/coding-standards.md`.
- Keep key testing rules in `AGENTS.md` and detailed testing guidance in `docs/testing-standards.md`.

The detailed guidance expands the corresponding key rules; it must not introduce a separate or conflicting set of rules. Keep aspect names and scope aligned between `AGENTS.md` and the corresponding standards document.

## Decomposition into aspects

Choose aspects that represent recurring, concrete areas of development and group related rules that guide decisions within that area.

- Use an aspect when it has a cohesive set of project-specific rules that are useful across tasks.
- Name aspects after the development area they describe, not after individual rule types.
- Avoid aspects that are too broad, overlap substantially, or cover only one-off details.
- Distribute cross-cutting rules, such as naming, visibility, and file organization, among the relevant aspects instead of making them standalone aspects.
- Keep coding and testing aspects in their respective standards documents.

## Project-specific guidance

- Document project-specific rules; omit obvious, widely accepted industry practices.
