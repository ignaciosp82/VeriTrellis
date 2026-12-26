## Decisions

Use complete specifications with explicit IDs. Include heading variants in the same fixture as a second criterion. Malformed variants must survive parsing so that preview can display a conflict. After a rejected apply, compare the stored IDs, counts and states, then reimport the original and require an unchanged plan.

## Risks

A broad count can hide reassigned criteria. Check IDs under each requirement. Keep these tests independent of the upstream CLI and of evidence generation.
