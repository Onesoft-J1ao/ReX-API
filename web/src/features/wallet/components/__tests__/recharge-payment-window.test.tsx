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
import { render, screen } from '@testing-library/react'
import { describe, expect, test, vi } from 'vitest'

import { RechargeFormCard } from '../recharge-form-card'
import type { TopupInfo } from '../../types'

const BASE_INFO = {
  enable_online_topup: true,
  enable_stripe_topup: false,
  enable_redemption: false,
  min_topup: 1,
  stripe_min_topup: 0,
  amount_options: [10, 20, 50],
  discount: {},
  pay_methods: [],
} as TopupInfo

function renderCard(overrides: Partial<TopupInfo> = {}) {
  return render(
    <RechargeFormCard
      topupInfo={{ ...BASE_INFO, ...overrides }}
      presetAmounts={[]}
      selectedPreset={null}
      onSelectPreset={vi.fn()}
      topupAmount={10}
      onTopupAmountChange={vi.fn()}
      paymentAmount={10}
      calculating={false}
      onPaymentMethodSelect={vi.fn()}
      paymentLoading={null}
      redemptionCode=''
      onRedemptionCodeChange={vi.fn()}
      onRedeem={vi.fn()}
      redeeming={false}
      topupLink=''
      loading={false}
    />
  )
}

describe('recharge form card payment window', () => {
  test('keeps a scheduled-out method visible but disabled with its window', () => {
    renderCard({
      pay_methods: [
        {
          name: '支付宝(0费率禁投诉)',
          type: 'alipay',
          gateway: 'mpay-alipay',
          unavailable: 'true',
          available_from: '09:00',
          available_to: '22:00',
        },
      ],
    })

    const button = screen.getByRole('button', {
      name: /支付宝\(0费率禁投诉\)/,
    })
    expect(button).toBeDisabled()
    // 可用时间对用户可见，而不是只在 tooltip 里
    expect(button).toHaveTextContent('09:00 - 22:00')
  })

  test('leaves an in-window method selectable and unlabelled', () => {
    renderCard({
      pay_methods: [
        {
          name: '支付宝(0费率禁投诉)',
          type: 'alipay',
          gateway: 'mpay-alipay',
        },
      ],
    })

    const button = screen.getByRole('button', {
      name: '支付宝(0费率禁投诉)',
    })
    expect(button).not.toBeDisabled()
    expect(button).not.toHaveTextContent('09:00')
  })
})
