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
import { createSectionRegistry } from '../utils/section-registry'
import { ChannelHealthSection } from './channel-health-section'
import type { RequestPolicySettings } from './defaults'
import { ModelRewriteSection } from './model-rewrite-section'
import { NewUserNoticeSection } from './new-user-notice-section'
import { PromptInjectionSection } from './prompt-injection-section'
import { RequestChecksSection } from './request-checks-section'
import { RoutingPolicySection } from './routing-section'

const POLICY_SECTIONS = [
  {
    id: 'filtering',
    titleKey: 'Request checks',
    build: (settings: RequestPolicySettings) => (
      <RequestChecksSection
        defaultValues={{
          CheckSensitiveEnabled: settings.CheckSensitiveEnabled,
          CheckSensitiveOnPromptEnabled: settings.CheckSensitiveOnPromptEnabled,
          SensitiveWords: settings.SensitiveWords,
        }}
      />
    ),
  },
  {
    id: 'routing',
    titleKey: 'Sessions and retries',
    build: () => <RoutingPolicySection />,
  },
  {
    id: 'prompt',
    titleKey: 'Prompt Injection',
    build: (settings: RequestPolicySettings) => (
      <PromptInjectionSection
        defaultValues={{
          'prompt_setting.enabled': settings['prompt_setting.enabled'],
          'prompt_setting.prompt': settings['prompt_setting.prompt'],
          'prompt_setting.groups': settings['prompt_setting.groups'],
          'prompt_setting.group_prompts':
            settings['prompt_setting.group_prompts'],
        }}
      />
    ),
  },
  {
    id: 'model-rewrite',
    titleKey: 'Model Name Rewrite',
    build: (settings: RequestPolicySettings) => (
      <ModelRewriteSection
        defaultValues={{
          'model_rewrite_setting.enabled': settings['model_rewrite_setting.enabled'],
          'model_rewrite_setting.return_requested_model':
            settings['model_rewrite_setting.return_requested_model'],
          'model_rewrite_setting.rules': settings['model_rewrite_setting.rules'],
        }}
      />
    ),
  },
  {
    id: 'new-user-notice',
    titleKey: 'New User Notice',
    build: (settings: RequestPolicySettings) => (
      <NewUserNoticeSection
        defaultValues={{
          'new_user_notice_setting.enabled':
            settings['new_user_notice_setting.enabled'],
          'new_user_notice_setting.max_age_days':
            settings['new_user_notice_setting.max_age_days'],
          'new_user_notice_setting.title':
            settings['new_user_notice_setting.title'],
          'new_user_notice_setting.content':
            settings['new_user_notice_setting.content'],
          'new_user_notice_setting.link_url':
            settings['new_user_notice_setting.link_url'],
          'new_user_notice_setting.link_text':
            settings['new_user_notice_setting.link_text'],
        }}
      />
    ),
  },
  {
    id: 'health',
    titleKey: 'Channel health',
    build: (settings: RequestPolicySettings) => (
      <ChannelHealthSection defaultValues={settings} />
    ),
  },
] as const

export type PolicySectionId = (typeof POLICY_SECTIONS)[number]['id']
const registry = createSectionRegistry<PolicySectionId, RequestPolicySettings>({
  sections: POLICY_SECTIONS,
  defaultSection: 'routing',
  basePath: '/system-settings/request-policies',
  urlStyle: 'path',
})
export const POLICY_SECTION_IDS = registry.sectionIds
export const getPolicySectionNavItems = registry.getSectionNavItems
export const getPolicySectionContent = registry.getSectionContent
export const getPolicySectionMeta = registry.getSectionMeta
