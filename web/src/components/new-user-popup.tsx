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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { RichContent } from '@/components/rich-content'
import { Button } from '@/components/ui/button'
import { useStatus } from '@/hooks/use-status'
import { isLikelyHtml } from '@/lib/content-format'
import { useAuthStore } from '@/stores/auth-store'
import { useNotificationStore } from '@/stores/notification-store'

export function NewUserPopup() {
  const { t } = useTranslation()
  const { status } = useStatus()
  const user = useAuthStore((state) => state.auth.user)
  const readKeys = useNotificationStore((state) => state.readNewUserNoticeKeys)
  const markRead = useNotificationStore((state) => state.markNewUserNoticeRead)
  const enabled = Boolean(status?.new_user_notice_enabled)
  const maxAgeDays = Number(status?.new_user_notice_max_age_days ?? 7)
  const title = String(status?.new_user_notice_title ?? '').trim()
  const content = String(status?.new_user_notice_content ?? '').trim()
  const linkUrl = String(status?.new_user_notice_link_url ?? '').trim()
  const linkText = String(status?.new_user_notice_link_text ?? '').trim()
  const createdAt = user?.created_at ?? 0
  const insideWindow =
    createdAt > 0 &&
    (maxAgeDays <= 0 ||
      Math.floor(Date.now() / 1000) - createdAt <= maxAgeDays * 86400)
  const noticeKey =
    enabled && user && content
      ? `${user.id}:${title}:${content}:${linkUrl}:${linkText}`
      : ''
  const unread =
    enabled &&
    Boolean(user) &&
    insideWindow &&
    noticeKey !== '' &&
    !readKeys.includes(noticeKey)
  const [open, setOpen] = useState(false)
  const [visible, setVisible] = useState(false)

  useEffect(() => {
    if (unread) {
      setOpen(true)
      setVisible(true)
    }
  }, [unread])

  if (!visible) return null

  const handleOpenChange = (next: boolean) => {
    setOpen(next)
    if (!next) {
      if (noticeKey) markRead(noticeKey)
      setVisible(false)
    }
  }

  const handleLinkClick = () => {
    if (noticeKey) markRead(noticeKey)
    setOpen(false)
    setVisible(false)
  }

  const isHtml = isLikelyHtml(content)

  return (
    <Dialog
      open={open}
      onOpenChange={handleOpenChange}
      title={title || t('New User Notice')}
      contentClassName='sm:max-w-3xl'
      contentHeight='min(65vh, 36rem)'
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            onClick={() => handleOpenChange(false)}
          >
            {t('Close')}
          </Button>
          {linkUrl && linkText ? (
            <Button
              render={
                <a
                  href={linkUrl}
                  rel='noopener noreferrer'
                  onClick={handleLinkClick}
                />
              }
            >
              {linkText}
            </Button>
          ) : null}
        </>
      }
      showCloseButton
    >
      <RichContent
        content={content}
        mode={isHtml ? 'html' : 'markdown'}
        htmlVariant={isHtml ? 'isolated' : undefined}
        breaks={!isHtml}
        className='min-w-0'
      />
    </Dialog>
  )
}
