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
import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'

import { SettingsForm } from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const newUserNoticeSchema = z.object({
  enabled: z.boolean(),
  maxAgeDays: z.number().int().min(0).max(3650),
  title: z.string().max(200),
  content: z.string().max(20000),
  linkUrl: z.string().max(1024),
  linkText: z.string().max(200),
})

type NewUserNoticeFormValues = z.infer<typeof newUserNoticeSchema>

type NewUserNoticeSectionProps = {
  defaultValues: {
    'new_user_notice_setting.enabled': boolean
    'new_user_notice_setting.max_age_days': number
    'new_user_notice_setting.title': string
    'new_user_notice_setting.content': string
    'new_user_notice_setting.link_url': string
    'new_user_notice_setting.link_text': string
  }
}

export function NewUserNoticeSection(props: NewUserNoticeSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const storedEnabled = props.defaultValues['new_user_notice_setting.enabled']
  const storedMaxAgeDays =
    props.defaultValues['new_user_notice_setting.max_age_days']
  const storedTitle = props.defaultValues['new_user_notice_setting.title']
  const storedContent = props.defaultValues['new_user_notice_setting.content']
  const storedLinkUrl = props.defaultValues['new_user_notice_setting.link_url']
  const storedLinkText = props.defaultValues['new_user_notice_setting.link_text']
  const stored = {
    enabled: storedEnabled,
    maxAgeDays: storedMaxAgeDays,
    title: storedTitle,
    content: storedContent,
    linkUrl: storedLinkUrl,
    linkText: storedLinkText,
  }
  const form = useForm<NewUserNoticeFormValues>({
    resolver: zodResolver(newUserNoticeSchema),
    defaultValues: stored,
  })

  useEffect(() => {
    form.reset({
      enabled: storedEnabled,
      maxAgeDays: storedMaxAgeDays,
      title: storedTitle,
      content: storedContent,
      linkUrl: storedLinkUrl,
      linkText: storedLinkText,
    })
  }, [
    storedEnabled,
    storedMaxAgeDays,
    storedTitle,
    storedContent,
    storedLinkUrl,
    storedLinkText,
    form,
  ])

  const onSubmit = async (values: NewUserNoticeFormValues) => {
    const changes: Array<[string, string | boolean | number, string | boolean | number]> = [
      ['new_user_notice_setting.enabled', values.enabled, stored.enabled],
      ['new_user_notice_setting.max_age_days', values.maxAgeDays, stored.maxAgeDays],
      ['new_user_notice_setting.title', values.title, stored.title],
      ['new_user_notice_setting.content', values.content, stored.content],
      ['new_user_notice_setting.link_url', values.linkUrl, stored.linkUrl],
      ['new_user_notice_setting.link_text', values.linkText, stored.linkText],
    ]
    for (const [key, value, before] of changes) {
      if (value !== before) {
        await updateOption.mutateAsync({ key, value })
      }
    }
  }

  return (
    <SettingsSection title={t('New User Notice')}>
      <p className='text-muted-foreground text-sm'>
        {t('Show a welcome notice to recently registered users.')}
      </p>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save new user notice'
          />
          <FormField
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between gap-4'>
                <div className='space-y-0.5'>
                  <FormLabel>{t('Enable new user notice')}</FormLabel>
                  <FormDescription>
                    {t('Shown once per user, then dismissed on the device.')}
                  </FormDescription>
                </div>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='maxAgeDays'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Account age window (days)')}</FormLabel>
                <FormControl>
                  <Input
                    type='number'
                    min={0}
                    max={3650}
                    step={1}
                    {...field}
                    onChange={(e) =>
                      field.onChange(Number.parseInt(e.target.value) || 0)
                    }
                  />
                </FormControl>
                <FormDescription>
                  {t(
                    'Users registered within this many days see the notice once. Use 0 for every new account regardless of age.'
                  )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='title'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Title')}</FormLabel>
                <FormControl>
                  <Input {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='content'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Content')}</FormLabel>
                <FormControl>
                  <Textarea rows={10} {...field} />
                </FormControl>
                <FormDescription>
                  {t('Supports Markdown, and HTML when the content starts with HTML tags.')}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='linkUrl'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Link URL')}</FormLabel>
                <FormControl>
                  <Input placeholder='/wallet' {...field} />
                </FormControl>
                <FormDescription>
                  {t('Relative path such as /wallet, or an http(s) URL.')}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='linkText'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Link text')}</FormLabel>
                <FormControl>
                  <Input {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
