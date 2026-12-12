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
   * This section's place in the diagram, counted from the first section the
   * lines enter. It sets how long the line has left to travel and which line
   * turns out of the margin here, so sections must keep their order.
   */
  index: number
  /** How many sections the diagram carries in total. */
  lineCount: number
  /** Pulled from the section's own contents so the row keeps its rhythm. */
  className?: string
  children: ReactNode
}

/**
 * One row of the running diagram: the lines still on their way down pass by in
 * the margin, and this section's own line turns out of the margin, runs along
 * the row and ends in a mark.
 *
 * The row reports when it has opened so the next row can start its turn; that
 * is what makes the bundle arrive section by section instead of all at once.
 */
export function LineSection(props: LineSectionProps) {
  const ref = useRef<HTMLDivElement>(null)
  // `margin` rather than `amount`: a tall section may never fit the viewport,
  // and waiting for it to would leave its line stuck at the margin forever.
  const shown = useInView(ref, { margin: '0px 0px -15% 0px', once: true })
  const isLast = props.index >= props.lineCount - 1

  return (
    <div
      ref={ref}
      data-shown={shown}
      style={{ '--p4-row': props.index } as CSSProperties}
      className={cn(
        // The gutter is the line track's home; a section's own px-5 sm:px-8
        // already keeps its content clear of it.
        'relative',
        props.className
      )}
    >
      {/* The lines that have not reached their own section yet keep falling. */}
      {LINE_CLASSES.slice(props.index + 1, props.lineCount).map((line) => (
        <span
          key={line}
          aria-hidden='true'
          className={cn(
            TRACK_CLASS,
            line,
            'p4-pass top-0 bottom-0 -z-10 hidden md:block'
          )}
        />
      ))}

      {/* This section's line: down the margin, a turn, then along the row. */}
      <span
        aria-hidden='true'
        className='p4-bend absolute top-0 left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch))] hidden h-[calc(var(--p4-rail)_+_var(--p4-track))] w-(--p4-turn) overflow-hidden md:block'
      >
        <span className='p4-bend-line absolute inset-0 rounded-bl-[var(--p4-turn)] border-b-[length:var(--p4-track)] border-l-[length:var(--p4-track)] border-[color:var(--line)]' />
      </span>
      <span
        aria-hidden='true'
        className={cn(
          'p4-rail absolute top-(--p4-rail) right-0 left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch)_+_var(--p4-turn))] hidden h-(--p4-track) bg-(--line) md:block',
          LINE_CLASSES[props.index]
        )}
      />
      <span
        aria-hidden='true'
        className={cn(
          'p4-end absolute top-[calc(var(--p4-rail)_-_4px)] right-0 hidden h-[calc(var(--p4-track)_+_8px)] w-(--p4-track) bg-(--line) md:block',
          LINE_CLASSES[props.index]
        )}
      />

      {/* The last line stops here instead of running to the page edge. */}
      {isLast && (
        <span
          aria-hidden='true'
          className={cn(
            'p4-end absolute top-[calc(var(--p4-rail)_+_var(--p4-track)_+_6px)] left-[calc(var(--p4-x)_-_var(--slot)_*_var(--p4-pitch)_-_6px)] hidden size-3 border-2 bg-background md:block',
            LINE_CLASSES[props.index]
          )}
          style={{ borderColor: 'var(--line)' }}
        />
      )}

      {props.children}
    </div>
  )
}
