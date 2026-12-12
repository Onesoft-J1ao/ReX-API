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

import { LINE_CLASSES, TRACK_CLASS } from './lines'

type LineSectionProps = {
  /**
   * This region's place in the diagram, counted from the first region the lines
   * enter. It decides which line turns in here, how deep its rail sits, and how
   * far the waiting bundle has drifted by now.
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
 * The bundle keeps falling in the page gutter and fans outward as it descends,
 * and this region's own line peels out of it: it turns into the row, runs the
 * full width of the region as a band of colour, and drops a short stub at the
 * far end. That band is what makes the diagram read as reaching every region
 * rather than stopping at the first — the deeper the page, the further out the
 * waiting lines have drifted, so the whole column of content is enclosed by the
 * time the last line turns in.
 */
export function LineSection(props: LineSectionProps) {
  const ref = useRef<HTMLDivElement>(null)
  // `margin` rather than `amount`: preset 2's regions are taller than a phone
  // viewport, and waiting for a full height would leave their lines stuck in the
  // gutter forever.
  const shown = useInView(ref, { margin: '0px 0px -15% 0px', once: true })
  const isLast = props.index >= props.lineCount - 1
  // Every waiting line drifts further out as the page descends, which is what
  // spreads the bundle across the width instead of keeping it in one column.
  const drift = props.index * 10

  return (
    <div
      ref={ref}
      data-shown={shown}
      style={
        {
          '--p4-row': props.index,
          '--p4-drift': `${drift}px`,
          // Each region's band sits a little deeper than the one above it, so
          // the lines distribute down the page as well as across it.
          '--p4-band': `calc(var(--p4-rail) + ${props.index * 7}px)`,
        } as CSSProperties
      }
      className={cn(
        // The gutter belongs to the line track; a region's own px-5 sm:px-8
        // already keeps its content clear of it.
        'relative',
        props.className
      )}
    >
      {/* The bundle that has not reached its own region yet, drifting outward. */}
      {LINE_CLASSES.slice(props.index + 1, props.lineCount).map((line, offset) => (
        <span
          key={line}
          aria-hidden='true'
          className={cn(
            TRACK_CLASS,
            line,
            'p4-pass top-0 bottom-0 -z-10 hidden md:block'
          )}
          style={{
            transform: `translateX(calc(${offset + 1} * ${drift}px))`,
          }}
        />
      ))}

      {/* This region's line turning out of the bundle... */}
      <span
        aria-hidden='true'
        className='p4-bend absolute top-0 left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch)_+_var(--p4-drift))] hidden h-[calc(var(--p4-band)_+_var(--p4-track))] w-(--p4-turn) overflow-hidden md:block'
      >
        <span className='p4-bend-line absolute inset-0 rounded-bl-[var(--p4-turn)] border-b-[length:var(--p4-track)] border-l-[length:var(--p4-track)] border-[color:var(--line)]' />
      </span>

      {/* ...and running the full width of the region once it is in. */}
      <span
        aria-hidden='true'
        className={cn(
          'p4-rail absolute top-(--p4-band) left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch)_+_var(--p4-drift)_+_var(--p4-turn))] hidden h-(--p4-track) bg-(--line) md:block',
          LINE_CLASSES[props.index]
        )}
        style={{ right: `calc(var(--p4-turn) * ${props.index + 1})` }}
      />

      {/* A short drop at the far end, so the band reads as framing the region
          rather than as a rule drawn through it. */}
      <span
        aria-hidden='true'
        className={cn(
          'p4-end absolute top-(--p4-band) hidden h-6 w-(--p4-track) bg-(--line) md:block',
          LINE_CLASSES[props.index]
        )}
        style={{ right: `calc(var(--p4-turn) * ${props.index + 1})` }}
      />

      {/* The last region closes the diagram instead of dropping again. */}
      {isLast ? (
        <span
          aria-hidden='true'
          className={cn(
            'p4-end absolute top-[calc(var(--p4-band)_-_4px)] hidden size-[calc(var(--p4-track)_+_8px)] border-2 bg-[#050607] md:block',
            LINE_CLASSES[props.index]
          )}
          style={{
            borderColor: 'var(--line)',
            right: `calc(var(--p4-turn) * ${props.index + 1} + var(--p4-track))`,
          }}
        />
      ) : null}

      {props.children}
    </div>
  )
}
