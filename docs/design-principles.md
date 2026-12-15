# Design principles

These are provisional guardrails for early Cairn experiments.

1. **Appliance over server:** expose a deliberate machine-management surface rather than a general-purpose host workflow.
2. **Immutable by default:** build and deploy OS images; keep machine-specific and workload state in explicit writable locations.
3. **Declarative configuration:** separate reusable image content from per-machine identity and configuration.
4. **Independent recovery path:** machine management must remain available when Kubernetes is broken.
5. **Small interfaces:** implement only the API and CLI operations needed by a real use case.
6. **Observable changes:** upgrades, reboots, and configuration changes need status and useful diagnostics.
7. **Reversible operations:** design update and configuration workflows with failure and recovery in mind.
8. **Learn before abstracting:** prefer a working single-machine prototype over premature fleet orchestration.
