import { describe, expect, it } from 'vitest'

import {
  familyFloorRatio,
  formatRatio,
  groupIntoFamilies,
  shortenGroupLabel,
} from '../lib/group-families'

describe('group families', () => {
  it('keeps every group once and puts image groups before the GPT prefix rule', () => {
    const input = [
      'ChatGPT-Plus特惠',
      'gpt-image',
      'gpt-image原生',
      '自部署or无审查模型',
      'NIM',
      'default',
      'K3.1限时免费',
      'vendor-unknown',
    ]
    const families = groupIntoFamilies(input)
    const all = families.flatMap((family) => family.groups)

    expect(all).toHaveLength(input.length)
    expect(new Set(all)).toEqual(new Set(input))
    expect(families.find((family) => family.id === 'image')?.groups).toEqual([
      'gpt-image',
      'gpt-image原生',
    ])
    expect(families.find((family) => family.id === 'chatgpt')?.groups).toEqual([
      'ChatGPT-Plus特惠',
    ])
  })

  it('separates subscription, free, and default groups so ratio rails stay short', () => {
    const families = groupIntoFamilies([
      'Go Plan',
      'NIM',
      'free1',
      'free2',
      'K3.1限时免费',
      'default',
    ])

    expect(
      families.find((family) => family.id === 'subscription')?.groups
    ).toEqual(['Go Plan'])
    expect(families.find((family) => family.id === 'free')?.groups).toEqual([
      'NIM',
      'free1',
      'free2',
      'K3.1限时免费',
    ])
    expect(families.find((family) => family.id === 'default')?.groups).toEqual([
      'default',
    ])
  })

  it('gives MiMo and the embedding groups their own families', () => {
    const families = groupIntoFamilies([
      'BGE免费',
      'MiMo免费',
      'minimax',
      'default',
    ])

    expect(families.find((family) => family.id === 'mimo')?.groups).toEqual([
      'MiMo免费',
    ])
    expect(families.find((family) => family.id === 'embedding')?.groups).toEqual(
      ['BGE免费']
    )
    // A plain vendor-prefixed group still lands in the domestic family, so the
    // new rules did not widen past their own prefixes.
    expect(families.find((family) => family.id === 'domestic')?.groups).toEqual([
      'minimax',
    ])
  })

  it('gives Kimi its own family without pulling K3.1 out of the free family', () => {
    const families = groupIntoFamilies(['Kimi免费', 'K3.1限时免费', 'default'])

    expect(families.find((family) => family.id === 'kimi')?.groups).toEqual([
      'Kimi免费',
    ])
    // K3.1 is a time-limited free group, so it belongs with the other free
    // groups rather than under Kimi.
    expect(families.find((family) => family.id === 'free')?.groups).toEqual([
      'K3.1限时免费',
    ])
  })

  it('lets operator-configured rules replace the built-in grouping', () => {
    const config = [
      {
        id: 'kimi',
        label: 'Kimi',
        color: '#0f172a',
        prefixes: ['kimi'],
      },
      {
        id: 'vectors',
        label: 'Vectors',
        color: '#0ea5e9',
        prefixes: ['bge'],
        contains: ['rerank'],
      },
    ]

    // `Gemini` matches a built-in rule but not the configured ones, so it must
    // land in 其他: a configured list replaces the built-ins rather than
    // extending them.
    const families = groupIntoFamilies(['Kimi免费', 'BGE免费', 'Gemini', 'xyz'], config)

    expect(families.find((f) => f.id === 'kimi')?.groups).toEqual(['Kimi免费'])
    expect(families.find((f) => f.id === 'vectors')?.groups).toEqual(['BGE免费'])
    expect(families.find((f) => f.id === 'other')?.groups).toEqual([
      'Gemini',
      'xyz',
    ])
    // No built-in family leaks through when a config is supplied.
    expect(families.find((f) => f.id === 'gemini')).toBeUndefined()
  })


  it('carries a vendor icon through to the family, and keeps the colour as fallback', () => {
    const config = [
      {
        id: 'claude',
        label: 'Claude',
        color: '#d97757',
        icon: 'Anthropic',
        prefixes: ['claude'],
      },
      {
        id: 'domestic',
        label: '国模 / 自部署',
        color: '#8b5cf6',
        prefixes: ['glm'],
      },
    ]

    const families = groupIntoFamilies(['Claude免费', 'GLM免费'], config)

    // A family that names a vendor shows its mark instead of the colour dot.
    expect(families.find((f) => f.id === 'claude')?.icon).toBe('Anthropic')
    // One with no single vendor behind it keeps only the colour, so the sidebar
    // still has something to draw.
    expect(families.find((f) => f.id === 'domestic')?.icon).toBeUndefined()
    expect(families.find((f) => f.id === 'domestic')?.color).toBe('#8b5cf6')
  })

  it('falls back to the built-in rules when no config is supplied', () => {
    // Both calls must agree, and an empty array must behave like "unset".
    const implicit = groupIntoFamilies(['Kimi免费', 'default'])
    const empty = groupIntoFamilies(['Kimi免费', 'default'], [])

    expect(empty).toEqual(implicit)
    expect(implicit.find((f) => f.id === 'kimi')?.groups).toEqual(['Kimi免费'])
  })

  it('formats ratios and vendor-shortened labels for the aligned list', () => {
    expect(formatRatio(0.04)).toBe('x0.04')
    expect(formatRatio(1)).toBe('x1')
    expect(formatRatio(undefined)).toBeUndefined()
    expect(shortenGroupLabel('ChatGPT-Plus特惠不降智', 'chatgpt')).toBe(
      'Plus特惠不降智'
    )
    expect(shortenGroupLabel('selfdeploy/kimi-k3', 'domestic')).toBe('kimi-k3')
  })

  it('returns the cheapest ratio in a family', () => {
    expect(
      familyFloorRatio(['ChatGPT-Plus特惠', 'ChatGPT-Pro稳定'], {
        'ChatGPT-Plus特惠': 0.04,
        'ChatGPT-Pro稳定': 0.13,
      })
    ).toBe(0.04)
  })
})
