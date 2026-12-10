## Decisions

- Require an explicit Docker execution policy with network disabled and a
  locally present Linux image pinned by immutable image ID. Bind the Docker
  engine, image, limits and command to the approval digest.
- Transfer a bounded Git archive to the container over stdin. Use no host
  workspace bind mounts, Docker socket mounts, or inherited test environment.
- Apply a read-only root filesystem, bounded temporary writable filesystems,
  resource limits, an unprivileged user, dropped capabilities, and no new
  privileges. Do not pull images or run their entrypoints.
- Remove the named container after cancellation. Reuse structured result
  normalization for the existing runners.
