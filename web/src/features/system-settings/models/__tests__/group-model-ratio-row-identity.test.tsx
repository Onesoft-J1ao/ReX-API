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
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { useState } from 'react'
import { describe, expect, test, vi } from 'vitest'

import {
  GroupModelRatioEditor,
  type GroupModelRatioData,
} from '../group-model-ratio-editor'

const initialValue: GroupModelRatioData = {
  ratio: { 'group-one': { modelA: 1.5, modelB: 2 } },
  completion: { 'group-one': { modelA: 4 } },
  cache: {},
}

function ControlledEditor(props: {
  onChange?: (v: GroupModelRatioData) => void
}) {
  const [value, setValue] = useState(initialValue)
  return (
    <GroupModelRatioEditor
      value={value}
      groupOptions={['group-one']}
      modelOptions={['modelA', 'modelB']}
      onChange={(next) => {
        setValue(next)
        props.onChange?.(next)
      }}
    />
  )
}

describe('GroupModelRatioEditor', () => {
  test('keeps the edited row mounted and focused while its value round-trips through the parent', async () => {
    const onChange = vi.fn()
    render(<ControlledEditor onChange={onChange} />)

    // Expand the group so its rows render.
    fireEvent.click(screen.getByRole('button', { name: 'Details' }))

    const ratioInputs = await screen.findAllByDisplayValue('1.5')
    const input = ratioInputs[0]
    input.focus()
    fireEvent.change(input, { target: { value: '1.7' } })

    await waitFor(() => expect(onChange).toHaveBeenCalled())
    // The element the user is typing in must survive the value round-trip; a
    // counter-derived key remounted it and dropped focus on every keystroke.
    expect(document.activeElement).toBe(input)
  })
})
