## Decisions

Keep one read transaction and use existing requirement and criterion indexes. Preserve full detail reads for traceability. Check automated summaries even when they are absent from history output. Keep chronological ordering and previous results independent of SQLite traversal order. Use the #214 fixture to compare cold and warm reads against v0.12.0 on identical databases.
