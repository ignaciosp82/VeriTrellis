# Design

## Context

Go stops only the process it started, and a bracket in a pattern is a character class.

## Goals / Non-Goals

Fix each case where the input is valid today. A process that leaves its group on purpose is out of scope in local mode, which has no isolation.

## Decisions

- **Process group on Unix, `taskkill /T` on Windows.** Both reach the descendants without a dependency. SIGHUP cancels the run like Ctrl-C, unless `nohup` ignores it.
- **Escape at the output.** One writer around standard output and standard error covers every command. JSON already escapes these characters.
- **Literal match beside the pattern.** A path segment also matches a segment with the same text, so existing patterns keep their matches. `*` and `?` stay forbidden in mappings, where a pattern was never supported.

## Risks / Trade-offs

A mapping such as `src/[ab].go`, written as a pattern, was an error and is now a literal path that matches no file.
