## Decisions

OpenSpec 2.4.2 reads headings at column one and treats CR, CRLF and LF alike. Keep the shared Markdown scanner bounded. Preserve the source text of indented examples. Filter empty named scenarios after flushing the document, before deciding whether an unlabelled section is just notes. Keep unnamed labels for conflict reporting. Legacy fragments without a Purpose section retain their heading-only checks.

## Risks

Changing criterion membership affects coverage. Check an existing import again and compare it with the reference parser before approving a release.
