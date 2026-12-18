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
import { ChevronDown, RotateCcw } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import {
  ENDPOINT_TYPES,
  FILTER_ALL,
  QUOTA_TYPES,
  getEndpointTypeLabels,
  getQuotaTypeLabels,
} from '../constants'
import { hasTaskUsageSchema } from '../lib/dynamic-price'
import { parseTags } from '../lib/filters'
import {
  familyFloorRatio,
  formatRatio,
  groupIntoFamilies,
  shortenGroupLabel,
  sortGroupsByPrice,
  type GroupFamilyConfig,
} from '../lib/group-families'
import type { PricingModel, PricingVendor } from '../types'

type FilterOption = {
  value: string
  label: string
  count?: number
  suffix?: string
  icon?: ReactNode
}

type FilterSectionProps = {
  title: string
  value: string
  options: FilterOption[]
  onChange: (value: string) => void
}

export interface PricingSidebarProps {
  quotaTypeFilter: string
  endpointTypeFilter: string
  vendorFilter: string
  groupFilter: string
  tagFilter: string
  onQuotaTypeChange: (value: string) => void
  onEndpointTypeChange: (value: string) => void
  onVendorChange: (value: string) => void
  onGroupChange: (value: string) => void
  onTagChange: (value: string) => void
  vendors: PricingVendor[]
  groups: string[]
  groupRatios?: Record<string, number>
  /** Operator-defined family rules; absent keeps the built-in grouping. */
  groupFamilies?: GroupFamilyConfig[]
  tags: string[]
  models: PricingModel[]
  hasActiveFilters: boolean
  onClearFilters: () => void
  className?: string
}

function countBy(
  models: PricingModel[],
  predicate: (model: PricingModel) => boolean
): number {
  return models.reduce((count, model) => count + (predicate(model) ? 1 : 0), 0)
}

function formatGroupRatio(ratio: number | undefined): string | undefined {
  if (ratio == null) return undefined
  const formatted = Number.isInteger(ratio)
    ? ratio.toString()
    : ratio.toFixed(3).replace(/0+$/, '').replace(/\.$/, '')
  return `x${formatted}`
}

function FilterChip(props: {
  option: FilterOption
  active: boolean
  onClick: () => void
}) {
  return (
    <Button
      type='button'
      variant={props.active ? 'secondary' : 'outline'}
      size='sm'
      onClick={props.onClick}
      aria-pressed={props.active}
      className='h-auto max-w-full gap-1.5 px-2 py-1 text-xs'
      title={props.option.label}
    >
      {props.option.icon && (
        <span className='shrink-0'>{props.option.icon}</span>
      )}
      <span className='truncate'>{props.option.label}</span>
      {(props.option.suffix || props.option.count != null) && (
        <span
          className={cn(
            'rounded-md px-1.5 py-0.5 text-xs',
            props.active
              ? 'bg-background text-foreground'
              : 'bg-muted text-muted-foreground'
          )}
        >
          {props.option.suffix ?? props.option.count}
        </span>
      )}
    </Button>
  )
}

