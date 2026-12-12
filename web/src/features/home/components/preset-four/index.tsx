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
import { useReducedMotion } from 'motion/react'
import { type ReactNode, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PublicLayout } from '@/components/layout'
import { Footer } from '@/components/layout/components/footer'
import { useStatus } from '@/hooks/use-status'
import { useSystemConfig } from '@/hooks/use-system-config'
import { useUnsplashBackground } from '@/hooks/use-unsplash-background'
import { pickLocalBackground } from '@/lib/local-backgrounds'
import { useAuthStore } from '@/stores/auth-store'

import { CapabilityGrid } from '../preset-two/capability-grid'
import { ClosingCta } from '../preset-two/closing-cta'
import { IntegrationSection } from '../preset-two/integration-section'
import { MetricsBand } from '../preset-two/metrics-band'
import { ProviderMarquee } from '../preset-two/provider-marquee'
import { PresetFourHero } from './hero'
import { LineSection } from './line-section'
import { ARRIVAL_MS, MAX_LINES } from './lines'

type SectionEntry = {
  id: string
  /** Takes the shared page context so the table can stay one flat list. */
  render: (context: PageContext) => ReactNode
}

type PageContext = {
  reduced: boolean
  baseUrl: string
  brandName: string
  isAuthenticated: boolean
  docsUrl: string
}

/**
 * The sections the running lines pass on their way down, in the order they
 * appear.
 *
 * These are preset 2's own sections, not a second set of blocks: the same
 * capability grid, metrics band, provider marquee, integration walkthrough and
 * closing card. Preset 3 adds the line diagram around them, so the page reads
 * as one design rather than a hero bolted onto a different one.
 */
const SECTIONS: SectionEntry[] = [
  {
    id: 'providers',
    render: (context) => <ProviderMarquee reduced={context.reduced} />,
  },
  {
    id: 'capabilities',
    render: (context) => <CapabilityGrid reduced={context.reduced} />,
  },
  {
    id: 'metrics',
    render: (context) => <MetricsBand reduced={context.reduced} />,
  },
  {
    id: 'integration',
    render: (context) => (
      <IntegrationSection baseUrl={context.baseUrl} reduced={context.reduced} />
    ),
  },
  {
    id: 'closing',
    render: (context) => (
      <ClosingCta
        brandName={context.brandName}
        isAuthenticated={context.isAuthenticated}
        docsUrl={context.docsUrl}
        reduced={context.reduced}
      />
    ),
  },
]

/**
 * Preset 2's page with a line diagram running through it: the hero opens the
 * diagram, a line per section leaves the endpoint, and each section is drawn
 * into by its own line as it scrolls in.
 *
 * Everything below the hero is preset 2's design unchanged, including its dark
 * surface and its own footer treatment, so the two presets stay recognisably
 * the same product.
 */
export function PresetFour() {
  const { i18n } = useTranslation()
  const { status } = useStatus()
  const { systemName, appearance, homepage } = useSystemConfig()
  const isAuthenticated = useAuthStore((state) => !!state.auth.user)
  const reduced = useReducedMotion() ?? false
  // An operator-set background wins, then Unsplash when a query is configured;
  // otherwise the bundled pool, fixed at mount so a re-render cannot swap it.
  const [localBackground] = useState(pickLocalBackground)
  const { image: unsplashImage, pending: unsplashPending } =
    useUnsplashBackground()
  const backgroundImage =
    appearance.backgroundImage ||
    unsplashImage ||
    (unsplashPending ? '' : localBackground)

  // No line leaves the endpoint before the request has reached it.
  const [arrived, setArrived] = useState(false)
  useEffect(() => {
    const timer = window.setTimeout(() => setArrived(true), reduced ? 0 : ARRIVAL_MS)
    return () => window.clearTimeout(timer)
  }, [reduced])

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
  const lineCount = Math.min(SECTIONS.length, MAX_LINES)
  const context: PageContext = {
    reduced,
    baseUrl: endpoint,
    brandName: systemName || 'New API',
    isAuthenticated,
    docsUrl,
  }

  return (
    <PublicLayout
      showMainContainer={false}
      headerProps={{ floating: true, animateFloatingEntrance: true }}
    >
      <div
        data-script={script}
        data-motion-mode={reduced ? 'reduced' : 'full'}
        className='preset-four relative min-h-svh overflow-x-clip bg-[#050607] text-white'
      >
        <main className='relative z-10'>
          <section className='relative isolate mx-auto overflow-hidden px-5 pt-28 pb-5 sm:px-8 sm:pt-32'>
            {/* Preset 2's backdrop, kept so the hero is not a separate scene. */}
            <div
              aria-hidden='true'
              className='absolute inset-0 -z-10 bg-cover bg-center bg-no-repeat'
              style={{
                backgroundImage: backgroundImage
                  ? `url(${JSON.stringify(backgroundImage)})`
                  : undefined,
              }}
            />
            {/* Preset 2's own two layers, and no more: stacking a third dark
                gradient on top of these turned the whole hero grey. */}
            <div
              aria-hidden='true'
              className='absolute inset-0 -z-10 bg-[#10181e]/55'
            />
            <div
              aria-hidden='true'
              className='absolute inset-0 -z-10 bg-[linear-gradient(to_bottom,transparent_50%,rgba(5,6,7,0.35)_72%,rgba(5,6,7,0.85)_90%,#050607_100%)]'
            />
            <PresetFourHero
              titleMode={homepage.presetTitleMode}
              isAuthenticated={isAuthenticated}
              docsUrl={docsUrl}
              slaText={homepage.presetSlaEnabled ? homepage.presetSlaText : ''}
              endpoint={endpoint}
              lineCount={arrived ? lineCount : 0}
            >
              <div className='pb-10 md:pb-12' />
            </PresetFourHero>
          </section>

          {SECTIONS.slice(0, lineCount).map((section, index) => (
            <LineSection key={section.id} index={index} lineCount={lineCount}>
              {section.render(context)}
            </LineSection>
          ))}
        </main>
        <Footer className='relative border-white/10 bg-[#0d151b] text-white [&_*]:border-white/10 [&_a]:text-white/55 [&_a:hover]:text-white [&_span]:text-white/40' />
      </div>
    </PublicLayout>
  )
}
