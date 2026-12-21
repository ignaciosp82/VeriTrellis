## Context

`newImpactReach` ran one breadth-first search per changed file over reverse dependencies and stored `previous` and `distance` arrays covering every module. `resolve` reads them to find, for each anchor, the shortest chain from any changed file, breaking ties by text.

## Decisions

- **Share by seed set.** A traversal depends only on the sorted modules containing the file, so files with the same seeds get the same traversal. Explanations still start with each file's own path because `resolve` builds them per file.
- **Compact results.** After each search, the reached modules are copied into sorted slices with their predecessor and distance, and the working arrays are reset only at those modules. Lookups use binary search. The search order is unchanged, so predecessors and distances are identical.
- **Not done.** Computing explanations per anchor without keeping traversals would bound memory to the graph size in every case, but needs the callers to collect anchors up front. Files in many distinct modules that each reach most of the graph still keep one compact traversal each.

## Measurements

`BenchmarkImpactReach`: 20,000 modules in 100 layers with cycles, 5,000 changed files, bytes allocated per run (Linux container, 4 vCPU).

| Changed files | Before | After |
| --- | --- | --- |
| All in one module | 1.57 GB | 49 MB |
| Overlapping modules | 1.35 GB | 0.86 GB |
| Distinct modules | 1.10 GB | 0.46 GB |

Each run takes about 22 s before and after. Almost all of it is matching every file against 20,000 wildcard module paths in `impactIndex.containing`, which this change does not touch.
