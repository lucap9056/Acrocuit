<script lang="ts">
  import { untrack } from "svelte";
  import type { Attributes } from "@/api";
  import { resolveAttributesConflict } from "@/components/attributes-conflict-dialog/attributes-conflict-dialog.svelte";
  import AttributesForm from "@/components/attributes-form/attributes-form.svelte";
  import CollapsibleSection from "@/components/collapsible-section/collapsible-section.svelte";
  import {
    type AttributeField,
    describeAttributesIssue,
    fromAttributesForm,
    toAttributesForm,
  } from "@/lib/attributes";
  import { t } from "@/lib/i18n";
  import { onMount } from "@/lib/lifecycle";
  import styles from "./attributes-section.module.css";

  interface Props {
    fields: readonly AttributeField[];
    attributes: Attributes | null;
    draft?: Attributes;
    readonly?: boolean;
    open?: boolean;
    ondraftclear?: () => void;
    onsave: (attributes: Attributes) => Promise<unknown>;
  }

  let {
    fields,
    attributes,
    draft,
    readonly = false,
    open = $bindable(false),
    ondraftclear,
    onsave,
  }: Props = $props();

  const latest = untrack(() => toAttributesForm(fields, attributes));
  const initial = untrack(() => draft ?? attributes);
  const conflictMessage = untrack(() =>
    draft === undefined ? undefined : t("attributes.changed"),
  );

  let form = $state(untrack(() => toAttributesForm(fields, initial)));
  let saved = $state(JSON.stringify(latest));
  let error = $state(conflictMessage);
  let isPending = $state(false);

  const isDirty = $derived(JSON.stringify(form) !== saved);

  const clearError = () => {
    error = undefined;
  };

  const reset = () => {
    form = JSON.parse(saved);
    clearError();
    ondraftclear?.();
  };

  const submit = (nextAttributes: Attributes) => {
    isPending = true;
    onsave(nextAttributes)
      .then(() => {
        form = toAttributesForm(fields, nextAttributes);
        saved = JSON.stringify(form);
      })
      .catch((err) => {
        console.error(err);
        error = (err as Error).message;
      })
      .finally(() => {
        isPending = false;
      });
  };

  const save = () => {
    const result = fromAttributesForm(fields, form);
    if (!result.ok) {
      error = describeAttributesIssue(result.issue);
      return;
    }

    submit(result.attributes);
  };

  onMount((signal) => {
    if (draft === undefined) {
      return;
    }

    const edited = draft;
    const latestText = JSON.stringify(attributes ?? {});
    resolveAttributesConflict(fields, attributes, edited).then((merged) => {
      if (!merged || signal.aborted) {
        return;
      }
      if (JSON.stringify(merged) === latestText) {
        reset();
        return;
      }
      submit(merged);
    });
  });
</script>

<CollapsibleSection title={t("attributes.title")} bind:open>
  <div class={styles.body}>
    <AttributesForm
      {fields}
      bind:form
      disabled={isPending}
      {readonly}
      oninput={clearError}
    />
    {#if error}
      <p class={styles.error} role="alert">{error}</p>
    {/if}
    {#if isDirty}
      <div class={styles.actions}>
        <button class={styles.reset} disabled={isPending} onclick={reset}>
          {t("attributes.revert")}
        </button>
        <button class={styles.save} disabled={isPending} onclick={save}>
          {t("common.save")}
        </button>
      </div>
    {/if}
  </div>
</CollapsibleSection>
