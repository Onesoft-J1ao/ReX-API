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
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'

import { AuthTrustStrip } from './components/auth-trust-strip'

/**
 * The site's third sign-in layout: the form on a plain surface, with no frosted
 * panel and no background photograph.
 *
 * The other two layouts both answer the same question the same way — put the
 * form on a translucent card so a background image shows through. That reads as
 * soft, and on a large photo it reads as busy: the card has to stay legible over
 * whatever is behind it, so its blur and opacity fight the image. This layout
 * stops having that problem instead of tuning it: there is nothing behind the
 * form, so the only contrast left to manage is text against surface, and the
 * business of the page drops away.
 *
 * Everything here is drawn from theme tokens rather than fixed colours, so it
 * follows the operator's preset and light/dark like the rest of the app, and it
 * keeps the same brand mark, trust strip and legal links as the other layouts so
 * the page is recognisably the same site.
 */
export function SteveAuthLayout({ children }: { children: React.ReactNode }) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()

  return (
    <div
      className='bg-background relative isolate grid min-h-svh max-w-none'
      data-auth-layout='steve'
      aria-label={systemName}
    >
      <Link
        to='/'
        className='absolute top-4 left-4 z-10 flex items-center gap-2 transition-opacity hover:opacity-80 sm:top-8 sm:left-8'
      >
        <div className='relative h-8 min-w-8'>
          {loading ? (
            <Skeleton className='absolute inset-0 rounded-md' />
          ) : (
            <img
              src={logo}
              alt={t('Logo')}
              className='h-8 w-auto max-w-[9rem] rounded-md object-contain'
            />
          )}
        </div>
        {loading ? (
          <Skeleton className='h-6 w-24' />
        ) : (
          <h1 className='text-xl font-medium'>{systemName}</h1>
        )}
      </Link>

      {/* A hairline rule rather than a card edge: the form is separated by the
          line, not by a surface the eye has to read as a panel. */}
      <div className='container flex items-center pt-16 sm:pt-0'>
        <div className='mx-auto flex w-full flex-col justify-center px-4 py-8 sm:w-[440px] sm:p-8'>
          <div className='border-border border-t pt-8'>{children}</div>
          <AuthTrustStrip className='pt-4' />
        </div>
      </div>
    </div>
  )
}
