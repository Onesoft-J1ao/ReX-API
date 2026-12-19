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

import { SettingsForm } from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const rewriteRuleSchema = z.object({
  request_model: z.string().max(256),
  upstream_model: z.string().max(256),
  response_model: z.string().max(256),
})

const modelRewriteSchema = z.object({
  enabled: z.boolean(),
  returnRequestedModel: z.boolean(),
  rules: z.array(rewriteRuleSchema).max(200),
})

type ModelRewriteFormValues = z.infer<typeof modelRewriteSchema>

type ModelRewriteSectionProps = {
  defaultValues: {
    'model_rewrite_setting.enabled': boolean
    'model_rewrite_setting.return_requested_model': boolean
    'model_rewrite_setting.rules': string
  }
}

function parseRules(raw: string): Array<z.infer<typeof rewriteRuleSchema>> {
  if (!raw.trim()) return []
  try {
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    const rules: Array<z.infer<typeof rewriteRuleSchema>> = []
    for (const entry of parsed) {
      if (typeof entry !== 'object' || entry === null) continue
      const value = entry as Record<string, unknown>
      rules.push({
        request_model:
          typeof value.request_model === 'string' ? value.request_model : '',
        upstream_model:
          typeof value.upstream_model === 'string'
            ? value.upstream_model
            : '',
        response_model:
          typeof value.response_model === 'string'
            ? value.response_model
            : '',
      })
    }
    return rules
  } catch {
    return []
  }
}

/**
 * Global model-name rewrite rules. Upstream rewrite runs after channel model
 * mapping; response rewrite replaces top-level and nested model/modelVersion
 * fields in JSON and SSE payloads for the original requested model.
 */
export function ModelRewriteSection(props: ModelRewriteSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const storedEnabled = props.defaultValues['model_rewrite_setting.enabled']
  const storedReturnRequested =
    props.defaultValues['model_rewrite_setting.return_requested_model']
  const storedRulesRaw = props.defaultValues['model_rewrite_setting.rules']
  const storedRules = useMemo(() => parseRules(storedRulesRaw), [storedRulesRaw])
  const defaults = useMemo<ModelRewriteFormValues>(
    () => ({
      enabled: storedEnabled,
      returnRequestedModel: storedReturnRequested,
      rules: storedRules,
    }),
    [storedEnabled, storedReturnRequested, storedRules]
  )
  const form = useForm<ModelRewriteFormValues>({
    resolver: zodResolver(modelRewriteSchema),
    defaultValues: defaults,
  })
  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'rules',
  })

  useEffect(() => {
    form.reset(defaults)
  }, [defaults, form])

  const onSubmit = async (values: ModelRewriteFormValues) => {
    const rules = values.rules
      .map((rule) => ({
        request_model: rule.request_model.trim(),
        upstream_model: rule.upstream_model.trim(),
        response_model: rule.response_model.trim(),
      }))
      .filter((rule) => rule.request_model !== '')
    const changes: Array<{
      key: string
      value: string | boolean
      stored: string | boolean
    }> = [
      {
        key: 'model_rewrite_setting.enabled',
        value: values.enabled,
        stored: storedEnabled,
      },
      {
        key: 'model_rewrite_setting.return_requested_model',
        value: values.returnRequestedModel,
        stored: storedReturnRequested,
      },
      {
        key: 'model_rewrite_setting.rules',
        value: JSON.stringify(rules),
        stored: JSON.stringify(storedRules),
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
    <SettingsSection title={t('Model Name Rewrite')}>
      <p className='text-muted-foreground text-sm'>
        {t(
          'Rewrite the model sent upstream and the model name returned to the caller for matching requests.'
        )}
      </p>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save model name rewrite'
          />
          <FormField
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between gap-4'>
                <div className='space-y-0.5'>
                  <FormLabel>{t('Enable model name rewrite')}</FormLabel>
                  <FormDescription>
                    {t('Applies globally when enabled.')}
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
            name='returnRequestedModel'
            render={({ field }) => (
              <FormItem className='flex items-center justify-between gap-4'>
                <div className='space-y-0.5'>
                  <FormLabel>{t('Return requested model')}</FormLabel>
                  <FormDescription>
                    {t(
                      'When no per-rule response model is set, return the client-requested model name in responses.'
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
          <div className='space-y-3'>
            <div className='flex items-center justify-between'>
              <div>
                <h3 className='text-sm font-medium'>{t('Rewrite rules')}</h3>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'Each rule matches the client-requested model exactly. Empty upstream or response fields leave that side unchanged.'
                  )}
                </p>
              </div>
              <Button
                type='button'
                variant='outline'
                size='sm'
                onClick={() =>
                  append({
                    request_model: '',
                    upstream_model: '',
                    response_model: '',
                  })
                }
              >
                <Plus className='mr-1 h-4 w-4' />
                {t('Add rule')}
              </Button>
            </div>
            {fields.length === 0 ? (
              <p className='text-muted-foreground text-sm'>
                {t('No rewrite rules configured.')}
              </p>
            ) : null}
            {fields.map((entry, index) => (
              <div key={entry.id} className='space-y-2 rounded-md border p-3'>
                <div className='grid gap-2 md:grid-cols-3'>
                  <FormField
                    control={form.control}
                    name={`rules.${index}.request_model`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Request model')}</FormLabel>
                        <FormControl>
                          <Input placeholder='deepseek-v4.1-flash-1214' {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name={`rules.${index}.upstream_model`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Upstream model (optional)')}</FormLabel>
                        <FormControl>
                          <Input placeholder='deepseek-v4.1-flash' {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name={`rules.${index}.response_model`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Response model (optional)')}</FormLabel>
                        <FormControl>
                          <Input placeholder='deepseek-v4.1-flash-1214' {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
                <Button
                  type='button'
                  variant='ghost'
                  size='sm'
                  aria-label={t('Remove rule')}
                  onClick={() => remove(index)}
                >
                  <Trash2 className='mr-1 h-4 w-4' />
                  {t('Remove rule')}
                </Button>
              </div>
            ))}
          </div>
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
