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
import { Plus, Trash2 } from 'lucide-react'
import { useEffect, useMemo } from 'react'
import { useFieldArray, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { Button } from '@/components/ui/button'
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

const groupPromptSchema = z.object({
  group: z.string().max(128),
  prompt: z.string().max(32768),
})

const promptInjectionSchema = z.object({
  enabled: z.boolean(),
  prompt: z.string().max(32768),
  groups: z.string().max(1024),
  groupPrompts: z.array(groupPromptSchema).max(100),
})

type PromptInjectionFormValues = z.infer<typeof promptInjectionSchema>

type PromptInjectionSectionProps = {
  defaultValues: {
    'prompt_setting.enabled': boolean
    'prompt_setting.prompt': string
    'prompt_setting.groups': string
    'prompt_setting.group_prompts': string
  }
}

function parseGroupPrompts(raw: string): Array<{ group: string; prompt: string }> {
  if (!raw.trim()) return []
  try {
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter(
        (entry): entry is { group: string; prompt: string } =>
          typeof entry === 'object' &&
          entry !== null &&
          typeof (entry as { group?: unknown }).group === 'string' &&
          typeof (entry as { prompt?: unknown }).prompt === 'string'
      )
      .map((entry) => ({ group: entry.group, prompt: entry.prompt }))
  } catch {
    return []
  }
}

/**
 * Operator system prompt prepended to matching chat requests before they are
 * forwarded upstream. A per-group entry wins over the default prompt; leaving
 * the default target groups empty applies the default prompt to every group.
 */
export function PromptInjectionSection(props: PromptInjectionSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const storedEnabled = props.defaultValues['prompt_setting.enabled']
  const storedPrompt = props.defaultValues['prompt_setting.prompt']
  const storedGroups = props.defaultValues['prompt_setting.groups']
  const storedGroupPromptsRaw =
    props.defaultValues['prompt_setting.group_prompts']
  const storedGroupPrompts = useMemo(
    () => parseGroupPrompts(storedGroupPromptsRaw),
    [storedGroupPromptsRaw]
  )
  const defaults = useMemo<PromptInjectionFormValues>(
    () => ({
      enabled: storedEnabled,
      prompt: storedPrompt,
      groups: storedGroups,
      groupPrompts: storedGroupPrompts,
    }),
    [storedEnabled, storedPrompt, storedGroups, storedGroupPrompts]
  )
  const form = useForm<PromptInjectionFormValues>({
    resolver: zodResolver(promptInjectionSchema),
    defaultValues: defaults,
  })
  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'groupPrompts',
  })

  useEffect(() => {
    form.reset(defaults)
  }, [defaults, form])

  const onSubmit = async (values: PromptInjectionFormValues) => {
    const groupPrompts = values.groupPrompts
      .map((entry) => ({
        group: entry.group.trim(),
        prompt: entry.prompt,
      }))
      .filter((entry) => entry.group !== '')
    const changes: Array<{
      key: string
      value: string | boolean
      stored: string | boolean
    }> = [
      {
        key: 'prompt_setting.enabled',
        value: values.enabled,
        stored: storedEnabled,
      },
      {
        key: 'prompt_setting.prompt',
        value: values.prompt,
        stored: storedPrompt,
      },
      {
        key: 'prompt_setting.groups',
        value: values.groups,
        stored: storedGroups,
      },
      {
        key: 'prompt_setting.group_prompts',
        value: JSON.stringify(groupPrompts),
        stored: JSON.stringify(storedGroupPrompts),
      },
    ]
    for (const change of changes) {
      if (change.value !== change.stored) {
        await updateOption.mutateAsync({
          key: change.key,
          value: change.value,
        })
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
                  <Input placeholder='Deepseek测试' {...field} />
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
                    rows={12}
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
          <div className='space-y-3'>
            <div className='flex items-center justify-between'>
              <div>
                <h3 className='text-sm font-medium'>
                  {t('Per-group prompts')}
                </h3>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'A per-group prompt overrides the default prompt for that group.'
                  )}
                </p>
              </div>
              <Button
                type='button'
                variant='outline'
                size='sm'
                onClick={() => append({ group: '', prompt: '' })}
              >
                <Plus className='mr-1 h-4 w-4' />
                {t('Add group prompt')}
              </Button>
            </div>
            {fields.length === 0 ? (
              <p className='text-muted-foreground text-sm'>
                {t('No per-group prompts configured.')}
              </p>
            ) : null}
            {fields.map((entry, index) => (
              <div key={entry.id} className='space-y-2 rounded-md border p-3'>
                <div className='flex items-end gap-2'>
                  <FormField
                    control={form.control}
                    name={`groupPrompts.${index}.group`}
                    render={({ field }) => (
                      <FormItem className='flex-1'>
                        <FormLabel>{t('Group name')}</FormLabel>
                        <FormControl>
                          <Input placeholder='Deepseek测试' {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <Button
                    type='button'
                    variant='ghost'
                    size='icon'
                    aria-label={t('Remove group prompt')}
                    onClick={() => remove(index)}
                  >
                    <Trash2 className='h-4 w-4' />
                  </Button>
                </div>
                <FormField
                  control={form.control}
                  name={`groupPrompts.${index}.prompt`}
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Prepended prompt')}</FormLabel>
                      <FormControl>
                        <Textarea
                          rows={6}
                          placeholder={t('Enter the prompt prepended at the top')}
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            ))}
          </div>
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
