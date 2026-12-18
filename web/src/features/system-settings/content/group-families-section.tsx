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

const GROUP_FAMILIES_EXAMPLE = `[
  {
    "id": "kimi",
    "label": "Kimi",
    "color": "#0f172a",
    "icon": "Kimi",
    "prefixes": ["kimi"]
  },
  {
    "id": "embedding",
    "label": "向量 / 重排",
    "color": "#0ea5e9",
    "prefixes": ["bge"],
    "contains": ["embedding", "rerank"]
  }
]`

type FamilyRule = {
  id?: unknown
  label?: unknown
  color?: unknown
  icon?: unknown
  prefixes?: unknown
  contains?: unknown
}

/** Reads one match-term list from an unknown JSON value, dropping non-strings. */
function matchTerms(value: unknown): string[] {
  if (!Array.isArray(value)) return []
  return value.filter(
    (term): term is string => typeof term === 'string' && term.trim() !== ''
  )
}

/**
 * Check the editor contents the same way `NormalizeGroupFamilies` does on the
 * server, so an unusable rule is reported in the form instead of coming back as
 * a save error. The server stays the authority; this is the faster copy.
 */
function familiesIssue(
  parsed: unknown,
  t: (key: string) => string
): string | undefined {
  if (!Array.isArray(parsed)) {
    return t('Expected a JSON array.')
  }
  const seen = new Set<string>()
  for (const entry of parsed) {
    if (!entry || typeof entry !== 'object' || Array.isArray(entry)) {
      return t('Each rule must be an object.')
    }
    const rule = entry as FamilyRule
    const id = typeof rule.id === 'string' ? rule.id.trim() : ''
    const label = typeof rule.label === 'string' ? rule.label.trim() : ''
    if (!id || !label) {
      return t('Each rule needs an id and a label.')
    }
    if (seen.has(id)) {
      return t('Rule ids must be unique.')
    }
    seen.add(id)
    const terms = [...matchTerms(rule.prefixes), ...matchTerms(rule.contains)]
    if (terms.length === 0) {
      return t('Each rule needs at least one prefix or contains term.')
    }
  }
  return undefined
}

const createFamiliesSchema = (t: (key: string) => string) =>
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
      const issue = familiesIssue(parsed, t)
      if (issue) {
        ctx.addIssue({ code: z.ZodIssueCode.custom, message: issue })
      }
    }),
  })

type FamiliesFormValues = z.infer<ReturnType<typeof createFamiliesSchema>>

type GroupFamiliesSectionProps = {
  value: string
}

/**
 * Model square group families.
 *
 * The square folds its group list into families so a deployment with dozens of
 * groups stays navigable, and those families used to be part of the frontend
 * bundle: every new vendor group needed a code change and a redeploy. They come
 * from this setting now. Empty keeps the built-in rules, so leaving it alone
 * preserves the grouping a deployment already had.
 */
export function GroupFamiliesSection(props: GroupFamiliesSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const schema = createFamiliesSchema(t)

  const formatted = useMemo(
    () => formatJsonForEditor(props.value, '[]'),
    [props.value]
  )

  const form = useForm<FamiliesFormValues>({
    resolver: zodResolver(schema),
    defaultValues: { json: formatted },
  })

  useEffect(() => {
    form.reset({ json: formatted })
  }, [formatted, form])

  const onSubmit = async (values: FamiliesFormValues) => {
    const next = normalizeJsonString(values.json, '[]')
    if (next === normalizeJsonString(props.value, '[]')) {
      return
    }
    await updateOption.mutateAsync({
      key: 'console_setting.group_families',
      value: next,
    })
  }

  return (
    <SettingsSection title={t('Model square group families')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)}>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save group families'
          />
          <FormField
            control={form.control}
            name='json'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Family rules')}</FormLabel>
                <FormControl>
                  <JsonCodeEditor
                    value={field.value}
                    onChange={field.onChange}
                    name={field.name}
                    onBlur={field.onBlur}
                    textareaRef={field.ref}
                    placeholder={GROUP_FAMILIES_EXAMPLE}
                    heightClassName='h-80 min-h-80 max-h-80'
                    aria-invalid={Boolean(form.formState.errors.json)}
                  />
                </FormControl>
                <FormDescription>
                  {t(
                    'Each rule becomes one collapsible family in the group filter. A group joins the first rule whose prefix or contains term matches it, after lowercasing and dropping spaces, underscores and hyphens. Leave this empty to keep the built-in grouping.'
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
