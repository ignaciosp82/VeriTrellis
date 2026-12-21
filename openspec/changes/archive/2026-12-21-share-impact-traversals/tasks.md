## 1. Traversal
- [x] 1.1 Share one traversal among files in the same modules
- [x] 1.2 Keep only reached modules per traversal and reuse one working pair

## 2. Validation
- [x] 2.1 `TestSharedImpactReach`: every predecessor and distance equals the previous per-file traversal on a graph with cycles, overlapping modules and files outside the graph; files in the same modules share a traversal
- [x] 2.2 `TestImpactGraphTraversal` and `TestIndirectImpact` unchanged
- [x] 2.3 `BenchmarkImpactReach` for one module, overlapping modules and distinct modules
- [x] 2.4 Map REG-003-08 and add its profile
- [x] 2.5 Merge the delta into openspec/specs and archive the change
