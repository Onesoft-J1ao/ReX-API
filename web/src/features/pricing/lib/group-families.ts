/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

/**
 * Local group names are long and numerous (25+ on this deployment), so a flat
 * chip list pushed every other filter below the fold. This module folds them
 * into vendor families purely from the name prefix: no schema change, and a
 * new group lands in the right family without touching this file.
 */

export type GroupFamily = {
  id: string
  /** Display name shown on the collapsed row. */
  label: string
  /**
   * Dot colour, used only when the family names no icon. Families that map to a
   * vendor with a brand mark show that mark instead.
   */
  color: string
  /** Lobe icon name for the vendor behind this family, when it has one. */
  icon?: string
  groups: string[]
}

type FamilyRule = {
  id: string
  label: string
  color: string
  icon?: string
  /** Matched against the group name after normalising case and separators. */
  test: (normalized: string) => boolean
}

const FAMILY_RULES: FamilyRule[] = [
  {
    id: 'image',
    label: '图像',
    color: '#0891b2',
    icon: 'Gemini',
    test: (n) => n.includes('image') || n.includes('生图'),
  },
  {
    id: 'chatgpt',
    label: 'ChatGPT',
    color: '#10a37f',
    icon: 'OpenAI',
    test: (n) =>
      n.startsWith('chatgpt') || n.startsWith('codex') || n.startsWith('gpt'),
  },
  {
    id: 'claude',
    label: 'Claude',
    color: '#d97757',
    icon: 'Anthropic',
    test: (n) => n.startsWith('claude') || n.startsWith('kiro'),
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    color: '#4d6bfe',
    icon: 'DeepSeek',
    test: (n) => n.startsWith('deepseek') || n.startsWith('ds'),
  },
  {
    id: 'gemini',
    label: 'Gemini',
    color: '#4285f4',
    icon: 'Gemini',
    test: (n) => n.startsWith('gemini'),
  },
  {
    id: 'grok',
    label: 'Grok',
    color: '#111827',
    icon: 'XAI',
    test: (n) => n.startsWith('grok'),
  },
  {
    id: 'kimi',
    label: 'Kimi',
    color: '#0f172a',
    icon: 'Kimi',
    // Only the `kimi` prefix: `K3.1限时免费` deliberately stays in the free
    // family, where it sits beside the other time-limited free groups.
    test: (n) => n.startsWith('kimi'),
  },
  {
    id: 'mimo',
    label: 'MiMo',
    color: '#ff6900',
    test: (n) => n.startsWith('mimo'),
  },
  {
    id: 'embedding',
    label: '向量 / 重排',
    color: '#0ea5e9',
    test: (n) =>
      n.startsWith('bge') || n.includes('embedding') || n.includes('rerank'),
  },
  {
    id: 'domestic',
    label: '国模 / 自部署',
    color: '#8b5cf6',
    test: (n) =>
      n.includes('国模') ||
      n.includes('自部署') ||
      n.startsWith('selfdeploy') ||
      n.startsWith('qwen') ||
      n.startsWith('glm') ||
      n.startsWith('minimax'),
  },
  {
    id: 'subscription',
    label: '套餐',
    color: '#6366f1',
    test: (n) => n.startsWith('goplan'),
  },
  {
    id: 'free',
    label: '免费 / 试用',
    color: '#0d9488',
    test: (n) =>
      n === 'nim' ||
      n.startsWith('free') ||
      n.startsWith('k31') ||
      n.includes('限时免费'),
  },
  {
    id: 'default',
    label: '综合',
    color: '#64748b',
    test: (n) => n === 'default',
  },
]

/** Trailing bucket for whatever the rules did not claim. */
const FALLBACK: Omit<FamilyRule, 'test'> = {
  id: 'other',
  label: '其他',
  color: '#6b7280',
}

/**
 * One operator-defined family, as published by the gateway.
 *
 * The server sends prefixes and contains terms already normalised; matching
 * happens against the normalised group name, the same way the built-in rules
 * work. This exists so a deployment can rename or add vendor groups from the
 * settings form instead of needing a rebuild.
 */
export type GroupFamilyConfig = {
  id: string
  label: string
  color?: string
  /** Lobe icon name; the row shows it instead of the colour dot. */
  icon?: string
  prefixes?: string[]
  contains?: string[]
}

function normalize(name: string): string {
  return name.toLowerCase().replaceAll(/[\s_-]/g, '')
}

function ruleFromConfig(config: GroupFamilyConfig): FamilyRule {
  const prefixes = (config.prefixes ?? []).map(normalize)
  const contains = (config.contains ?? []).map(normalize)
  return {
    id: config.id,
    label: config.label,
    color: config.color || FALLBACK.color,
    icon: config.icon,
    test: (normalized) =>
      prefixes.some((prefix) => normalized.startsWith(prefix)) ||
      contains.some((term) => normalized.includes(term)),
  }
}

