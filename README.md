<p align="center">
  <img src="assets/cairn.svg" alt="Cairn" width="72">
</p>

# Cairn

**An immutable foundation for Kubernetes.**

Cairn is an experimental project to build a small, immutable Linux OS focused on Kubernetes. It is an independent learning project, not a copy of an existing platform.

The project is inspired by the appliance-like management model used by systems such as Talos: declarative machine configuration, a small host environment, API-driven management, and controlled lifecycle operations. Cairn is exploring those ideas, but it is not a production distribution or a Talos replacement.

## Project status

This is very early work. The architecture, implementation, and technology choices will change as prototypes answer questions.

## Initial direction

| Area                     | Initial candidate                        | Status    |
| ------------------------ | ---------------------------------------- | --------- |
| OS image                 | Fedora bootc                             | Candidate |
| Init/service manager     | systemd                                  | Candidate |
| Kubernetes distribution  | k0s                                      | Candidate |
| Machine agent            | Go (`cairnd`)                            | Proposed  |
| Management CLI           | Go (`cairnctl`)                          | Proposed  |
| Machine API              | gRPC with mTLS                           | Proposed  |
| First-boot configuration | Ignition/Butane or a simple config drive | Undecided |
| OS image distribution    | OCI registry                             | Candidate |

These are starting hypotheses, not commitments. Test ideas with small experiments and record what is learned instead of building abstractions too early.

## First prototype

The first meaningful milestone is a VM-based proof of concept that can:

1. Boot a Cairn-built Linux image in QEMU.
2. Receive machine-specific configuration without baking it into the image.
3. Start k0s as a managed system service.
4. Run a small machine agent independently of Kubernetes.
5. Report basic machine and Kubernetes status through a local management interface.

Once that works, remote management, multi-node clustering, upgrades, and recovery can follow.

## Repository map

```text
.
├── api/                 # Versioned machine API definitions
├── cmd/
│   ├── cairnctl/        # Management CLI
│   └── cairnd/          # Machine agent
├── config/              # Machine configuration examples and schemas
├── docs/                # Design notes, decisions, and roadmap
├── internal/            # Private implementation packages
├── os/                  # bootc image definition and OS integration
└── tests/               # Integration and VM-based tests
```

Most directories are placeholders for now. Add implementation when a prototype needs it.

## Development principles

- Keep machine management working even when Kubernetes is unavailable.
- Treat the OS image as immutable, and keep machine identity and mutable state outside the image.
- Prefer declarative configuration and reproducible builds.
- Keep the host small, but leave a deliberate path for recovery and debugging.
- Keep secrets out of Git and out of shared OS images.
- Make changes observable and recoverable, especially around networking and OS updates.
- Avoid orchestration frameworks until the machine lifecycle is understood.

## Documentation

- [`docs/roadmap.md`](./docs/roadmap.md): initial exploration milestones.
- [`docs/design-principles.md`](./docs/design-principles.md): principles and current constraints.

## License

No license has been chosen yet. Until one is added, ordinary copyright applies, so public visibility alone does not grant permission to reuse the code. Choose a license before accepting outside contributions or inviting reuse.
