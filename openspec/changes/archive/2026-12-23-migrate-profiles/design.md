# Design

## Context

Evidence identity includes the profile name, the selector and the declared command. The two forms are interchangeable only while all three stay the same.

## Goals / Non-Goals

Remove repeated declarations and keep every check, name and result. Do not infer selectors with `match_prefix`, combine processes, or convert exit-code profiles to other formats.

## Decisions

- Use named checks, not scopes. A scope would rename each profile to `group:selector` and split its history. For the same reason mapping files never change, and the preview says so.
- Migrate by default only profiles with an identical command. A Go profile with `./cart` runs the same package as `example.org/shop/cart`, but its recorded evidence does not match. `--change-arguments` accepts that.
- Keep anything a group cannot express: custom arguments, other formats, extra settings, and long Go timeouts that would gain a `-timeout` argument.
- Require two profiles with the same settings. A group of one adds lines and no reuse.
- Use the most frequent timeout for the group and write the others on their checks.
- Edit text to keep comments and layout, then compare the parsed configurations. Any unexpected difference stops the plan.
- After writing, load the file again and restore the old bytes if it fails, unless someone else changed it meanwhile.

## Risks / Trade-offs

With `--change-arguments`, the first comparisons after the migration lack base evidence for the changed checks, so a regression gate can stay incomplete. Section comments that follow a migrated profile move with it.
