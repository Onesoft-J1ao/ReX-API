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
import { useInView } from 'motion/react'
import { type CSSProperties, type ReactNode, useRef } from 'react'

import { cn } from '@/lib/utils'

import { LINE_CLASSES } from './lines'

type LineSectionProps = {
  /**
   * This region's place in the diagram, counted from the first region the lines
   * enter. It picks which colour the rail carries here, so the diagram shifts
   * through its palette as the visitor descends instead of drawing the same
   * line five times.
   */
  index: number
  /** How many regions the diagram carries in total. */
  lineCount: number
  /** Pulled from the section's own contents so the row keeps its rhythm. */
  className?: string
  children: ReactNode
}

/**
 * One region of the running diagram.
 *
 * The diagram is a single rail in the page gutter that changes colour as it
 * descends, and each region wears a short tick and a node where it meets the
 * rail. Nothing is drawn across the content: the first version ran full-width
 * bands through every section, which put coloured bars over the capability grid
 * and the code sample and read as damage rather than as a diagram.
 *
 * The decorative layer is `pointer-events-none` and clipped to the region, so it
 * can never sit between the visitor and a link.
 */
export function LineSection(props: LineSectionProps) {
  const ref = useRef<HTMLDivElement>(null)
  // `margin` rather than `amount`: preset 2's regions are taller than a phone
  // viewport, and waiting for a full height would leave their nodes unlit.
  const shown = useInView(ref, { margin: '0px 0px -15% 0px', once: true })
  // The rail is one line; its colour advances with each region so the diagram
  // reads as one continuous run through the palette.
  const line = LINE_CLASSES[props.index % LINE_CLASSES.length]
  // A short tick reaching into the region, growing a little with depth so the
  // diagram opens outward without ever crossing the content column.
  const tickWidth = 14 + props.index * 6

  return (
    <div
      ref={ref}
      data-shown={shown}
      style={
        {
          '--p4-tick': `${tickWidth}px`,
        } as CSSProperties
      }
      className={cn('relative', props.className)}
    >
      <span
        aria-hidden='true'
        className={cn(
          'pointer-events-none absolute inset-y-0 left-0 hidden overflow-hidden md:block',
          line
        )}
      >
        {/* The rail: one continuous line down the gutter, this region's colour. */}
        <span className='absolute inset-y-0 left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch))] w-(--p4-track) bg-(--line) opacity-70 transition-colors duration-700' />
        {/* The node where the region meets the rail, and a short tick inward. */}
        <span className='absolute top-(--p4-rail) left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch))] h-[calc(var(--p4-track)_+_6px)] w-[calc(var(--p4-track)_+_6px)] -translate-y-1/2 bg-[#050607] ring-2 ring-[color:var(--line)] ring-inset' />
        <span className='absolute top-[calc(var(--p4-rail)_+_1px)] left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch)_+_var(--p4-track)_+_6px)] h-px w-(--p4-tick) bg-(--line) opacity-60' />
      </span>
      {props.children}
    </div>
  )
}
