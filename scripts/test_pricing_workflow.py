import unittest

from pricing_workflow import WorkflowError, build_plan, catalog_price_hash, group_ratio_map, is_unpriced_sentinel, scale_expression


def snapshots(*, upstream_ratio=0.05, local_ratio=0.1, model_ratio=0.5, expression=None):
    upstream_row = {
        "model_name": "sample-model",
        "enable_groups": ["supplier-group"],
        "quota_type": 0,
        "model_ratio": model_ratio,
        "completion_ratio": 4,
        "cache_ratio": 0.02,
        "billing_expr": expression,
    }
    local_row = {"model_name": "sample-model", "enable_groups": ["local-group"]}
    options = {
        "group_ratio_setting.group_ratio": {"local-group": local_ratio},
        "GroupRatio": {"local-group": local_ratio},
        "ModelRatio": {},
        "ModelPrice": {},
        "CompletionRatio": {},
        "CacheRatio": {},
        "CreateCacheRatio": {},
        "billing_setting.billing_mode": {},
        "billing_setting.billing_expr": {},
        "billing_setting.group_pricing_source": {},
        "billing_setting.group_model_ratio": {},
        "billing_setting.group_model_completion_ratio": {},
        "billing_setting.group_model_cache_ratio": {},
        "billing_setting.group_model_price": {},
    }
    upstream = {
        "kind": "upstream-pricing-snapshot-v1",
        "authenticated_group_ratios": {"supplier-group": upstream_ratio},
        "pricing": {"success": True, "data": [upstream_row]},
    }
    local = {
        "kind": "local-pricing-snapshot-v1",
        "pricing": {"success": True, "data": [local_row]},
        "options": options,
    }
    mapping = {"groups": [{"local_group": "local-group", "upstream_group": "supplier-group", "gross_margin": 0.2}]}
    return upstream, local, mapping


class ScaleExpressionTests(unittest.TestCase):
    def test_scales_time_and_context_tiers_without_changing_conditions(self):
        expression = (
            'len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.2) '
            ': tier("long_context", p * 4 + c * 20 + cr * 0.4)'
        )
        result = scale_expression(expression, 1.25)
        self.assertIn("len <= 272000", result)
        self.assertIn('tier("standard", p * 2.5 + c * 12.5 + cr * 0.25)', result)
        self.assertIn('tier("long_context", p * 5 + c * 25 + cr * 0.5)', result)

    def test_scales_fixed_and_usage_prices_and_preserves_request_suffix(self):
        expression = 'tier("base", fixed(0.01) + u("seconds") * 0.4) ||| hour("UTC") >= 0 ? 1.2 : 1'
        self.assertEqual(
            scale_expression(expression, 1.5),
            'tier("base", fixed(0.015) + u("seconds") * 0.6) ||| hour("UTC") >= 0 ? 1.2 : 1',
        )

    def test_rejects_unscaled_bare_tier_amounts(self):
        with self.assertRaises(WorkflowError):
            scale_expression('tier("base", 0.1 + u("seconds") * 0.4)', 1.2)

    def test_rejects_unscaled_additive_constant(self):
        with self.assertRaises(WorkflowError):
            scale_expression('tier("base", p * 2 + 0.1)', 1.2)

    def test_rejects_expressions_without_supported_price_terms(self):
        with self.assertRaises(WorkflowError):
            scale_expression('tier("base", image_resolution() == "2K" ? 2 : 1)', 1.2)


class PlanTests(unittest.TestCase):
    def test_parses_provider_data_map_with_authenticated_ratios(self):
        payload = {"success": True, "data": {"chatgpt-pro-enterprise": {"ratio": 0.17}, "chatgpt-pro-stable": {"ratio": 0.11}}}
        self.assertEqual(group_ratio_map(payload), {"chatgpt-pro-enterprise": 0.17, "chatgpt-pro-stable": 0.11})

    def test_catalog_hash_ignores_volatile_health_fields(self):
        upstream, local, mapping = snapshots()
        local["pricing"]["data"][0]["availability"] = 99
        local["pricing"]["data"][0]["latency"] = 120
        first = catalog_price_hash(local)
        local["pricing"]["data"][0]["availability"] = 0
        local["pricing"]["data"][0]["latency"] = 999
        self.assertEqual(first, catalog_price_hash(local))

    def test_37_5_only_skips_when_it_has_the_unpriced_signature(self):
        self.assertTrue(is_unpriced_sentinel({"model_ratio": 37.5, "completion_ratio": 1}))
        self.assertFalse(is_unpriced_sentinel({"model_ratio": 37.5, "completion_ratio": 5}))
        self.assertFalse(is_unpriced_sentinel({"model_ratio": 37.5, "completion_ratio": 1, "billing_expr": 'tier("base", p * 2)'}))

    def test_static_price_uses_personalized_source_rate_and_leaves_group_rate_untouched(self):
        upstream, local, mapping = snapshots()
        plan = build_plan(upstream, local, mapping)
        after = plan["changes"]
        self.assertTrue(plan["group_ratios_immutable"])
        self.assertNotIn("group_ratio_setting.group_ratio", after)
        self.assertEqual(after["ModelRatio"]["after"]["sample-model"], 0.3125)
        self.assertEqual(after["billing_setting.group_model_ratio"]["after"]["local-group"]["sample-model"], 0.3125)
        self.assertEqual(after["billing_setting.group_model_completion_ratio"]["after"]["local-group"]["sample-model"], 4)
        self.assertEqual(after["billing_setting.group_model_cache_ratio"]["after"]["local-group"]["sample-model"], 0.02)

    def test_dynamic_expression_is_scaled_and_keeps_branch_conditions(self):
        expression = 'hour("UTC") < 12 ? tier("day", p * 2 + c * 8) : tier("night", p * 1 + c * 4)'
        upstream, local, mapping = snapshots(expression=expression)
        plan = build_plan(upstream, local, mapping)
        expr = plan["changes"]["billing_setting.billing_expr"]["after"]["sample-model"]
        self.assertIn('hour("UTC") < 12', expr)
        self.assertIn('p * 1.25 + c * 5', expr)
        self.assertIn('p * 0.625 + c * 2.5', expr)
        self.assertEqual(plan["changes"]["billing_setting.group_pricing_source"]["after"]["local-group"]["sample-model"], "tiered_expr")

    def test_dynamic_expression_blocks_when_local_groups_are_not_mapped(self):
        upstream, local, mapping = snapshots(expression='tier("base", p * 2 + c * 8)')
        local["pricing"]["data"][0]["enable_groups"].append("unmapped-group")
        plan = build_plan(upstream, local, mapping)
        self.assertTrue(plan["blocked"])
        self.assertFalse(plan["changes"])


if __name__ == "__main__":
    unittest.main()
