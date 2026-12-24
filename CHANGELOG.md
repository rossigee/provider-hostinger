# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.9] - 2026-12-25

### Fixed
- Instance connector returns an error when `providerConfigRef` is missing instead of panicking on a nil dereference.
- Webhook TLS cert dir is taken from `WEBHOOK_TLS_CERT_DIR`.
- Removed the committed 66MB `provider` binary from git and ignored `/provider`.
- README no longer claims Backup, FirewallRule, and SSHKey controllers; those CRDs exist but are not implemented.
- Runtime image no longer copies a leftover `package.yaml`. Package metadata is `package/crossplane.yaml`.
- Provider package requires Crossplane `>=v2.5.0`.

### Changed
- Built with Go 1.27.5.
- Go module dependencies updated (`golang.org/x/net` v0.65.0). Removed the stale `golang.org/x/net v0.46.0 => v0.33.0` replace. `k8s.io/kube-openapi` remains pinned to the last `structured-merge-diff/v6`-compatible commit. `crossplane-runtime/v2` stays on the rossigee fork `v2.5.0-dev-5`.
