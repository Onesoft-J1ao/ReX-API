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
import { type ReactNode, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PublicLayout } from '@/components/layout'
import { Footer } from '@/components/layout/components/footer'
import { useStatus } from '@/hooks/use-status'
import { useSystemConfig } from '@/hooks/use-system-config'
import { useAuthStore } from '@/stores/auth-store'

import { CTA } from '../sections/cta'
import { Features } from '../sections/features'
import { HowItWorks } from '../sections/how-it-works'
import { Stats } from '../sections/stats'
import { PresetFourHero } from './hero'
import { LineSection } from './line-section'
import { ARRIVAL_MS, MAX_LINES } from './lines'

/**
 * The sections the running lines pass on their way down, in the order they
 * appear. Each entry gets one line of its own, so the diagram never has to sum
 * any of them up; the array is the single place that decides both order and
 * how many lines leave the endpoint.
 */
type SectionEntry = {
  id: string
  /** Takes the auth state so `CTA` can branch without a second table. */
  render: (isAuthenticated: boolean) => ReactNode
}

const SECTIONS: SectionEntry[] = [
  { id: 'stats', render: () => <Stats /> },
  { id: 'features', render: () => <Features /> },
  { id: 'how-it-works', render: () => <HowItWorks /> },
  {
    id: 'cta',
    render: (isAuthenticated) => <CTA isAuthenticated={isAuthenticated} />,
  },
]

/**
 * The homepage as one continuous line diagram: this deployment's own hero
 * opens the page, a line per section leaves the endpoint, and every section is
 * drawn into by its own line as the visitor scrolls.
 *
 * The sections themselves are the ordinary ones, unchanged; the diagram is
 * additive so a deployment that switches to this preset keeps the copy and the
 * data it already had.
 */
export function PresetFour() {
  const { i18n } = useTranslation()
  const { status } = useStatus()
  const { homepage } = useSystemConfig()
  const isAuthenticated = useAuthStore((state) => !!state.auth.user)
  // No line leaves the endpoint before the request has reached it.
  const [arrived, setArrived] = useState(false)
  useEffect(() => {
    const reduced = globalThis.matchMedia?.(
      '(prefers-reduced-motion: reduce)'
    )?.matches
    const timer = window.setTimeout(
      () => setArrived(true),
      reduced ? 0 : ARRIVAL_MS
    )
    return () => window.clearTimeout(timer)
  }, [])

  const docsUrl =
    (status?.docs_link as string | undefined) || 'https://docs.newapi.pro'
  const configuredServerAddress =
    typeof status?.server_address === 'string'
      ? status.server_address.trim().replace(/\/+$/, '')
      : ''
  const origin = configuredServerAddress || globalThis.location.origin
  const endpoint = `${origin}/v1`
  const script = /^(zh|ja)/i.test(i18n.resolvedLanguage || i18n.language)
    ? 'cjk'
    : 'latin'

  // More sections than lines would have to be summed up, and a bundle that
  // stops early reads as a page that lost its place. Sections are drawn only up
  // to the line count so the diagram always resolves.
  const lineCount = Math.min(SECTIONS.length, MAX_LINES)

  return (
    <PublicLayout showMainContainer={false}>
      <div data-script={script} className='preset-four font-public-sans'>
        <main>
          <PresetFourHero
            titleMode={homepage.presetTitleMode}
            isAuthenticated={isAuthenticated}
            docsUrl={docsUrl}
            slaText={homepage.presetSlaEnabled ? homepage.presetSlaText : ''}
            endpoint={endpoint}
            lineCount={arrived ? lineCount : 0}
          >
            {/* Occupies the slot the first section's line turns out of, so the
                hero and the first row share one rhythm. */}
            <div className='pb-10 md:pb-12' />
          </PresetFourHero>

          <div className='mx-auto max-w-7xl px-4 md:px-6'>
            {SECTIONS.slice(0, lineCount).map((section, index) => (
              <LineSection key={section.id} index={index} lineCount={lineCount}>
                {section.render(isAuthenticated)}
              </LineSection>
            ))}
          </div>
        </main>
        <Footer />
      </div>
    </PublicLayout>
  )
}