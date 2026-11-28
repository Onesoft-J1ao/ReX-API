# Pricing Workflow

This workflow captures provider pricing with the authenticated account, derives group-specific customer prices, creates a reviewable plan, then applies only pricing options. It never edits `GroupRatio` or `group_ratio_setting.group_ratio`.

## Inputs

Create a mapping file from [`scripts/pricing-workflow.example.json`](../scripts/pricing-workflow.example.json). For every local group, set:

- `local_group`: exact local group name.
- `upstream_group`: exact supplier group name.
- `gross_margin`: target gross margin as a fraction of sell price (`0.20` means 20% margin, not a 20% markup).
- `upstream_ratio`: optional explicit account-specific ratio. Prefer the authenticated `/api/user/groups` result; use this override only after confirming the actual account rate.
- `models`: optional allowlist. Without it, the plan uses only models served by both the selected upstream group and existing local group.

Upstream and local money fields are treated as the same unit. The workflow performs no currency conversion.

## Commands

PowerShell example:

```powershell
$env:UPSTREAM_API_KEY = '<supplier key>'
$env:REX_TOKEN = '<admin API token>'

python scripts/pricing_workflow.py fetch-upstream `
  --base-url 'https://<upstream-host>' --out work/upstream-pricing.json
python scripts/pricing_workflow.py fetch-local --out work/local-pricing.json
python scripts/pricing_workflow.py plan `
  --upstream work/upstream-pricing.json `
  --local work/local-pricing.json `
  --mapping work/pricing-mapping.json `
  --out work/pricing-plan.json --report
```

Review `blocked`, each model's source group/rate, local group rate, margin, scale factor, and calculated price fields. Plan generation is read-only. Only after review:

```powershell
python scripts/pricing_workflow.py apply --plan work/pricing-plan.json --yes
python scripts/check_unpriced_models.py
```

`apply` re-reads the local options and catalog and refuses stale plans. It writes only changed pricing options, stores a local before/after backup under `work/pricing-backups/`, and verifies options by readback. If an option write or readback fails, it attempts to restore every option already written. To restore a successful apply, use the emitted backup path:

```powershell
python scripts/pricing_workflow.py rollback --backup work/pricing-backups/pricing-backup-<timestamp>.json --yes
```

A plan with blocked items is not applied unless `--allow-partial` is explicitly supplied. Credentials are read only from environment variables and are never saved in snapshot/plan/backup files.

## Pricing Math

Let `u` be the authenticated supplier's group ratio, `g` the local runtime group ratio, `m` the target gross margin, and `r` the upstream model ratio. For token models:

```text
local group_model_ratio = r * u / (g * (1 - m))
local displayed input price per 1M = 2 * local group_model_ratio * g
```

Completion and cache-read ratios are relative rates; they are copied into the group's `group_model_completion_ratio` and `group_model_cache_ratio`. For per-request models, the group price is scaled by `u / (g * (1 - m))` and stored in `group_model_price`.

The planner reads the personalized group rate from authenticated `/api/user/groups`. It does not treat an anonymous/public catalog multiplier as acquisition cost. If the authenticated endpoint does not expose a group rate, the plan blocks unless an explicit, reviewed `upstream_ratio` is supplied in the mapping.

## Time and Context Tiers

An upstream `billing_expr` takes precedence over a top-level ratio, including when the latter is the `37.5` unpriced sentinel. The planner scales recognized price coefficients (`p`, `c`, cache/image/audio terms, supported `u()` terms, and `fixed()` amounts) while preserving conditions, tier labels, context thresholds, time predicates, and request-rule suffixes. It does not flatten peak/off-peak or short/long-context branches into one sampled price.

The server stores billing expressions at the model level, not per group. Therefore the planner blocks automatic expression writes when:

- one model's active local groups are not all represented in the mapping;
- those groups require different scale factors/expressions;
- an existing model-global expression would be replaced;
- a priced literal cannot be safely scaled.

Those cases need a reviewed pricing decision or a code-level group-expression capability; do not force them into a single ratio. Expressions with task/provider-specific usage schemas also require checking that the destination supports the same usage fields.

## Guardrails

- `GroupRatio` is display configuration; `group_ratio_setting.group_ratio` is runtime truth. If they disagree, planning blocks rather than correcting either one.
- A group-level `group_model_ratio` is not sufficient alone: the relay still needs a valid global `ModelRatio` baseline. The planner sets a baseline only when every active group for that model is covered by the plan or already has an override; otherwise it blocks.
- A `37.5` ratio without a priced expression is treated as a sentinel and never copied as a price.
- The planner does not add channels, abilities, models, visible groups, or health mirrors. It only prices the current local/upstream model intersection.
- Run the unpriced-model check after apply. Also smoke one low-cost request for each newly priced billing kind; a catalog readback does not prove settlement behavior.

Offline tests:

```powershell
python -m py_compile scripts/pricing_workflow.py scripts/test_pricing_workflow.py
python scripts/test_pricing_workflow.py -v
```
