<script module lang="ts">
  import ArrowRightIcon from "phosphor-svelte/lib/ArrowRightIcon";
  import { SvelteSet } from "svelte/reactivity";
  import type { Attributes } from "@/api";
  import dialog from "@/components/dialog";
  import { tooltip } from "@/components/tooltip";
  import type { AttributeField } from "@/lib/attributes";
  import { t } from "@/lib/i18n";
  import styles from "./attributes-conflict-dialog.module.css";

  interface ConflictRow {
    key: string;
    label: string;
    latest: string;
    edited: string;
    isSame: boolean;
  }

  let rows = $state<ConflictRow[]>([]);
  const overrides = new SvelteSet<string>();

  const describeValue = (field: AttributeField | undefined, value: unknown) => {
    if (value == null || value === "") {
      return t("common.none");
    }
    const text = typeof value === "string" ? value : JSON.stringify(value);
    if (field?.type === "enum") {
      const option = field.options.find((o) => o.value === text);
      return option?.label() ?? text;
    }
    return field?.unit ? `${text} ${field.unit}` : text;
  };

  const toRows = (
    fields: readonly AttributeField[],
    latest: Attributes,
    edited: Attributes,
  ): ConflictRow[] => {
    const fixedKeys = new Set<string>(fields.map(({ key }) => key));
    const allKeys = new Set([...Object.keys(latest), ...Object.keys(edited)]);
    const customKeys = [...allKeys].filter((key) => !fixedKeys.has(key));
    const presentFields = fields.filter(({ key }) => allKeys.has(key));

    const toRow = (key: string, label: string, field?: AttributeField) => {
      const isSame =
        JSON.stringify(latest[key]) === JSON.stringify(edited[key]);
      return {
        key,
        label,
        latest: describeValue(field, latest[key]),
        edited: describeValue(field, edited[key]),
        isSame,
      };
    };

    return [
      ...presentFields.map((field) =>
        toRow(field.key, t(`attributes.fields.${field.key}`), field),
      ),
      ...customKeys.map((key) => toRow(key, key)),
    ];
  };

  const merge = (latest: Attributes, edited: Attributes) => {
    const merged = { ...latest };
    for (const key of overrides) {
      if (key in edited) {
        merged[key] = edited[key];
      } else {
        delete merged[key];
      }
    }
    return merged;
  };

  const toggle = (set: SvelteSet<string>, key: string) => {
    if (set.has(key)) {
      set.delete(key);
    } else {
      set.add(key);
    }
  };

  export const resolveAttributesConflict = (
    fields: readonly AttributeField[],
    latest: Attributes | null,
    edited: Attributes,
  ) =>
    new Promise<Attributes | undefined>((resolve) => {
      const base = latest ?? {};
      rows = toRows(fields, base, edited);
      overrides.clear();

      dialog.push({
        text: t("attributes.conflict.title"),
        content: resolver,
        buttons: [
          {
            text: t("common.cancel"),
            type: "",
            onclick: () => {
              resolve(undefined);
              return true;
            },
          },
          {
            text: t("attributes.conflict.apply"),
            type: "primary",
            onclick: () => {
              const merged = merge(base, edited);
              resolve(merged);
              return true;
            },
          },
        ],
      });
    });
</script>

{#snippet resolver()}
  <p class={styles.hint}>{t("attributes.conflict.hint")}</p>
  <div class={styles.scroll}>
    <div class={styles.table}>
      <span></span>
      <span class={styles.heading}>{t("attributes.conflict.editing")}</span>
      <span></span>
      <span class={styles.heading}>{t("attributes.conflict.current")}</span>
      {#each rows as row (row.key)}
        {@const isOverridden = overrides.has(row.key)}
        <span class={styles.label}>{row.label}</span>
        <span
          class={[
            styles.value,
            !row.isSame && styles.added,
            !row.isSame && !isOverridden && styles.discarded,
          ]}
        >
          {row.edited}
        </span>
        {#if row.isSame}
          <span></span>
        {:else}
          <button
            class={[
              "icon_button",
              styles.toggle,
              isOverridden && styles.active,
            ]}
            aria-pressed={isOverridden}
            aria-label={t("attributes.conflict.overwrite")}
            onclick={() => toggle(overrides, row.key)}
            {@attach tooltip(t("attributes.conflict.overwrite"))}
          >
            <ArrowRightIcon />
          </button>
        {/if}
        <span
          class={[
            styles.value,
            !row.isSame && styles.removed,
            isOverridden && styles.discarded,
          ]}
        >
          {row.latest}
        </span>
      {/each}
    </div>
  </div>
{/snippet}
