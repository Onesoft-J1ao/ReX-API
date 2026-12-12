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
import { ArrowRight, BookOpen } from 'lucide-react'
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

type PresetFourActionsProps = {
  isAuthenticated: boolean
  docsUrl: string
  className?: string
}

/**
 * The hero's entry points, in preset 2's dark treatment: the primary button
 * carries the light surface the rest of that page uses, and the outlines sit on
 * white at low opacity instead of the theme's border colour.
 */
export function PresetFourActions(props: PresetFourActionsProps) {
  const { t } = useTranslation()
  const isExternalDocs = props.docsUrl.startsWith('http')

  return (
    <div className={props.className}>
      <div className='flex flex-wrap items-center gap-3'>
        <Button
          className='group h-11 rounded-lg bg-white px-5 text-sm font-semibold text-[#050607] hover:bg-white/90'
          render={<Link to={props.isAuthenticated ? '/dashboard' : '/sign-up'} />}
        >
          {t(props.isAuthenticated ? 'Go to Dashboard' : 'Get Started')}
          <ArrowRight className='ml-2 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
        </Button>
        <Button
          variant='outline'
          className='h-11 rounded-lg border-white/20 bg-white/[0.04] px-5 text-sm font-medium text-white/85 hover:border-white/45 hover:bg-white/[0.1] hover:text-white'
          render={<Link to='/pricing' />}
        >
          {t('View Pricing')}
        </Button>
        <Button
          variant='outline'
          className='group h-11 rounded-lg border-white/20 bg-white/[0.04] px-5 text-sm font-medium text-white/85 hover:border-white/45 hover:bg-white/[0.1] hover:text-white'
          render={
            isExternalDocs ? (
              <a
                href={props.docsUrl}
                target='_blank'
                rel='noopener noreferrer'
              />
            ) : (
              <Link to={props.docsUrl} />
            )
          }
        >
          <BookOpen className='mr-2 size-4 text-white/65 transition-colors group-hover:text-white' />
          {t('Docs')}
        </Button>
      </div>
    </div>
  )
}
