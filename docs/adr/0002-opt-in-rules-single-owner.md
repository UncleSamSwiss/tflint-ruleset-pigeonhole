# Rules are opt-in, and every block has exactly one owning rule

All `pigeonhole_*` rules are disabled unless enabled in `.tflint.hcl`: file placement is a team convention, and enabling the plugin must not impose the pluralized-resource convention on anyone. Every block is checked by at most one rule, so contradictory configs never produce duplicate or conflicting issues: `pigeonhole_manifest_file` (when enabled) owns `kubernetes_manifest`/`kubectl_manifest`, `pigeonhole_resource_file` (when enabled) owns the block kinds in its `blocks`, and `pigeonhole_block_file` checks only what is left. The ruleset's `ApplyConfig` records which rules are enabled; the kinds and types they own are worked out when a rule runs, because `pigeonhole_resource_file`'s `blocks` can only be read through the runner that `Check` gets, and `ApplyConfig` has none.

## Considered Options

- **Enabled by default** (the usual TFLint plugin behaviour): rejected, see above.
- **Both rules report overlaps**, or **overlap is a config error**: rejected as noisy or needlessly strict.
