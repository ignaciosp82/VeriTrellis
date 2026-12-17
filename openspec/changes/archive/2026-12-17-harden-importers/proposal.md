## Why

A pre-release review found importers that silently returned nothing or invented criteria. Current Spec Kitty missions imported no requirements. A UTF-8 byte order mark disabled Spec Kit, ZeeSpec and BMAD recognition. Grouped Spec Kit outcomes blocked the import and SpecTorque subsections became criteria.

## What Changes

Strip the byte order mark for every Markdown importer. Read current Spec Kitty missions. Keep grouped Spec Kit outcomes under one requirement and ignore SpecTorque subheadings and tables as criteria.

## Capabilities

### Modified Capabilities

- requirements-import: current Spec Kitty layout, byte order marks and grouped subsections.

## Impact

Markdown importers, the Spec Kitty example, architecture documentation and self-verification mappings.
