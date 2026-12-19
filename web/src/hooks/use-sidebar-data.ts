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
import {
  Activity,
  Box,
  ClipboardList,
  FileSearch,
  CreditCard,
  Download,
  ExternalLink,
  FileText,
  FlaskConical,
  Key,
  LayoutDashboard,
  ListTodo,
  MessageSquare,
  PlugZap,
  Radio,
  Tags,
  RotateCcw,
  ServerCog,
  Settings,
  ShieldCheck,
  Ticket,
  User,
  UserPlus,
  Users,
  Wallet,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { SidebarData } from '@/components/layout/types'
import { useStatus } from '@/hooks/use-status'
import { getCustomTabIcon, parseCustomTabs } from '@/lib/custom-tabs'
import { parseSidebarAdminLinksFromStatus } from '@/lib/nav-modules'
import { ROLE } from '@/lib/roles'

/**
 * Root navigation groups for the application sidebar.
 *
 * These are shown when the URL does not match any nested sidebar view
 * registered in `layout/lib/sidebar-view-registry.ts`.
 */
export function useSidebarData(): SidebarData {
  const { t } = useTranslation()
  const { status } = useStatus()
  const customTabs = parseCustomTabs(status?.custom_tabs)

  const customItems = (category: string) =>
    customTabs
      .filter((tab) => tab.category === category)
      .map((tab) => ({
        title: tab.label,
        url: tab.external ? tab.url : `/custom-tab/${tab.id}`,
        icon: getCustomTabIcon(tab.icon),
        external: tab.external,
      }))

  // External tools the operator runs outside this console. Deliberately read
  // from configuration rather than written here: the addresses are
  // deployment-specific, so a hardcoded one would leak one deployment's
  // internal host into every other.
  const adminLinks = parseSidebarAdminLinksFromStatus(
    status as Record<string, unknown> | null
  )

  return {
    navGroups: [
      {
        id: 'chat',
        title: t('Chat'),
        items: [
          {
            title: t('Playground'),
            url: '/playground',
            icon: FlaskConical,
          },
          {
            title: t('Chat'),
            icon: MessageSquare,
            type: 'chat-presets',
          },
          ...customItems('chat'),
        ],
      },
      {
        id: 'general',
        title: t('General'),
        items: [
          {
            title: t('Overview'),
            url: '/dashboard/overview',
            icon: Activity,
          },
          {
            // One entry on purpose. The relay-traffic view (/status/perf) and
            // the probe view (/status) showed the same models with the same
            // latency and availability numbers, so only the merged page is
            // linked; /status/perf redirects here.
            title: t('Channel Status'),
            url: '/status',
            icon: Radio,
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Dashboard'),
            url: '/dashboard/models',
            icon: LayoutDashboard,
          },
          {
            title: t('API Keys'),
            url: '/keys',
            icon: Key,
          },
          {
            title: t('Usage Logs'),
            url: '/usage-logs/common',
            icon: FileText,
          },
          {
            title: t('Audit Logs'),
            url: '/usage-logs/audit',
            icon: ClipboardList,
            // The audit trail records the operator's address and every
            // account's sign-in history. Ordinary users do not need it, and
            // exposing it republishes the operator's own address.
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Content Review'),
            url: '/content-review',
            icon: FileSearch,
            // Captured request/reply bodies are personal data reviewed by
            // operators; a regular user must never reach this page.
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Task Logs'),
            url: '/usage-logs/task',
            activeUrls: ['/usage-logs/drawing'],
            configUrls: ['/usage-logs/drawing', '/usage-logs/task'],
            icon: ListTodo,
          },
          ...customItems('general'),
        ],
      },
      {
        id: 'detection',
        title: t('Detection'),
        items: [
          {
            // Static gallery of model-generated HTML animations. The page is
            // served by nginx at /detection/ (outside the SPA), so it opens in
            // a new tab and stays readable even when the API is degraded.
            title: t('Detection Results'),
            url: '/detection/',
            icon: FlaskConical,
            external: true,
          },
        ],
      },
      {
        id: 'personal',
        title: t('Personal'),
        items: [
          {
            title: t('Wallet'),
            url: '/wallet',
            icon: Wallet,
          },
          {
            title: t('Profile'),
            url: '/profile',
            icon: User,
          },
          {
            title: t('Security & Access'),
            url: '/security',
            icon: ShieldCheck,
          },
          ...customItems('personal'),
        ],
      },
      {
        id: 'resources',
        title: t('Resources'),
        items: [
          {
            title: t('Tool Downloads'),
            url: '/downloads',
            icon: Download,
          },
        ],
      },
      {
        id: 'admin',
        title: t('Admin'),
        items: [
          // Titles come from the operator's own configuration, so they are
          // rendered as written rather than passed through t().
          ...adminLinks.map((link) => ({
            title: link.title,
            url: link.url,
            icon: ExternalLink,
            requiredRole: ROLE.ADMIN,
          })),
          {
            title: t('Channels'),
            url: '/channels',
            icon: Radio,
          },
          {
            title: t('Upstream price sentinel'),
            url: '/status/sentinel',
            icon: Tags,
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Registrar'),
            url: '/registrar',
            icon: UserPlus,
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Models'),
            url: '/models/metadata',
            icon: Box,
          },
          {
            title: t('Users'),
            url: '/users',
            icon: Users,
          },
          {
            title: t('Redemption Codes'),
            url: '/redemption-codes',
            icon: Ticket,
          },
          {
            title: t('Subscriptions'),
            url: '/subscriptions',
            icon: CreditCard,
          },
          {
            title: t('Distributors'),
            url: '/distributors',
            icon: Users,
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Refund Requests'),
            url: '/refunds',
            icon: RotateCcw,
          },
          {
            title: t('System Info'),
            url: '/system-info',
            icon: ServerCog,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('Task Plugins'),
            url: '/task-plugins',
            icon: PlugZap,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('System Settings'),
            url: '/system-settings/site',
            activeUrls: ['/system-settings'],
            icon: Settings,
          },
          {
            title: t('Prompt Injection'),
            url: '/system-settings/request-policies/prompt',
            icon: MessageSquare,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('Model Name Rewrite'),
            url: '/system-settings/request-policies/model-rewrite',
            icon: RotateCcw,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('New User Notice'),
            url: '/system-settings/request-policies/new-user-notice',
            icon: MessageSquare,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          ...customItems('admin'),
        ],
      },
    ],
  }
}
