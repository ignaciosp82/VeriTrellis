## Decisions

- Use the merge request diff base for detached pipelines and the first parent for merged results and merge trains. Fetch the complete Git history so vt can compare the endpoints.
- Use the job token to read the pinned Linux x64 package and original checksum manifest from the project's generic package registry. The job checks the checksum before running vt.
- Keep report files outside the checkout during verification and copy them into the artifact directory afterward. Retain the Markdown summary and HTML and JSON reports when verification fails.
