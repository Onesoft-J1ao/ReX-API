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

const promptInjectionSchema = z.object({
  enabled: z.boolean(),
  prompt: z.string().max(32768),
  groups: z.string().max(1024),
})

type PromptInjectionFormValues = z.infer<typeof promptInjectionSchema>

type PromptInjectionSectionProps = {
  defaultValues: {
    'prompt_setting.enabled': boolean
    'prompt_setting.prompt': string
    'prompt_setting.groups': string
  }
}

/**
 * Operator system prompt prepended to matching chat requests before they are
 * forwarded upstream. Target groups are a comma-separated list; empty means
 * every group. The option API is root-only, and the relay checks group
 * membership for every request, so an uninvolved group is never touched.
 */
export function PromptInjectionSection(props: PromptInjectionSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const defaults: PromptInjectionFormValues = {
    enabled: props.defaultValues['prompt_setting.enabled'],
    prompt: props.defaultValues['prompt_setting.prompt'],
    groups: props.defaultValues['prompt_setting.groups'],
  }
  const form = useForm<PromptInjectionFormValues>({
    resolver: zodResolver(promptInjectionSchema),
    defaultValues: defaults,
  })

  useEffect(() => {
    form.reset(defaults)
  }, [props.defaultValues['prompt_setting.enabled'], props.defaultValues['prompt_setting.prompt'], props.defaultValues['prompt_setting.groups'], form])

  const onSubmit = async (values: PromptInjectionFormValues) => {
    const changes: Array<[string, string | boolean]> = [
      ['prompt_setting.enabled', values.enabled],
      ['prompt_setting.prompt', values.prompt],
      ['prompt_setting.groups', values.groups],
    ]
    for (const [key, value] of changes) {
      const stored = props.defaultValues[key as keyof PromptInjectionSectionProps['defaultValues']]
      if (value !== stored) {
        await updateOption.mutateAsync({ key, value })
      }
    }
  }

  return (
    <SettingsSection title={t('Prompt Injection')}>
      <p className='text-muted-foreground text-sm'>
        {t(
          'Prepend an operator system prompt to matching chat requests before they are forwarded upstream.'
        )}
      </p>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save prompt injection'
          />
          <FormField
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between gap-4'>
                <div className='space-y-0.5'>
                  <FormLabel>{t('Enable prompt injection')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Only requests routed to a matching group receive the prompt.'
                    )}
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
            name='groups'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Target groups')}</FormLabel>
                <FormControl>
                  <Input
                    placeholder='Deepseek测试'
                    {...field}
                  />
                </FormControl>
                <FormDescription>
                  {t(
                    'Comma-separated group names. Leave empty to apply to every group.'
                  )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='prompt'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Prepended prompt')}</FormLabel>
                <FormControl>
                  <Textarea
                    rows={14}
                    placeholder={t('Enter the prompt prepended at the top')}
                    {...field}
                  />
                </FormControl>
                <FormDescription>
                  {t(
                    'Inserted at the very top of the system prompt; existing system content stays below it.'
                  )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
