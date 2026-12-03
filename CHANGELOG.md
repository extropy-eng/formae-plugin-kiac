# Change Log

All notable changes to this formae plugin are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Install with `sudo formae plugin install kiac` on the host that runs the formae agent.

<!-- git-cliff: end of header -->

## [0.2.0](https://github.com/extropy-eng/formae-plugin-kiac/compare/v0.1.1..v0.2.0) – *2026-12-03*

### Added

- Add private registry CAs, nested virtualization, and custom K3s control-plane and worker
  arguments as create-only Cluster inputs.

### Changed

- Declare Cluster parent relationships for GPU compatibility, images, verification, and resume so
  supporting operations run after their parent cluster.

### Bugs Fixed

- Return schema-correct Resume status properties and keep concurrent Resume operations distinct by
  nonce.
- Bound recovered Status operations with the plugin startup deadline when process and cluster
  timestamps are unavailable.
- Reject contradictory composite IDs and preserve known native IDs when Create fails.
- Return `NotFound` for GPU compatibility, images, and resume declarations whose parent cluster no
  longer exists.
- Record a successful delete for provider no-op deletes instead of returning `NoOp`, which makes
  formae panic before it can remove the resource record.

### Documentation

- Align the design contract with lifecycle behaviour, schema inputs, error mapping, and the current
  test inventory. Record KIAC's capability boundary and why real conformance stays Cluster-only:
  the other five resource types cannot satisfy the harness's out-of-band-delete phase with KIAC's
  supported commands.

## [0.1.1](https://github.com/extropy-eng/formae-plugin-kiac/compare/v0.1.0..v0.1.1) – *2026-12-02*

### Fixed

- Publish the Pkl schema from `hub.platform.engineering` so consumers no longer resolve `localhost`.

## [0.1.0](https://github.com/extropy-eng/formae-plugin-kiac/releases/tag/v0.1.0) – *2026-12-01*

### Added

- Initial release of the kiac plugin as a standalone package built on the formae Plugin SDK.
