## Decisions

- **The cap protects the person's queue.** A suggestion is stored and decided in the same command, so it never adds to that queue.
- **Clean when storing.** Every output reads the stored text, so one place covers text, Markdown and HTML.
- **No Python parser.** The inventory must work without Python, so a small line reader tracks scopes, strings and brackets. It does not evaluate decorators, `__test__` or custom pytest naming options.
