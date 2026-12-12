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
import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { JsonCodeEditor } from '@/components/json-code-editor'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'

import { SettingsForm } from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'
import { formatJsonForEditor, normalizeJsonString } from './utils'

const GROUP_ENDPOINTS_EXAMPLE = `[
  {
    "group": "default",
    "endpoints": ["openai", "anthropic"]
  },
  {
    "group": "Go Plan",
    "endpoints": ["chat", "response"]
  }
]`

type GroupEndpointRule = {
  group?: unknown
  endpoints?: unknown
}

const KNOWN_ENDPOINTS = [
  'openai',
  'chat',
  'chat-completions',
  'response',
  'responses',
  'openai-response',
  'openai-response-compact',
  'openai-alpha-search',
  'anthropic',
  'claude',
  'gemini',
  'jina-rerank',
  'rerank',
  'image-generation',
  'image',
  'embeddings',
  'embedding',
  'openai-video',
  'video',
  '3d',
  'systemone',
]

/**
 * Check the editor contents the same way `NormalizeGroupEndpointRules` does on
 * the server, so an unusable rule is reported in the form instead of coming
 * back as a save error. The server stays the authority; this is the faster
 * copy.
 */
function endpointsIssue(
  parsed: unknown,
  t: TFunction
): string | undefined {
  if (!Array.isArray(parsed)) {
    return t('Expected a JSON array.')
  }
  const seen = new Set<string>()
  for (const entry of parsed) {
    if (!entry || typeof entry !== 'object' || Array.isArray(entry)) {
      return t('Each rule must be an object.')
    }
    const rule = entry as GroupEndpointRule
    const group = typeof rule.group === 'string' ? rule.group.trim() : ''
    if (!group) {
      return t('Each rule needs a group.')
    }
    if (group === 'auto') {
      return t('The automatic group cannot be narrowed.')
    }
    if (seen.has(group)) {
      return t('Rule groups must be unique.')
    }
    seen.add(group)
    const endpoints = Array.isArray(rule.endpoints)
      ? rule.endpoints.filter(
          (endpoint): endpoint is string =>
            typeof endpoint === 'string' && endpoint.trim() !== ''
        )
      : []
    if (endpoints.length === 0) {
      return t('Each rule needs at least one endpoint.')
    }
    for (const endpoint of endpoints) {
      if (
        !KNOWN_ENDPOINTS.includes(
          endpoint.trim().toLowerCase().replaceAll('_', '-')
        )
      ) {
        return t('Unknown endpoint type {{endpoint}}', { endpoint })
      }
    }
  }
  return undefined
}

const createGroupEndpointsSchema = (t: TFunction) =>
  z.object({
    json: z.string().superRefine((value, ctx) => {
      const trimmed = value.trim()
      if (trimmed === '' || trimmed === '[]') return
      let parsed: unknown
      try {
        parsed = JSON.parse(trimmed)
      } catch {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message: t('Invalid JSON') })
        return
      }
      const issue = endpointsIssue(parsed, t)
      if (issue) {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message: issue })
      }
    }),
  })

type GroupEndpointsFormValues = z.infer<
  ReturnType<typeof createGroupEndpointsSchema>
>

type GroupEndpointsSectionProps = {
  value: string
}

/**
 * Group endpoint narrowing.
 *
 * A group is not always able to serve everything its channels can, and until
 * now the model square advertised whatever the channel type implied, so a
 * visitor could pick an endpoint the group then failed to take. This setting
 * is the operator's list of what each group really serves; a group without a
 * rule keeps its full endpoint list.
 */
export function GroupEndpointsSection(props: GroupEndpointsSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const schema = createGroupEndpointsSchema(t)

  const formatted = useMemo(
    () => formatJsonForEditor(props.value, '[]'),
    [props.value]
  )

  const form = useForm<GroupEndpointsFormValues>({
    resolver: zodResolver(schema),
    defaultValues: { json: formatted },
  })

  useEffect(() => {
    form.reset({ json: formatted })
  }, [formatted, form])

  const onSubmit = async (values: GroupEndpointsFormValues) => {
    const next = normalizeJsonString(values.json, '[]')
    if (next === normalizeJsonString(props.value, '[]')) {
      return
    }
    await updateOption.mutateAsync({
      key: 'console_setting.group_endpoints',
      value: next,
    })
  }

  return (
    <SettingsSection title={t('Group endpoints')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save group endpoints'
          />
          <FormField
            control={form.control}
            name='json'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Endpoint rules')}</FormLabel>
                <FormControl>
                  <JsonCodeEditor
                    value={field.value}
                    onChange={field.onChange}
                    name={field.name}
                    onBlur={field.onBlur}
                    textareaRef={field.ref}
                    placeholder={GROUP_ENDPOINTS_EXAMPLE}
                    heightClassName='h-80 min-h-80 max-h-80'
                    aria-invalid={Boolean(form.formState.errors.json)}
                  />
                </FormControl>
                <FormDescription>
                  {t(
                    'List the endpoints a group really serves. A group without a rule keeps its full endpoint list, so a rule is a deliberate narrowing. Chat is openai, chat-completions; response is openai-response. Removing a rule restores the full list.'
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
