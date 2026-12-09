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

import { SettingsForm } from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const loginRateLimitSchema = z.object({
  attempts: z.number().int().min(1).max(10000),
  windowSeconds: z.number().int().min(10).max(86400),
})

type LoginRateLimitFormValues = z.infer<typeof loginRateLimitSchema>

type LoginRateLimitSectionProps = {
  attempts: number
  windowSeconds: number
}

/**
 * Login attempt limit.
 *
 * One client address may make this many login attempts inside the window
 * before it is turned away. The password endpoints are the cheapest way into
 * an account, so this is the knob an operator reaches for after a burst of
 * failed logins. A zero in the stored settings means "keep the built-in
 * default", which is what an instance that never opened this page runs with.
 */
export function LoginRateLimitSection(props: LoginRateLimitSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()

  const form = useForm<LoginRateLimitFormValues>({
    resolver: zodResolver(loginRateLimitSchema),
    defaultValues: {
      attempts: props.attempts,
      windowSeconds: props.windowSeconds,
    },
  })

  useEffect(() => {
    form.reset({ attempts: props.attempts, windowSeconds: props.windowSeconds })
  }, [props.attempts, props.windowSeconds, form])

  const onSubmit = async (values: LoginRateLimitFormValues) => {
    if (
      values.attempts === props.attempts &&
      values.windowSeconds === props.windowSeconds
    ) {
      return
    }
    await updateOption.mutateAsync({
      key: 'security_setting.login_rate_limit_attempts',
      value: String(values.attempts),
    })
    await updateOption.mutateAsync({
      key: 'security_setting.login_rate_limit_window_seconds',
      value: String(values.windowSeconds),
    })
  }

  return (
    <SettingsSection title={t('Login rate limit')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save login rate limit'
          />
          <div className='grid gap-4 md:grid-cols-2'>
            <FormField
              control={form.control}
              name='attempts'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Max login attempts')}</FormLabel>
                  <FormControl>
                    <Input
                      type='number'
                      min={1}
                      max={10000}
                      step={1}
                      {...field}
                      onChange={(e) =>
                        field.onChange(Number.parseInt(e.target.value) || 0)
                      }
                    />
                  </FormControl>
                  <FormDescription>
                    {t(
                      'How many login attempts one address may make inside the window before further attempts are refused.'
                    )}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name='windowSeconds'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Window')}</FormLabel>
                  <FormControl>
                    <div className='flex items-center gap-2'>
                      <Input
                        type='number'
                        min={10}
                        max={86400}
                        step={1}
                        {...field}
                        onChange={(e) =>
                          field.onChange(Number.parseInt(e.target.value) || 0)
                        }
                      />
                      <span className='text-muted-foreground text-sm'>
                        {t('seconds')}
                      </span>
                    </div>
                  </FormControl>
                  <FormDescription>
                    {t(
                      'The counter resets once this much time passes without a new attempt.'
                    )}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