function FilterSection(props: FilterSectionProps) {
  return (
    <Collapsible
      defaultOpen
      className='border-border/70 border-b pb-3 last:border-b-0'
    >
      <CollapsibleTrigger className='group flex w-full items-center justify-between py-2 text-left'>
        <span className='text-foreground text-sm font-semibold'>
          {props.title}
        </span>
        <ChevronDown className='text-muted-foreground size-4 transition-transform group-data-[panel-open]:rotate-180' />
      </CollapsibleTrigger>
      <CollapsibleContent>
        {/* Chips size to their label instead of stretching to a fixed column:
            group names vary from 3 to 14 characters, and forcing two columns
            padded every short name with dead space while still truncating the
            long ones. */}
        <div className='flex flex-wrap gap-1.5'>
          {props.options.map((option) => (
            <FilterChip
              key={option.value}
              option={option}
              active={props.value === option.value}
              onClick={() => props.onChange(option.value)}
            />
          ))}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

function GroupSection(props: {
  value: string
  options: FilterOption[]
  groupRatios?: Record<string, number>
  groupFamilies?: GroupFamilyConfig[]
  onChange: (value: string) => void
}) {
  const { t } = useTranslation()
  // The family of the current selection starts expanded so the active chip is
  // visible without a click; everything else stays collapsed.
  const [openFamilies, setOpenFamilies] = useState<Record<string, boolean>>(
    () => {
      const initial: Record<string, boolean> = {}
      for (const family of groupIntoFamilies(
        props.options
          .map((option) => option.value)
          .filter((value) => value !== FILTER_ALL),
        props.groupFamilies
      )) {
        initial[family.id] = family.groups.includes(props.value)
      }
      return initial
    }
  )

  const families = groupIntoFamilies(
    props.options
      .map((option) => option.value)
      .filter((value) => value !== FILTER_ALL),
    props.groupFamilies
  )
  const allOption = props.options.find((option) => option.value === FILTER_ALL)
  const selected = props.options.find((option) => option.value === props.value)

  const toggle = (id: string) =>
    setOpenFamilies((current) => ({ ...current, [id]: !current[id] }))

  return (
    <Collapsible
      defaultOpen
      className='border-border/70 border-b pb-3 last:border-b-0'
    >
      <CollapsibleTrigger className='group flex w-full items-center justify-between py-2 text-left'>
        <span className='text-foreground text-sm font-semibold'>
          {t('Groups')}
        </span>
        <ChevronDown className='text-muted-foreground size-4 transition-transform group-data-[panel-open]:rotate-180' />
      </CollapsibleTrigger>
      <CollapsibleContent>
        <div className='flex items-center gap-2 pb-2'>
          <span className='text-muted-foreground min-w-0 flex-1 truncate text-xs'>
            {selected?.label ?? t('All Groups')}
          </span>
          {selected?.suffix && (
            <span className='bg-muted text-muted-foreground shrink-0 rounded-md px-1.5 py-0.5 text-xs'>
              {selected.suffix}
            </span>
          )}
        </div>

        <div className='space-y-1.5'>
          <button
            type='button'
            aria-pressed={props.value === FILTER_ALL}
            onClick={() => props.onChange(FILTER_ALL)}
            className={cn(
              'flex w-full items-center gap-2 rounded-md border px-2 py-1.5 text-xs transition-colors',
              props.value === FILTER_ALL
                ? 'border-foreground/25 bg-muted font-semibold'
                : 'border-border hover:bg-muted/60'
            )}
          >
            <span className='min-w-0 flex-1 truncate text-left'>
              {allOption?.label ?? t('All Groups')}
            </span>
          </button>

          {families.map((family) => {
            const open = Boolean(openFamilies[family.id])
            const floor = familyFloorRatio(family.groups, props.groupRatios)
            const isCheapest =
              floor != null &&
              floor > 0 &&
              floor ===
                familyFloorRatio(
                  families.flatMap((item) => item.groups),
                  props.groupRatios
                )
            return (
              <div
                key={family.id}
                className={cn(
                  'rounded-md border transition-colors',
                  open ? 'border-foreground/20' : 'border-border'
                )}
              >
                <button
                  type='button'
                  aria-expanded={open}
                  onClick={() => toggle(family.id)}
                  className={cn(
                    'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs transition-colors',
                    open ? 'bg-muted/70' : 'hover:bg-muted/60'
                  )}
                >
                  <ChevronDown
                    className={cn(
                      'text-muted-foreground size-3 shrink-0 transition-transform',
                      open && 'rotate-0',
                      !open && '-rotate-90'
                    )}
                  />
                  {family.icon ? (
                    // The vendor's own mark instead of a colour: a row of
                    // families is a list of companies, and a logo is what a
                    // visitor recognises faster than a hue they have to learn.
                    <span
                      aria-hidden='true'
                      className='flex size-3.5 shrink-0 items-center justify-center'
                    >
                      {getLobeIcon(family.icon, 14)}
                    </span>
                  ) : (
                    <span
                      className='size-1.5 shrink-0 rounded-full'
                      style={{ backgroundColor: family.color }}
                    />
                  )}
                  <span className='truncate font-medium'>{family.label}</span>
                  <span className='text-muted-foreground ml-auto shrink-0 tabular-nums'>
                    {family.groups.length}
                  </span>
                  {isCheapest && (
                    <span className='shrink-0 rounded-full bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-600'>
                      {t('Cheapest')}
                    </span>
                  )}
                </button>

                {(() => {
                  const options = family.groups.map((group) => ({
                    group,
                    option: props.options.find((item) => item.value === group),
                    active: props.value === group,
                    ratio: formatRatio(props.groupRatios?.[group]),
                  }))
                  return (
                    <>
                      {/* Collapsed: one compact ratio rail; labels appear after
                          expansion so every group still has a visible target. */}
                      <div
                        className={cn(
                          'flex flex-nowrap gap-0.5 overflow-x-auto px-1.5 pb-1 pt-0.5 transition-[max-height,opacity,transform] duration-150 ease-out',
                          open
                            ? 'pointer-events-none max-h-0 -translate-y-1 overflow-hidden opacity-0'
                            : 'max-h-7 translate-y-0 opacity-100'
                        )}
                      >
                        {options.map(({ group, active, ratio }) => (
                          <button
                            key={group}
                            type='button'
                            aria-label={`${group} ${ratio ?? '—'}`}
                            aria-pressed={active}
                            title={group}
                            tabIndex={open ? -1 : undefined}
                            onClick={() => props.onChange(group)}
                            className={cn(
                              'shrink-0 rounded-md px-1 py-0.5 text-[10px] leading-none tabular-nums transition-colors',
                              active && 'bg-foreground text-background',
                              !active &&
                                ratio === 'x0' &&
                                'text-amber-600 hover:bg-muted/70',
                              !active &&
                                ratio !== 'x0' &&
                                'text-muted-foreground hover:bg-muted/70'
                            )}
                          >
                            {ratio ?? '—'}
                          </button>
                        ))}
                      </div>

                      {/* Expanded: each row reads name → its own ratio. */}
                      <div
                        className={cn(
                          'grid transition-[grid-template-rows,opacity,transform] duration-150 ease-out',
                          open
                            ? 'grid-rows-[1fr] translate-y-0 opacity-100'
                            : 'pointer-events-none grid-rows-[0fr] -translate-y-1 opacity-0'
                        )}
                        aria-hidden={!open}
                      >
                        <div className='min-h-0 overflow-hidden'>
                          <div className='grid grid-cols-2 gap-x-1 gap-y-0.5 px-1.5 pt-0.5 pb-1.5'>
                            {options.map(({ group, option, active, ratio }) => (
                              <button
                                key={group}
                                type='button'
                                aria-pressed={active}
                                title={group}
                                tabIndex={open ? undefined : -1}
                                onClick={() => props.onChange(group)}
                                className={cn(
                                  'flex h-6 min-w-0 items-center justify-between gap-1 rounded-md px-1.5 text-[10px] transition-colors',
                                  active
                                    ? 'bg-foreground text-background'
                                    : 'hover:bg-muted/70'
                                )}
                              >
                                <span className='min-w-0 truncate text-left leading-none whitespace-nowrap'>
                                  {shortenGroupLabel(
                                    option?.label ?? group,
                                    family.id
                                  )}
                                </span>
                                <span
                                  className={cn(
                                    'shrink-0 tabular-nums leading-none',
                                    active && 'text-background/75',
                                    !active &&
                                      ratio === 'x0' &&
                                      'text-amber-600',
                                    !active &&
                                      ratio !== 'x0' &&
                                      'text-muted-foreground'
                                  )}
                                >
                                  {ratio ?? '—'}
                                </span>
                              </button>
                            ))}
                          </div>
                        </div>
                      </div>
                    </>
                  )
                })()}
              </div>
            )
          })}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

export function PricingSidebar(props: PricingSidebarProps) {
  const { t } = useTranslation()
  const quotaTypeLabels = getQuotaTypeLabels(t)
  const endpointTypeLabels = getEndpointTypeLabels(t)

  const vendorOptions: FilterOption[] = [
    {
      value: FILTER_ALL,
      label: t('All Vendors'),
      count: props.models.length,
    },
    ...props.vendors
      .map((vendor) => ({
        value: vendor.name,
        label: vendor.name,
        count: countBy(
          props.models,
          (model) => model.vendor_name === vendor.name
        ),
        icon: vendor.icon ? getLobeIcon(vendor.icon, 14) : undefined,
      }))
      .filter((vendor) => vendor.count > 0),
  ]

  const groupOptions: FilterOption[] = [
    {
      value: FILTER_ALL,
      label: t('All Groups'),
    },
    // Cheapest first: the ratio is the multiplier every model price is charged
    // at, so this is the order a visitor comparing cost wants. The "all" chip
    // stays pinned above it.
    ...sortGroupsByPrice(props.groups, props.groupRatios).map((group) => ({
      value: group,
      label: group,
      suffix: formatGroupRatio(props.groupRatios?.[group]),
    })),
  ]

  const quotaOptions: FilterOption[] = [
    {
      value: QUOTA_TYPES.ALL,
      label: quotaTypeLabels[QUOTA_TYPES.ALL],
      count: props.models.length,
    },
    {
      value: QUOTA_TYPES.TOKEN,
      label: quotaTypeLabels[QUOTA_TYPES.TOKEN],
      count: countBy(
        props.models,
        (model) => model.quota_type === 0 && !hasTaskUsageSchema(model)
      ),
    },
    {
      value: QUOTA_TYPES.REQUEST,
      label: quotaTypeLabels[QUOTA_TYPES.REQUEST],
      count: countBy(
        props.models,
        (model) => model.quota_type === 1 && !hasTaskUsageSchema(model)
      ),
    },
    {
      value: QUOTA_TYPES.TASK,
      label: quotaTypeLabels[QUOTA_TYPES.TASK],
      count: countBy(props.models, (model) => hasTaskUsageSchema(model)),
    },
  ]

  const tagOptions: FilterOption[] = [
    {
      value: FILTER_ALL,
      label: t('All Tags'),
      count: props.models.length,
    },
    ...props.tags.map((tag) => ({
      value: tag,
      label: tag,
      count: countBy(props.models, (model) =>
        parseTags(model.tags)
          .map((item) => item.toLowerCase())
          .includes(tag.toLowerCase())
      ),
    })),
  ]

  const endpointOptions: FilterOption[] = [
    {
      value: ENDPOINT_TYPES.ALL,
      label: endpointTypeLabels[ENDPOINT_TYPES.ALL],
      count: props.models.length,
    },
    ...Object.entries(endpointTypeLabels)
      .filter(([value]) => value !== ENDPOINT_TYPES.ALL)
      .map(([value, label]) => ({
        value,
        label,
        count: countBy(
          props.models,
          (model) => model.supported_endpoint_types?.includes(value) ?? false
        ),
      })),
  ]

  return (
    <aside
      className={cn(
        'bg-card/80 rounded-xl border p-3 backdrop-blur-sm',
        props.className
      )}
    >
      <div className='mb-2.5 flex items-center justify-between gap-2'>
        <div>
          <h2 className='text-foreground text-sm font-bold'>{t('Filter')}</h2>
          <p className='text-muted-foreground mt-1 text-xs'>
            {t('Refine models by provider, group, type, and tags.')}
          </p>
        </div>
        <Button
          type='button'
          variant='ghost'
          size='sm'
          onClick={props.onClearFilters}
          disabled={!props.hasActiveFilters}
          className='h-7 gap-1.5 px-2 text-xs'
        >
          <RotateCcw className='size-3.5' />
          {t('Reset')}
        </Button>
      </div>

      {props.hasActiveFilters && (
        <Badge variant='secondary' className='mb-3'>
          {t('Filters active')}
        </Badge>
      )}

      <div className='space-y-1'>
        <GroupSection
          value={props.groupFilter}
          options={groupOptions}
          groupRatios={props.groupRatios}
          groupFamilies={props.groupFamilies}
          onChange={props.onGroupChange}
        />
        <FilterSection
          title={t('All Vendors')}
          value={props.vendorFilter}
          options={vendorOptions}
          onChange={props.onVendorChange}
        />
        <FilterSection
          title={t('Model Tags')}
          value={props.tagFilter}
          options={tagOptions}
          onChange={props.onTagChange}
        />
        <FilterSection
          title={t('Pricing Type')}
          value={props.quotaTypeFilter}
          options={quotaOptions}
          onChange={props.onQuotaTypeChange}
        />
        <FilterSection
          title={t('Endpoint Type')}
          value={props.endpointTypeFilter}
          options={endpointOptions}
          onChange={props.onEndpointTypeChange}
        />
      </div>
    </aside>
  )
}
