## Decisions
Own the read transaction and keep the last validated template private to its traversal. Only a verified digest matching the project and run manifest can suppress a transfer. Continue joining the definition and checking its stored size. Fall back to the full payload for writes and independent reads. Keep independently mutable visitor results.
