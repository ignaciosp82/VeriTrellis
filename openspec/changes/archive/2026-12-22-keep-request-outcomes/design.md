## Decisions

- **Wait without a limit, but let the person cancel.** The checks already ran, so losing their outcome costs more than waiting. After a cancellation vt tries for 10 more seconds.
- **Keep the lock while a check runs.** It already stops two verifications from mixing. Changing that is outside this fix.
