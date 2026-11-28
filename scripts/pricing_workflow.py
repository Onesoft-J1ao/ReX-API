#!/usr/bin/env python3
"""Read-first, group-aware upstream pricing planner and writer.

Only ``apply`` and ``rollback`` write. Credentials come from env vars and are
never included in snapshots, plans, or backups.
"""
from __future__ import annotations

import argparse
import copy
import hashlib
import json
import math
import os
import re
import sys
import urllib.error
import urllib.request
from datetime import datetime, timezone
from decimal import Decimal, ROUND_CEILING
from pathlib import Path
from typing import Any

DEFAULT_REX_URL = "https://ai.j1ao.vip"
TIMEOUT = 45
SENTINEL_RATIO = 37.5
OPTION_KEYS = (
    "group_ratio_setting.group_ratio", "GroupRatio", "ModelRatio", "ModelPrice",
    "CompletionRatio", "CacheRatio", "CreateCacheRatio",
    "billing_setting.billing_mode", "billing_setting.billing_expr",
    "billing_setting.group_pricing_source", "billing_setting.group_model_ratio",
    "billing_setting.group_model_completion_ratio", "billing_setting.group_model_cache_ratio",
    "billing_setting.group_model_price",
)
WRITE_KEYS = frozenset(OPTION_KEYS) - {"group_ratio_setting.group_ratio", "GroupRatio"}
NUMBER = r"(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?"
PRICE_VARS = ("img_cr", "cc1h", "img_o", "image_count", "request_count", "seconds", "req", "p", "c", "cr", "cc", "img", "ai", "ao")
VAR_TERM = re.compile(r"(?P<prefix>\b(?:" + "|".join(PRICE_VARS) + r")\s*\*\s*)(?P<number>" + NUMBER + r")")
USAGE_TERM = re.compile(r"(?P<prefix>\bu\(\s*\"[^\"]+\"\s*\)\s*\*\s*)(?P<number>" + NUMBER + r")")
FIXED_TERM = re.compile(r"(?P<prefix>\bfixed\(\s*)(?P<number>" + NUMBER + r")(?P<suffix>\s*\))")
BARE_TIER_AMOUNT = re.compile(r"\btier\(\s*\"(?:[^\"\\]|\\.)*\"\s*,\s*" + NUMBER + r"\s*(?:\+|,)")


class WorkflowError(RuntimeError):
    pass


def now_iso() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


def canonical_json(value: Any) -> str:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def sha256_json(value: Any) -> str:
    return hashlib.sha256(canonical_json(value).encode("utf-8")).hexdigest()


def read_token(env_name: str) -> str:
    value = os.environ.get(env_name, "").strip()
    if not value:
        raise WorkflowError(f"required credential environment variable is empty: {env_name}")
    return value


def request_json(url: str, *, token: str | None = None, method: str = "GET", body: Any = None) -> dict:
    headers = {"Accept": "application/json", "User-Agent": "ReX-Pricing-Workflow/1.0"}
    data = None
    if body is not None:
        data = json.dumps(body, ensure_ascii=False).encode("utf-8")
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=TIMEOUT) as response:
            raw = response.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode("utf-8", errors="replace")[:300]
        raise WorkflowError(f"HTTP {exc.code} from {url}: {detail}") from exc
    except urllib.error.URLError as exc:
        raise WorkflowError(f"cannot reach {url}: {exc.reason}") from exc
    try:
        result = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise WorkflowError(f"non-JSON response from {url}: {raw[:200]}") from exc
    if isinstance(result, dict) and result.get("success") is False:
        raise WorkflowError(f"API rejected {url}: {str(result.get('message', result))[:300]}")
    return result


def unwrap_data(payload: dict) -> Any:
    return payload.get("data", payload)


def parse_option_values(payload: dict) -> dict[str, Any]:
    data = unwrap_data(payload)
    if not isinstance(data, dict):
        raise WorkflowError("options endpoint did not return an object")
    result = {}
    for key in OPTION_KEYS:
        raw = data.get(key)
        if raw is None:
            if key in ("group_ratio_setting.group_ratio", "GroupRatio"):
                raise WorkflowError(f"options endpoint omitted required key {key}")
            result[key] = {}
            continue
        if isinstance(raw, str):
            try:
                raw = json.loads(raw)
            except json.JSONDecodeError as exc:
                raise WorkflowError(f"option {key} is not valid JSON") from exc
        if not isinstance(raw, dict):
            raise WorkflowError(f"option {key} must be a JSON object")
        result[key] = raw
    return result


