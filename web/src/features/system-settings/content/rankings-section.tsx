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
} from '@/components/ui/form'
import { Switch } from '@/components/ui/switch'

import {
  SettingsForm,
  SettingsSwitchContent,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const rankingsSchema = z.object({
  userViewVisible: z.boolean(),
})

type RankingsFormValues = z.infer<typeof rankingsSchema>

type RankingsSectionProps = {
  userViewVisible: boolean
}

/**
 * Public rankings display settings.
 *
 * The user leaderboard lists real account names next to their quota. Publishing
 * it is a decision for the operator, so it stays hidden until switched on here.
 * Hiding the tab does not remove the endpoint: an administrator still sees it,
 * which is what makes it usable as a reconciliation view.
 */
export function RankingsSection(props: RankingsSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()

  const form = useForm<RankingsFormValues>({
    resolver: zodResolver(rankingsSchema),
    defaultValues: { userViewVisible: props.userViewVisible },
  })

  useEffect(() => {
    form.reset({ userViewVisible: props.userViewVisible })
  }, [props.userViewVisible, form])

  const onSubmit = async (values: RankingsFormValues) => {
    if (values.userViewVisible === props.userViewVisible) {
      return
    }
    await updateOption.mutateAsync({
      key: 'console_setting.rankings_user_view_visible',
      value: values.userViewVisible ? 'true' : 'false',
    })
  }

  return (
    <SettingsSection title={t('Rankings')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save rankings settings'
          />
          <FormField
            control={form.control}
            name='userViewVisible'
            render={({ field }) => (
              <FormItem className='flex flex-row items-start justify-between gap-4 rounded-md border p-4'>
                <SettingsSwitchContent>
                  <FormLabel>{t('Show the user leaderboard')}</FormLabel>
                  <FormDescription>
                    {t(
                      'The user leaderboard ranks accounts by quota and token usage, so visitors can see who consumes the most. Leave it off to publish only the model rankings; an administrator still sees the user view.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </FormItem>
            )}
          />
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
