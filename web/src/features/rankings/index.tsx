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
import { useNavigate, useSearch } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { PublicLayout } from '@/components/layout'
import { PageTransition } from '@/components/page-transition'
import { Skeleton } from '@/components/ui/skeleton'
import { useQuery } from '@tanstack/react-query'

import { usePricingData } from '@/features/pricing/hooks/use-pricing-data'
import { cheapestGroupForModel } from '@/features/pricing/lib/group-families'
import { useIsAdmin } from '@/hooks/use-admin'
import { statusQueryOptions } from '@/lib/status-query'

import {
  MarketShareSection,
  ModelsSection,
  PulseSection,
  RankingsHero,
  UserLeaderboard,
} from './components'
import { useRankings, useUserRankings } from './hooks/use-rankings'
import type { RankingPeriod, RankingScope, RankingsView } from './types'

const VALID_PERIODS = new Set<RankingPeriod>(['today', 'week', 'month', 'year'])

export function Rankings() {
  const { t } = useTranslation()
  const search = useSearch({ from: '/rankings/' })
  const navigate = useNavigate()

  const period: RankingPeriod = VALID_PERIODS.has(
    search.period as RankingPeriod
  )
    ? (search.period as RankingPeriod)
    : 'week'
  const isAdmin = useIsAdmin()
  const status = useQuery(statusQueryOptions)
  // The users tab only exists when the operator published it. An admin can
  // still open it, because the leaderboard is also the reconciliation view for
  // who is actually consuming quota.
  const userViewVisible =
    (status.data?.data as Record<string, unknown> | undefined)
      ?.rankings_user_view_visible === true || isAdmin
  const view: RankingsView =
    search.view === 'users' && userViewVisible ? 'users' : 'models'
  const scope: RankingScope = isAdmin && search.scope === 'organic' ? 'organic' : 'all'

  const rankingsQuery = useRankings(period, view === 'models', scope)
  const userRankingsQuery = useUserRankings(period, view === 'users')
  const snapshot = rankingsQuery.data?.data
  const userSnapshot = userRankingsQuery.data?.data

  // The leaderboard itself carries no group information: it reports usage, not
  // availability. The model square already publishes each model's groups and
  // the per-group ratio, so a click can land on the cheapest group the visitor
  // can actually use instead of an unfiltered list.
  const { models: pricingModels, groupRatio } = usePricingData(
    view === 'models'
  )
  const cheapestGroups = useMemo(() => {
    const byName = new Map(
      pricingModels.map((model) => [
        model.model_name,
        model.enable_groups as string[] | undefined,
      ])
    )
    const resolved: Record<string, string> = {}
    for (const [name, groups] of byName) {
      const cheapest = cheapestGroupForModel(groups, groupRatio)
      if (cheapest) resolved[name] = cheapest
    }
    return resolved
  }, [pricingModels, groupRatio])

  const handlePeriodChange = (next: RankingPeriod) => {
    navigate({
      to: '/rankings',
      search: { period: next, view, scope },
    })
  }

  const handleScopeChange = (next: RankingScope) => {
    navigate({
      to: '/rankings',
      search: { period, view, scope: next },
    })
  }

  const handleViewChange = (next: RankingsView) => {
    navigate({
      to: '/rankings',
      search: { period, view: next, scope },
    })
  }

  let content: ReactNode
  if (view === 'models') {
    if (rankingsQuery.isLoading) {
      content = <RankingsLoading />
    } else if (!snapshot) {
      content = (
        <RankingsError
          message={
            rankingsQuery.error instanceof Error
              ? rankingsQuery.error.message
              : t('Unable to load rankings data')
          }
        />
      )
    } else {
      content = (
        <>
          <ModelsSection
            history={snapshot.models_history}
            rows={snapshot.models}
            period={period}
            cheapestGroups={cheapestGroups}
          />

          <MarketShareSection
            history={snapshot.vendor_share_history}
            rows={snapshot.vendors}
            period={period}
          />

          <PulseSection
            movers={snapshot.top_movers}
            droppers={snapshot.top_droppers}
          />
        </>
      )
    }
  } else if (userRankingsQuery.isLoading) {
    content = <UserRankingsLoading />
  } else if (!userSnapshot) {
    content = (
      <RankingsError
        message={
          userRankingsQuery.error instanceof Error
            ? userRankingsQuery.error.message
            : t('Unable to load rankings data')
        }
      />
    )
  } else {
    content = (
      <UserLeaderboard
        byQuota={userSnapshot.by_quota}
        byTokens={userSnapshot.by_tokens}
        period={period}
      />
    )
  }

  return (
    <PublicLayout showMainContainer={false} backgroundMode='hero'>
      <div className='relative'>
        <PageTransition className='relative mx-auto w-full max-w-[1280px] space-y-8 px-3 pt-16 pb-10 sm:px-6 sm:pt-20 sm:pb-12 xl:px-8'>
          <RankingsHero
            period={period}
            onPeriodChange={handlePeriodChange}
            view={view}
            onViewChange={handleViewChange}
            userViewVisible={userViewVisible}
            scope={scope}
            onScopeChange={isAdmin ? handleScopeChange : undefined}
          />

          {content}
        </PageTransition>
      </div>
    </PublicLayout>
  )
}

function RankingsLoading() {
  return (
    <div className='space-y-6'>
      <Skeleton className='h-[420px] w-full rounded-xl' />
      <Skeleton className='h-[360px] w-full rounded-xl' />
      <Skeleton className='h-[180px] w-full rounded-xl' />
    </div>
  )
}

function UserRankingsLoading() {
  return (
    <div className='grid gap-6 md:grid-cols-2'>
      <Skeleton className='h-[420px] w-full rounded-xl' />
      <Skeleton className='h-[420px] w-full rounded-xl' />
    </div>
  )
}

function RankingsError(props: { message: string }) {
  const { t } = useTranslation()
  return (
    <div className='bg-card rounded-xl border border-dashed px-6 py-12 text-center'>
      <h2 className='text-foreground text-sm font-semibold'>
        {t('Unable to load rankings')}
      </h2>
      <p className='text-muted-foreground mx-auto mt-2 max-w-md text-sm'>
        {props.message}
      </p>
    </div>
  )
}
