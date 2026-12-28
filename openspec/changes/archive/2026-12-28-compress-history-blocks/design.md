## Context

Selection already uses a project and run key. Joining multiple runs into a block would force unnecessary decoding, complicate recovery and risk deduplicating retries.

## Goals / Non-Goals

Reduce large fact payloads and statement count inside a single publication. Do not combine independent transactions, rewrite existing rows or store extra sensitive diagnostics.

## Decisions

Keep one indexed fact per block and header accounting in decoded bytes. Use an explicit format tag and declared length, verify stored bytes before decoding and bound both input and output. Compare the standard library codec with Zstandard. Leave definitions byte-comparable. Batch only unconditional inserts and require exact write counts so conflicts or short writes abort the group.

## Risks / Trade-offs

Compression costs CPU and may expand small rows. Skip small inputs and keep the original when smaller. Schema 15 protects databases against older writers that cannot interpret the new blocks. Back up before upgrading.

## Codec experiment

Linux amd64, synthetic grouped process facts, Go 1.27.5 zlib BestSpeed and libzstd 1.5.7 level 1. Values include six bytes for a compressed frame. The first row skips compression in production. For the experiment Zstandard was forced even there.

| Checks | JSON bytes | Production bytes | Zstandard bytes |
| ---: | ---: | ---: | ---: |
| 1 | 246 | 246 | 199 |
| 4 | 801 | 442 | 442 |
| 128 | 23887 | 9608 | 9023 |

Zstandard saved an additional 585 bytes at 128 checks. Use Go's standard library for portable offline binaries and keep the format tag for future evaluation. These single-block results do not predict database size or end-to-end performance. #157 covers larger workflows.

Run `go test ./internal/project -run '^$' -bench '^BenchmarkHistoryBlock$' -benchmem` to measure production encoding and decoding. The following size benchmark reproduces the same Go JSON fixture and compares Zstandard with Python 3 and the system libzstd on Linux. It requires no application dependency. It checks each decoded block. Codec throughput across bindings was excluded because calling C from Python and concurrent CI jobs distort timings.

```python
import ctypes as c
import hashlib
import json

zstd = c.CDLL("libzstd.so")
zstd.ZSTD_compress.restype = c.c_size_t
zstd.ZSTD_decompress.restype = c.c_size_t

def digest(kind, index):
    parts = ("project", "run", kind, str(index))
    framed = b"".join(len(p).to_bytes(8, "big") + p.encode() for p in parts)
    return hashlib.sha256(framed).hexdigest()

for count in (1, 4, 128):
    checks = [
        dict(CriterionVersion=digest("criterion", i),
             MappingVersion=digest("mapping", i), CaseID=str(i))
        for i in range(count)
    ]
    process = dict(RunID="run", Checks=checks, Duration=1000000000, ExitCode=1)
    raw = json.dumps(process, separators=(",", ":")).encode()
    dst = c.create_string_buffer(2 * len(raw) + 200)
    out = c.create_string_buffer(len(raw))
    size = zstd.ZSTD_compress(dst, c.c_size_t(len(dst)), raw, c.c_size_t(len(raw)), 1)
    assert size <= len(dst)
    assert zstd.ZSTD_decompress(out, c.c_size_t(len(out)), dst, c.c_size_t(size)) == len(raw)
    assert out.raw == raw
    print(count, len(raw), size + 6)
```