def group_ratio_map(payload: dict) -> dict[str, float]:
    """Read personalized ratios only; public catalog multipliers are not costs."""
    data = unwrap_data(payload)
    candidates = [data.get(k) for k in ("group_ratio", "group_ratios", "groups")] if isinstance(data, dict) else [data]
    if isinstance(data, dict) and not any(candidate is not None for candidate in candidates):
        candidates.append(data)
    for candidate in candidates:
        found = {}
        if isinstance(candidate, dict):
            for name, item in candidate.items():
                ratio = item.get("ratio") if isinstance(item, dict) else item
                if isinstance(ratio, (int, float)) and math.isfinite(float(ratio)):
                    found[str(name)] = float(ratio)
        elif isinstance(candidate, list):
            for item in candidate:
                if not isinstance(item, dict):
                    continue
                name = item.get("group") or item.get("name") or item.get("group_name")
                ratio = item.get("ratio")
                if ratio is None:
                    ratio = item.get("group_ratio")
                if ratio is None:
                    ratio = item.get("user_ratio")
                if name and isinstance(ratio, (int, float)) and math.isfinite(float(ratio)):
                    found[str(name)] = float(ratio)
        if found:
            return found
    raise WorkflowError("no authenticated upstream group ratios; set upstream_ratio explicitly after checking your account")


def write_json(path: str, value: Any, *, private: bool = False) -> None:
    target = Path(path)
    target.parent.mkdir(parents=True, exist_ok=True)
    temporary = target.with_suffix(target.suffix + ".tmp")
    temporary.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    os.replace(temporary, target)
    if private and os.name != "nt":
        target.chmod(0o600)


