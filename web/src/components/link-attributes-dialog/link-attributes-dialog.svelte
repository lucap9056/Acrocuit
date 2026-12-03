<script module lang="ts">
  import type { Attributes, LinkInfo } from "@/api";
  import { ApiError } from "@/api";
  import { resolveAttributesConflict } from "@/components/attributes-conflict-dialog/attributes-conflict-dialog.svelte";
  import AttributesForm from "@/components/attributes-form/attributes-form.svelte";
  import dialog from "@/components/dialog";
  import {
    describeAttributesIssue,
    type AttributesForm as Form,
    fromAttributesForm,
    LINK_ATTRIBUTE_FIELDS,
    toAttributesForm,
  } from "@/lib/attributes";
  import { t } from "@/lib/i18n";
  import styles from "./link-attributes-dialog.module.css";

  let form = $state<Form>(toAttributesForm(LINK_ATTRIBUTE_FIELDS, null));
  let error = $state<string>();
  let isReadonly = $state(false);

  const clearError = () => {
    error = undefined;
  };

  export const editLinkAttributes = (
    link: LinkInfo,
    onsave: (
      attributes: Attributes,
      attributesVersion: number,
    ) => Promise<unknown>,
    reload: () => Promise<LinkInfo | undefined>,
  ) => {
    let attributesVersion = link.attributes_version;

    const submit = async (edited: Attributes): Promise<boolean> => {
      try {
        await onsave(edited, attributesVersion);
        return true;
      } catch (err) {
        console.error(err);
        const isConflict = err instanceof ApiError && err.status === 409;
        const latest = isConflict
          ? await reload().catch(() => undefined)
          : undefined;
        if (!latest) {
          error = (err as Error).message;
          return false;
        }

        attributesVersion = latest.attributes_version;
        const merged = await resolveAttributesConflict(
          LINK_ATTRIBUTE_FIELDS,
          latest.attributes,
          edited,
        );
        if (!merged) {
          error = t("attributes.changed");
          return false;
        }
        const isLatest =
          JSON.stringify(merged) === JSON.stringify(latest.attributes ?? {});
        return isLatest || submit(merged);
      }
    };

    form = toAttributesForm(LINK_ATTRIBUTE_FIELDS, link.attributes);
    error = undefined;
    isReadonly = false;

    dialog.push({
      text: t("attributes.edit"),
      content: editor,
      buttons: [
        {
          text: t("common.cancel"),
          type: "",
          onclick: () => true,
        },
        {
          text: t("common.save"),
          type: "primary",
          onclick: async () => {
            const result = fromAttributesForm(LINK_ATTRIBUTE_FIELDS, form);
            if (!result.ok) {
              error = describeAttributesIssue(result.issue);
              return false;
            }
            return submit(result.attributes);
          },
        },
      ],
    });
  };

  export const viewLinkAttributes = (attributes: Attributes | null) => {
    form = toAttributesForm(LINK_ATTRIBUTE_FIELDS, attributes);
    error = undefined;
    isReadonly = true;

    dialog.push({
      text: t("attributes.view"),
      content: editor,
      buttons: [
        {
          text: t("common.close"),
          type: "",
          onclick: () => true,
        },
      ],
    });
  };
</script>

{#snippet editor()}
  <div class={styles.scroll}>
    <AttributesForm
      fields={LINK_ATTRIBUTE_FIELDS}
      bind:form
      readonly={isReadonly}
      oninput={clearError}
    />
  </div>
  {#if error}
    <p class={styles.error} role="alert">{error}</p>
  {/if}
{/snippet}
