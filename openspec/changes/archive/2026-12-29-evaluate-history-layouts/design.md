## Decisions

Use schema 16 scratch databases and the existing deterministic generator. Keep identities, lookup order, uniqueness and foreign keys. Compare the same CLI on identical logical records, rotating the order of reads. Separate writer resource peaks by process. Evaluate whether read savings justify costs before proposing a production format.