def read_json(path: str) -> Any:
    try:
        return json.loads(Path(path).read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise WorkflowError(f"cannot read JSON file {path}: {exc}") from exc


def fetch_upstream(args: argparse.Namespace) -> int:
    base = args.base_url.rstrip("/")
    token = read_token(args.key_env)
    pricing = request_json(base + "/api/pricing", token=token)
    groups = request_json(base + "/api/user/groups", token=token)
    rows = unwrap_data(pricing)
    if isinstance(rows, dict):
        rows = rows.get("data", [])
    if not isinstance(rows, list):
        raise WorkflowError("upstream /api/pricing data is not a list")
    snapshot = {
        "kind": "upstream-pricing-snapshot-v1", "captured_at": now_iso(),
        "base_url": base, "authenticated_group_ratios": group_ratio_map(groups), "pricing": pricing,
    }
    write_json(args.out, snapshot, private=True)
    print(json.dumps({"saved": args.out, "models": len(rows), "groups": len(snapshot["authenticated_group_ratios"])}, ensure_ascii=False))
    return 0


def fetch_local(args: argparse.Namespace) -> int:
    base = args.base_url.rstrip("/")
    token = read_token(args.token_env)
    pricing = request_json(base + "/api/pricing")
    options = request_json(base + "/api/option/", token=token)
    data = unwrap_data(pricing)
    if not isinstance(data, dict) or not isinstance(data.get("data"), list):
        raise WorkflowError("local /api/pricing response has an unexpected shape")
    snapshot = {
        "kind": "local-pricing-snapshot-v1", "captured_at": now_iso(), "base_url": base,
        "pricing": pricing, "options": parse_option_values(options),
    }
    write_json(args.out, snapshot, private=True)
    print(json.dumps({"saved": args.out, "models": len(data["data"]), "options": len(snapshot["options"])}, ensure_ascii=False))
    return 0


def round_up(value: float | Decimal, places: int = 8) -> float:
    quantum = Decimal(1).scaleb(-places)
    decimal_value = value if isinstance(value, Decimal) else Decimal(str(value))
    return float(decimal_value.quantize(quantum, rounding=ROUND_CEILING))


def scale_expression(expression: str, factor: float) -> str:
    """Scale price terms; preserve time/context predicates and tier boundaries."""
    if not math.isfinite(factor) or factor <= 0:
        raise WorkflowError("expression scale factor must be positive and finite")
    base, separator, request_rules = expression.partition("|||")
    recognized = []
    for pattern in (VAR_TERM, USAGE_TERM, FIXED_TERM):
        recognized.extend(match.span("number") for match in pattern.finditer(base))
    for literal in re.finditer(NUMBER, base):
        if any(start <= literal.start() and literal.end() <= end for start, end in recognized):
            continue
        quoted = False
        escaped = False
        for char in base[:literal.start()]:
            if char == '"' and not escaped:
                quoted = not quoted
            escaped = ord(char) == 92 and not escaped
            if ord(char) != 92:
                escaped = False
        if quoted:
            continue
        before = base[:literal.start()].rstrip()
        if before.endswith(("<", ">", "=", "!", "/", "*")):
            continue
        raise WorkflowError("unscaled numeric literal requires manual review")
    if re.search(r"\btier\(\s*\"(?:[^\"\\]|\\.)*\"\s*,\s*" + NUMBER + r"\s*(?:\+|,)", base):
        raise WorkflowError("bare amount inside tier requires manual review")
    count = 0

    def scaled(number: str) -> str:
        nonlocal count
        count += 1
        value = round_up(Decimal(number) * Decimal(str(factor)))
        return f"{value:.8f}".rstrip("0").rstrip(".")

    def replace_term(match: re.Match[str]) -> str:
        return match.group("prefix") + scaled(match.group("number"))

    result = VAR_TERM.sub(replace_term, base)
    result = USAGE_TERM.sub(replace_term, result)
    result = FIXED_TERM.sub(lambda m: m.group("prefix") + scaled(m.group("number")) + m.group("suffix"), result)
    if count == 0:
        raise WorkflowError("expression has no recognized price terms")
    return result + (separator + request_rules if separator else "")


def option_map(options: dict, key: str) -> dict:
    value = options.get(key, {})
    return value if isinstance(value, dict) else {}


def get_rows(snapshot: dict) -> dict[str, dict]:
    data = unwrap_data(snapshot.get("pricing") or {})
    if isinstance(data, dict):
        data = data.get("data", [])
    if not isinstance(data, list):
        raise WorkflowError("snapshot pricing.data must be a list")
    return {r["model_name"]: r for r in data if isinstance(r, dict) and r.get("model_name")}


def catalog_price_hash(snapshot_or_payload: dict) -> str:
    rows = get_rows(snapshot_or_payload)
    fields = ("model_name", "enable_groups", "quota_type", "model_ratio", "model_price", "completion_ratio", "cache_ratio", "create_cache_ratio", "billing_mode", "billing_expr")
    stable = [{key: row.get(key) for key in fields} for _, row in sorted(rows.items())]
    return sha256_json(stable)


def is_unpriced_sentinel(row: dict) -> bool:
    ratio = row.get("model_ratio")
    return (
        isinstance(ratio, (int, float))
        and math.isclose(float(ratio), SENTINEL_RATIO, rel_tol=0, abs_tol=1e-9)
        and row.get("completion_ratio") == 1
        and not row.get("billing_expr")
        and row.get("model_price") in (None, 0)
    )


def build_plan(upstream: dict, local: dict, mapping: dict) -> dict:
    if upstream.get("kind") != "upstream-pricing-snapshot-v1" or local.get("kind") != "local-pricing-snapshot-v1":
        raise WorkflowError("snapshot kind/version mismatch")
    groups = mapping.get("groups")
    if not isinstance(groups, list) or not groups:
        raise WorkflowError("mapping must contain a non-empty groups array")
    urows, lrows = get_rows(upstream), get_rows(local)
    u_ratios = upstream.get("authenticated_group_ratios") or {}
    opts = copy.deepcopy(local["options"])
    runtime = option_map(opts, "group_ratio_setting.group_ratio")
    admin = option_map(opts, "GroupRatio")
    group_defs, blocked = {}, []
    for item in groups:
        local_group = str(item.get("local_group", "")).strip()
        upstream_group = str(item.get("upstream_group", "")).strip()
        margin = item.get("gross_margin")
        if not local_group or not upstream_group:
            blocked.append({"group": local_group, "reason": "local_group and upstream_group are required"})
            continue
        if not isinstance(margin, (int, float)) or not 0 <= float(margin) < 1:
            blocked.append({"group": local_group, "reason": "gross_margin must be explicitly set in [0, 1)"})
            continue
        local_rate = runtime.get(local_group)
        if not isinstance(local_rate, (int, float)) or local_rate <= 0:
            blocked.append({"group": local_group, "reason": "local runtime group ratio is absent or non-positive"})
            continue
        if local_group not in admin or not math.isclose(float(local_rate), float(admin[local_group]), rel_tol=0, abs_tol=1e-9):
            blocked.append({"group": local_group, "reason": "runtime ratio and GroupRatio differ; neither will be changed"})
            continue
        source_rate = item.get("upstream_ratio", u_ratios.get(upstream_group))
        if not isinstance(source_rate, (int, float)) or not math.isfinite(float(source_rate)) or float(source_rate) < 0:
            blocked.append({"group": local_group, "reason": f"no authenticated/explicit upstream ratio for {upstream_group}"})
            continue
        if local_group in group_defs:
            blocked.append({"group": local_group, "reason": "duplicate local_group mapping; use one explicit source mapping"})
            continue
        group_defs[local_group] = {
            "upstream_group": upstream_group, "upstream_ratio": float(source_rate),
            "local_ratio": float(local_rate), "gross_margin": float(margin),
            "scale": float(source_rate) / (float(local_rate) * (1 - float(margin))),
            "allow_models": set(item.get("models") or []),
        }

    after = copy.deepcopy(opts)
    proposals = {}
    for local_group, cfg in group_defs.items():
        local_models = {m for m, row in lrows.items() if local_group in (row.get("enable_groups") or [])}
        upstream_models = {m for m, row in urows.items() if cfg["upstream_group"] in (row.get("enable_groups") or [])}
        selected = local_models & upstream_models
        if cfg["allow_models"]:
            selected &= cfg["allow_models"]
        if not selected:
            blocked.append({"group": local_group, "reason": "no model is shared by the active local group and selected upstream group"})
            continue
        for model in sorted(selected):
            row = urows[model]
            expr, ratio, price = row.get("billing_expr") or "", row.get("model_ratio"), row.get("model_price")
            p = {"model": model, "local_group": local_group, "upstream_group": cfg["upstream_group"],
                 "upstream_ratio": cfg["upstream_ratio"], "local_ratio": cfg["local_ratio"],
                 "gross_margin": cfg["gross_margin"], "scale": cfg["scale"]}
            try:
                if expr:
                    p["kind"] = "tiered_expr"
                    p["expression"] = scale_expression(expr, cfg["scale"])
                elif row.get("quota_type") == 1 or (isinstance(price, (int, float)) and price > 0):
                    if not isinstance(price, (int, float)) or price < 0:
                        raise WorkflowError("per-call price missing/invalid")
                    p["kind"] = "price"
                    p["group_model_price"] = round_up(float(price) * cfg["scale"])
                elif isinstance(ratio, (int, float)) and not is_unpriced_sentinel(row):
                    p["kind"] = "ratio"
                    p["group_model_ratio"] = 0 if float(ratio) == 0 else round_up(float(ratio) * cfg["scale"])
                    p["completion_ratio"] = row.get("completion_ratio")
                    p["cache_ratio"] = row.get("cache_ratio")
                    if row.get("create_cache_ratio") not in (None, 0):
                        raise WorkflowError("static cache-write rate has no group override")
                    if any(row.get(k) not in (None, 0) for k in ("image_ratio", "audio_ratio", "audio_completion_ratio")):
                        raise WorkflowError("image/audio rates have no group-specific overrides")
                else:
                    raise WorkflowError("no trustworthy source price (37.5 sentinel ignored without billing_expr)")
                proposals.setdefault(model, []).append(p)
            except WorkflowError as exc:
                blocked.append({"group": local_group, "model": model, "reason": str(exc)})

    sources = option_map(after, "billing_setting.group_pricing_source")
    ratios = option_map(after, "billing_setting.group_model_ratio")
    completions = option_map(after, "billing_setting.group_model_completion_ratio")
    caches = option_map(after, "billing_setting.group_model_cache_ratio")
    prices = option_map(after, "billing_setting.group_model_price")
    model_ratios = option_map(after, "ModelRatio")
    model_prices = option_map(after, "ModelPrice")
    completion_ratios = option_map(after, "CompletionRatio")
    cache_ratios = option_map(after, "CacheRatio")
    modes = option_map(after, "billing_setting.billing_mode")
    expressions = option_map(after, "billing_setting.billing_expr")
    model_plans = []

    for model, items in sorted(proposals.items()):
        active_groups = set(lrows[model].get("enable_groups") or [])
        target_groups = {p["local_group"] for p in items}
        kinds = {p["kind"] for p in items}
        local_expression = expressions.get(model) or lrows[model].get("billing_expr")
        local_mode = modes.get(model) or lrows[model].get("billing_mode")
        global_expr_exists = local_mode == "tiered_expr" and bool(local_expression)
        reasons, kind = [], next(iter(kinds)) if len(kinds) == 1 else "blocked"
        if len(kinds) != 1:
            reasons.append("mixed pricing kinds across groups")
        if kind == "ratio":
            already = {g for g, values in ratios.items() if model in values}
            current = model_ratios.get(model)
            if not isinstance(current, (int, float)) or float(current) == SENTINEL_RATIO:
                if not active_groups.issubset(target_groups | already):
                    reasons.append("no valid ModelRatio fallback; map all active groups before creating group overrides")
                else:
                    first = items[0]
                    model_ratios[model] = first["group_model_ratio"]
                    if first.get("completion_ratio") is not None:
                        completion_ratios[model] = float(first["completion_ratio"])
                    if first.get("cache_ratio") is not None:
                        cache_ratios[model] = float(first["cache_ratio"])
        elif kind == "price":
            already = {g for g, values in prices.items() if model in values}
            current = model_prices.get(model)
            if not isinstance(current, (int, float)) or float(current) <= 0:
                if not active_groups.issubset(target_groups | already):
                    reasons.append("no valid ModelPrice fallback; map all active groups before per-call overrides")
                else:
                    model_prices[model] = items[0]["group_model_price"]
        elif kind == "tiered_expr":
            factors = [p["scale"] for p in items]
            exprs = {p["expression"] for p in items}
            if not active_groups.issubset(target_groups):
                reasons.append("billing expressions are model-global; map every active local group")
            if max(factors) - min(factors) > 1e-9 or len(exprs) != 1:
                reasons.append("groups require different scaled expressions; backend has no group-scoped expression")
            if global_expr_exists and local_expression not in exprs:
                reasons.append("would replace an existing global expression; manual review required")
            if not reasons:
                modes[model] = "tiered_expr"
                expressions[model] = items[0]["expression"]
        if reasons:
            blocked.append({"model": model, "reason": "; ".join(reasons)})
            continue

        for p in items:
            group = p["local_group"]
            for table in (sources, ratios, completions, caches, prices):
                table.setdefault(group, {})
            if kind == "ratio":
                sources[group][model] = "ratio"
                ratios[group][model] = p["group_model_ratio"]
                if p.get("completion_ratio") is not None:
                    completions[group][model] = float(p["completion_ratio"])
                if p.get("cache_ratio") is not None:
                    caches[group][model] = float(p["cache_ratio"])
            elif kind == "price":
                sources[group][model] = "price"
                prices[group][model] = p["group_model_price"]
            else:
                sources[group][model] = "tiered_expr"
            model_plans.append(p)

    changes = {key: {"before": opts[key], "after": after[key]} for key in WRITE_KEYS if opts[key] != after[key]}
    return {
        "kind": "pricing-workflow-plan-v1", "created_at": now_iso(),
        "upstream_snapshot_hash": sha256_json(upstream), "local_snapshot_hash": sha256_json(local),
        "local_pricing_hash": catalog_price_hash(local), "group_ratios_immutable": True,
        "changes": changes, "model_plans": model_plans, "blocked": blocked,
    }


def get_local_options(base: str, token: str) -> dict:
    return parse_option_values(request_json(base.rstrip("/") + "/api/option/", token=token))

def apply_option(base: str, token: str, key: str, value: Any) -> None:
    response = request_json(base.rstrip("/") + "/api/option/", token=token, method="PUT", body={"key": key, "value": value})
    if response.get("success") is False:
        raise WorkflowError(f"local option rejected: {key}: {response.get('message', '')}")

def cmd_fetch_upstream(args: argparse.Namespace) -> int:
    base, token = args.base_url.rstrip("/"), read_token(args.key_env)
    pricing = request_json(base + "/api/pricing", token=token)
    groups = request_json(base + "/api/user/groups", token=token)
    snapshot = {"kind": "upstream-pricing-snapshot-v1", "captured_at": now_iso(), "base_url": base,
                "authenticated_group_ratios": group_ratio_map(groups), "pricing": pricing}
    write_json(args.out, snapshot, private=True)
    print(json.dumps({"saved": args.out, "models": len(get_rows(snapshot)), "groups": len(snapshot["authenticated_group_ratios"])}, ensure_ascii=False))
    return 0

def cmd_fetch_local(args: argparse.Namespace) -> int:
    base, token = args.base_url.rstrip("/"), read_token(args.token_env)
    pricing = request_json(base + "/api/pricing")
    options = request_json(base + "/api/option/", token=token)
    snapshot = {"kind": "local-pricing-snapshot-v1", "captured_at": now_iso(), "base_url": base,
                "pricing": pricing, "options": parse_option_values(options)}
    write_json(args.out, snapshot, private=True)
    print(json.dumps({"saved": args.out, "models": len(get_rows(snapshot)), "options": len(snapshot["options"])}, ensure_ascii=False))
    return 0

def cmd_plan(args: argparse.Namespace) -> int:
    plan = build_plan(read_json(args.upstream), read_json(args.local), read_json(args.mapping))
    write_json(args.out, plan, private=True)
    print(json.dumps({"saved": args.out, "models": len(plan["model_plans"]), "options_changed": len(plan["changes"]), "blocked": len(plan["blocked"])}, ensure_ascii=False))
    if args.report:
        print(json.dumps(plan, ensure_ascii=False, indent=2))
    return 1 if plan["blocked"] else 0

def cmd_apply(args: argparse.Namespace) -> int:
    if not args.yes:
        raise WorkflowError("apply writes production options; review the plan and pass --yes")
    plan = read_json(args.plan)
    if plan.get("kind") != "pricing-workflow-plan-v1":
        raise WorkflowError("unsupported plan kind")
    if plan.get("blocked") and not args.allow_partial:
        raise WorkflowError("plan has blocked models; inspect it or pass --allow-partial")
    if not plan.get("changes"):
        print("no option changes")
        return 0
    base, token = os.environ.get(args.base_env, DEFAULT_REX_URL).rstrip("/"), read_token(args.token_env)
    current = get_local_options(base, token)
    for key, change in plan["changes"].items():
        if key not in WRITE_KEYS or current[key] != change["before"]:
            raise WorkflowError(f"stale or protected option in plan: {key}; fetch and plan again")
    current_pricing = request_json(base + "/api/pricing")
    if catalog_price_hash(current_pricing) != plan.get("local_pricing_hash"):
        raise WorkflowError("local model routing or price fields changed after planning; fetch and plan again")
    backup_dir = Path(args.backup_dir)
    backup_dir.mkdir(parents=True, exist_ok=True)
    backup = backup_dir / ("pricing-backup-" + datetime.now().strftime("%Y%m%d-%H%M%S") + ".json")
    write_json(str(backup), {"kind": "pricing-workflow-backup-v1", "created_at": now_iso(), "base_url": base,
                             "before": {k: v["before"] for k, v in plan["changes"].items()},
                             "after": {k: v["after"] for k, v in plan["changes"].items()}}, private=True)
    attempted = []
    try:
        for key, change in plan["changes"].items():
            attempted.append(key)
            apply_option(base, token, key, change["after"])
        after = get_local_options(base, token)
        mismatches = [k for k, v in plan["changes"].items() if after[k] != v["after"]]
        if mismatches:
            raise WorkflowError("readback mismatch: " + ", ".join(mismatches))
    except Exception as exc:
        rollback_failures = []
        for key in reversed(attempted):
            try:
                apply_option(base, token, key, plan["changes"][key]["before"])
            except Exception as rollback_error:
                rollback_failures.append(f"{key}: {rollback_error}")
        if rollback_failures:
            raise WorkflowError(f"apply failed ({exc}); automatic rollback was incomplete; restore from {backup}: {rollback_failures}") from exc
        raise
    print(json.dumps({"applied": list(plan["changes"]), "backup": str(backup), "readback": "verified"}, ensure_ascii=False))
    return 0

def cmd_rollback(args: argparse.Namespace) -> int:
    if not args.yes:
        raise WorkflowError("rollback writes production options; review the backup and pass --yes")
    backup = read_json(args.backup)
    if backup.get("kind") != "pricing-workflow-backup-v1":
        raise WorkflowError("unsupported backup kind")
    base, token = os.environ.get(args.base_env, backup.get("base_url", DEFAULT_REX_URL)).rstrip("/"), read_token(args.token_env)
    current = get_local_options(base, token)
    for key, expected in backup.get("after", {}).items():
        if current.get(key) != expected:
            raise WorkflowError(f"rollback stopped: {key} changed after apply; review the live value first")
    for key, value in backup["before"].items():
        if key not in WRITE_KEYS:
            raise WorkflowError(f"backup attempts to change protected option {key}")
        apply_option(base, token, key, value)
    after = get_local_options(base, token)
    bad = [key for key, value in backup["before"].items() if after[key] != value]
    if bad:
        raise WorkflowError("rollback readback mismatch: " + ", ".join(bad))
    print(json.dumps({"restored": list(backup["before"]), "readback": "verified"}, ensure_ascii=False))
    return 0

def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Group-aware upstream pricing workflow")
    sub = parser.add_subparsers(dest="command", required=True)
    up = sub.add_parser("fetch-upstream", help="capture authenticated upstream catalog and group costs")
    up.add_argument("--base-url", required=True); up.add_argument("--key-env", default="UPSTREAM_API_KEY"); up.add_argument("--out", required=True); up.set_defaults(func=cmd_fetch_upstream)
    local = sub.add_parser("fetch-local", help="capture local catalog and pricing options")
    local.add_argument("--base-url", default=os.environ.get("REX_BASE_URL", DEFAULT_REX_URL)); local.add_argument("--token-env", default="REX_TOKEN"); local.add_argument("--out", required=True); local.set_defaults(func=cmd_fetch_local)
    plan = sub.add_parser("plan", help="build read-only changes")
    plan.add_argument("--upstream", required=True); plan.add_argument("--local", required=True); plan.add_argument("--mapping", required=True); plan.add_argument("--out", required=True); plan.add_argument("--report", action="store_true"); plan.set_defaults(func=cmd_plan)
    apply_cmd = sub.add_parser("apply", help="apply a reviewed plan with backup, drift check, and rollback")
    apply_cmd.add_argument("--plan", required=True); apply_cmd.add_argument("--base-env", default="REX_BASE_URL"); apply_cmd.add_argument("--token-env", default="REX_TOKEN"); apply_cmd.add_argument("--backup-dir", default=os.path.join("work", "pricing-backups")); apply_cmd.add_argument("--allow-partial", action="store_true"); apply_cmd.add_argument("--yes", action="store_true"); apply_cmd.set_defaults(func=cmd_apply)
    rollback = sub.add_parser("rollback", help="restore option values from a workflow backup")
    rollback.add_argument("--backup", required=True); rollback.add_argument("--base-env", default="REX_BASE_URL"); rollback.add_argument("--token-env", default="REX_TOKEN"); rollback.add_argument("--yes", action="store_true"); rollback.set_defaults(func=cmd_rollback)
    return parser

def main(argv: list[str] | None = None) -> int:
    try:
        args = build_parser().parse_args(argv)
        return args.func(args)
    except WorkflowError as exc:
        print(f"pricing workflow error: {exc}", file=sys.stderr)
        return 2

if __name__ == "__main__":
    raise SystemExit(main())