/**
 * Group names into families while preserving the caller's ordering inside each
 * family. Families keep the rule order, so the sidebar never reshuffles between
 * renders as ratios update.
 *
 * `config` holds the operator's rules; when it is empty or absent the built-in
 * table is used, so a deployment that never opens the setting keeps the exact
 * grouping it had before this became configurable.
 */
export function groupIntoFamilies(
  groups: string[],
  config?: GroupFamilyConfig[]
): GroupFamily[] {
  const rules =
    config && config.length > 0
      ? config.map(ruleFromConfig)
      : FAMILY_RULES

  const buckets = new Map<string, GroupFamily>()

  for (const rule of rules) {
    buckets.set(rule.id, {
      id: rule.id,
      label: rule.label,
      color: rule.color,
      icon: rule.icon,
      groups: [],
    })
  }
  const other: GroupFamily = {
    id: FALLBACK.id,
    label: FALLBACK.label,
    color: FALLBACK.color,
    groups: [],
  }

  for (const group of groups) {
    const normalized = normalize(group)
    const rule = rules.find((candidate) => candidate.test(normalized))
    const bucket = rule ? buckets.get(rule.id) : other
    bucket?.groups.push(group)
  }

  const result = [...buckets.values()].filter(
    (family) => family.groups.length > 0
  )
  if (other.groups.length > 0) result.push(other)
  return result
}

/**
 * Lowest ratio inside a family, used for the "x0.03 起" hint and the cheap badge.
 * Free groups (ratio 0) count as the floor, which is what a visitor looks for.
 */
export function familyFloorRatio(
  groups: string[],
  ratios: Record<string, number> | undefined
): number | undefined {
  if (!ratios) return undefined
  let floor: number | undefined
  for (const group of groups) {
    const ratio = ratios[group]
    if (typeof ratio !== 'number' || Number.isNaN(ratio)) continue
    if (floor === undefined || ratio < floor) floor = ratio
  }
  return floor
}

/**
 * Groups ordered cheapest first, which is the order a visitor compares them in.
 *
 * The ratio is the multiplier applied to every model price, so it is the one
 * number that ranks groups by cost regardless of which model is being looked
 * at. A free group (ratio 0) leads. Groups without a published ratio keep their
 * incoming order at the end rather than being treated as free, because an
 * unknown ratio is not a cheap one.
 */
export function sortGroupsByPrice(
  groups: readonly string[],
  ratios: Record<string, number> | undefined
): string[] {
  const rank = (group: string): number => {
    const ratio = ratios?.[group]
    return typeof ratio === 'number' && Number.isFinite(ratio)
      ? ratio
      : Number.POSITIVE_INFINITY
  }
  // Array.prototype.sort is stable, so equally priced and unpriced groups keep
  // the order the caller supplied.
  return [...groups].sort((a, b) => rank(a) - rank(b))
}

/**
 * The cheapest group that actually carries `modelName`, or undefined when the
 * model is not in any of the supplied groups.
 *
 * Callers pass the groups the model is enabled in, so the result is a group the
 * visitor can really use rather than the globally cheapest one.
 */
export function cheapestGroupForModel(
  modelGroups: readonly string[] | undefined,
  ratios: Record<string, number> | undefined
): string | undefined {
  if (!modelGroups || modelGroups.length === 0) return undefined
  return sortGroupsByPrice(modelGroups, ratios)[0]
}

/** `x0.04` / `x1` — trims trailing zeros so 0.4000 never renders. */export function formatRatio(ratio: number | undefined): string | undefined {
  if (ratio == null) return undefined
  const formatted = Number.isInteger(ratio)
    ? ratio.toString()
    : ratio.toFixed(3).replace(/0+$/, '').replace(/\.$/, '')
  return `x${formatted}`
}

/** Drops the vendor prefix that the family label already conveys. */
export function shortenGroupLabel(group: string, familyId: string): string {
  const rules: Record<string, RegExp[]> = {
    chatgpt: [/^chatgpt[-_\s]*/i, /^codex[-_\s]*/i],
    claude: [/^claude[-_\s]*/i, /^kiro[-_\s]*/i],
    deepseek: [/^deepseek[-_\s]*/i, /^ds[-_\s]*/i],
    gemini: [/^gemini[-_\s]*/i],
    grok: [/^grok[-_\s]*/i],
    domestic: [/^selfdeploy\//i],
  }
  let label = group
  for (const pattern of rules[familyId] ?? []) {
    if (pattern.test(label)) {
      const stripped = label.replace(pattern, '')
      // A rule that eats the whole name ("Gemini") is worse than the original.
      if (stripped.trim()) {
        label = stripped
        break
      }
    }
  }
  return label
}
