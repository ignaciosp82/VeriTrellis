## Decisions

- Recognize generated `spec.md` files by `Schema: spectorque-1`. Accept
  configured `*.spectorque.json` files from the public create and discover CLI
  commands when they embed generated specification artifacts.
- Keep original artifact paths and line numbers. Qualify requirement IDs by
  source path and retain their original ID as the fragment.
- Keep document-level acceptance material in a separate group without
  inferring coverage for individual requirements.
- Skip archived artifacts and non-spec roles. Reject analysis-only reports
  because their findings do not carry the full specification text.
- Collapse identical imports of a generated source and its embedded copy.
