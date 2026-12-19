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
import type { ChannelAffinitySettings } from '../general/channel-affinity/types'
import type { SecuritySettings } from '../types'

export type RetrySettings = {
  RetryTimes: number
  AutomaticRetryStatusCodes: string
}
export type HealthSettings = {
  ChannelDisableThreshold: string
  AutomaticDisableChannelEnabled: boolean
  AutomaticEnableChannelEnabled: boolean
  ChannelAutoStatusEmailEnabled: boolean
  AutomaticDisableKeywords: string
  AutomaticDisableStatusCodes: string
  'monitor_setting.auto_test_channel_enabled': boolean
  'monitor_setting.auto_test_channel_minutes': number
  'monitor_setting.channel_test_concurrency': number
  'monitor_setting.channel_test_mode':
    | 'scheduled_all'
    | 'auto_ban_only'
    | 'passive_recovery'
}
export type FilteringSettings = Pick<
  SecuritySettings,
  'CheckSensitiveEnabled' | 'CheckSensitiveOnPromptEnabled' | 'SensitiveWords'
>
export type PromptInjectionSettings = {
  'prompt_setting.enabled': boolean
  'prompt_setting.prompt': string
  'prompt_setting.groups': string
  'prompt_setting.group_prompts': string
}

export type ModelRewriteSettings = {
  'model_rewrite_setting.enabled': boolean
  'model_rewrite_setting.return_requested_model': boolean
  'model_rewrite_setting.rules': string
}

export type NewUserNoticeSettings = {
  'new_user_notice_setting.enabled': boolean
  'new_user_notice_setting.max_age_days': number
  'new_user_notice_setting.title': string
  'new_user_notice_setting.content': string
  'new_user_notice_setting.link_url': string
  'new_user_notice_setting.link_text': string
}

export type RequestPolicySettings = RetrySettings &
  HealthSettings &
  FilteringSettings &
  Pick<ChannelAffinitySettings, keyof ChannelAffinitySettings> &
  PromptInjectionSettings &
  ModelRewriteSettings &
  NewUserNoticeSettings

export const defaultRequestPolicySettings: RequestPolicySettings = {
  RetryTimes: 0,
  AutomaticRetryStatusCodes:
    '100-199,300-399,401-407,409-499,500-503,505-523,525-599',
  ChannelDisableThreshold: '',
  AutomaticDisableChannelEnabled: false,
  AutomaticEnableChannelEnabled: false,
  ChannelAutoStatusEmailEnabled: true,
  AutomaticDisableKeywords: '',
  AutomaticDisableStatusCodes: '401',
  'monitor_setting.auto_test_channel_enabled': false,
  'monitor_setting.auto_test_channel_minutes': 10,
  'monitor_setting.channel_test_concurrency': 1,
  'monitor_setting.channel_test_mode': 'scheduled_all',
  'channel_affinity_setting.enabled': false,
  'channel_affinity_setting.session_mode': '',
  'channel_affinity_setting.switch_on_success': true,
  'channel_affinity_setting.keep_on_channel_disabled': false,
  'channel_affinity_setting.max_entries': 100000,
  'channel_affinity_setting.default_ttl_seconds': 3600,
  'channel_affinity_setting.rules': '[]',
  CheckSensitiveEnabled: false,
  CheckSensitiveOnPromptEnabled: false,
  SensitiveWords: '',
  'prompt_setting.enabled': false,
  'prompt_setting.prompt': '',
  'prompt_setting.groups': '',
  'prompt_setting.group_prompts': '[]',
  'model_rewrite_setting.enabled': false,
  'model_rewrite_setting.return_requested_model': false,
  'model_rewrite_setting.rules': '[]',
  'new_user_notice_setting.enabled': false,
  'new_user_notice_setting.max_age_days': 7,
  'new_user_notice_setting.title': '新用户专享',
  'new_user_notice_setting.content': '',
  'new_user_notice_setting.link_url': '/wallet',
  'new_user_notice_setting.link_text': '查看 DS 2 元套餐',
}
