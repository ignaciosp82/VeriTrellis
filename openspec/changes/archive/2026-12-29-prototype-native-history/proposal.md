## Why

#247 needs to verify that the locality gains of the short SQLite key survive native compact writes, imports and chronological reads.

## What Changes

Exercise a native short-key prototype in explicitly selected test builds. Measure the same grouped workload with the regular build. Isolate the experiment from production data.

## Impact

No production upgrade, release flag or change to the default storage format.

The review also covers incomplete production import writes and inherited release build tags.
