## Decisions

- **Word overlap, not a model.** The provider weighs shared words by rarity in the inventory, with names above sources. It is reproducible, explains itself and needs no download or consent. On the 219 mapped criteria of this repository it lists a correct test first for 56% and among the first three for 65%.
- **No silent low matches.** A candidate needs a word in its name, two shared words and a score of 12.
- **Criterion IDs win.** A test that contains the ID of the criterion scores 100.
- **Remote providers are out.** Any other provider is blocked instead of ignored, so a typo or a future value never sends data or changes the ranking silently.
- **Reuse.** Inventory, YAML edit, claim and audit come from the mapping proposals of MCP-007. The decision is stored only once a person makes it.
- **Dismissals follow the text.** They are bound to a fingerprint of the requirement title and the criterion, so a changed criterion is reviewed again.

## Risks

- Tests and criteria in different languages share few words and get no suggestion.
- JUnit tests are known only through their profiles.
