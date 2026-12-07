<script setup lang="ts">
import { ref } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue: readonly string[]
    placeholder?: string
    primaryBadge?: boolean
    surface?: 'well' | 'surface'
    readonly?: boolean
    displayLabels?: readonly string[]
    ariaLabel?: string
  }>(),
  {
    placeholder: '输入域名按回车添加',
    primaryBadge: false,
    surface: 'well',
    readonly: false,
    displayLabels: undefined,
    ariaLabel: '域名列表输入'
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: string[]]
}>()

const draft = ref('')
const inputEl = ref<HTMLInputElement | null>(null)

function focusInput() {
  if (!props.readonly) inputEl.value?.focus()
}

function addTokens(raw: string) {
  const tokens = raw
    .split(/[\s,;]+/)
    .map((s) => s.trim().toLowerCase())
    .filter(Boolean)
  if (tokens.length === 0) return
  const next = [...props.modelValue]
  for (const tok of tokens) {
    if (!next.includes(tok)) next.push(tok)
  }
  emit('update:modelValue', next)
}

function commitDraft() {
  if (!draft.value.trim()) return
  addTokens(draft.value)
  draft.value = ''
}

function onKeydown(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229) return
  if (e.key === 'Enter' || e.key === ',' || e.key === ' ') {
    if (!draft.value.trim()) return
    e.preventDefault()
    commitDraft()
  } else if (e.key === 'Backspace' && !draft.value && props.modelValue.length > 0) {
    emit('update:modelValue', props.modelValue.slice(0, -1))
  }
}

function onPaste(e: ClipboardEvent) {
  const pasted = e.clipboardData?.getData('text') || ''
  if (!/[\s,;]/.test(pasted)) return
  e.preventDefault()
  const el = inputEl.value
  const start = el?.selectionStart ?? 0
  const end = el?.selectionEnd ?? draft.value.length
  const combined = `${draft.value.slice(0, start)} ${pasted} ${draft.value.slice(end)}`
  addTokens(combined)
  draft.value = ''
}

function removeAt(idx: number) {
  if (props.readonly) return
  const next = props.modelValue.filter((_, i) => i !== idx)
  emit('update:modelValue', next)
}
</script>

<template>
  <div
    class="chip-editor"
    :class="{ 'is-surface': surface === 'surface', 'is-ro': readonly }"
    @click="focusInput"
  >
    <span v-for="(item, idx) in modelValue" :key="item" class="domain-chip mono">
      <span v-if="primaryBadge && idx === 0" class="chip-primary">主</span>
      <span>{{ displayLabels?.[idx] ?? item }}</span>
      <button
        v-if="!readonly"
        type="button"
        class="chip-x"
        :aria-label="`移除 ${item}`"
        @click.stop="removeAt(idx)"
      >
        ×
      </button>
    </span>
    <input
      v-if="!readonly"
      ref="inputEl"
      v-model="draft"
      type="text"
      class="chip-input mono"
      :aria-label="ariaLabel"
      :placeholder="modelValue.length === 0 ? placeholder : '继续输入回车添加...'"
      @keydown="onKeydown"
      @paste="onPaste"
      @blur="commitDraft"
    />
  </div>
</template>

<style scoped>
.chip-editor {
  min-height: 40px;
  padding: 5px 8px;
  border-radius: var(--r-ctl);
  border: 1px solid var(--line-input);
  background: var(--inp-well);
  box-shadow: var(--shadow-input);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  cursor: text;
  transition: border-color 0.14s, box-shadow 0.14s, background 0.14s;
}
.chip-editor.is-surface {
  background: var(--inp-surface);
}
.chip-editor.is-ro {
  background: var(--fill);
  cursor: default;
}
.chip-editor:not(.is-ro):hover {
  border-color: var(--line-input-hover);
}
.chip-editor:not(.is-ro):focus-within {
  background: var(--card);
  border-color: var(--pri);
  box-shadow: 0 0 0 3px var(--focus-ring);
}
.domain-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 5px 0 8px;
  border-radius: 7px;
  background: var(--tint-bg);
  color: var(--tint-ink);
  font-size: 12px;
  font-weight: 600;
}
.chip-primary {
  font-size: 10px;
  padding: 0 4px;
  border-radius: 4px;
  background: var(--card);
  color: var(--tint-ink);
}
.chip-x {
  width: 17px;
  height: 17px;
  border: 0;
  border-radius: var(--r-pill);
  background: transparent;
  color: var(--tint-ink);
  display: grid;
  place-items: center;
  font-size: 13px;
  line-height: 1;
  padding: 0;
}
.chip-x:hover {
  background: var(--tint-bg-hover);
}
.chip-input {
  border: 0;
  background: transparent;
  outline: none;
  flex: 1;
  min-width: 150px;
  height: 24px;
  padding: 0 4px;
  font-size: 12.5px;
  color: var(--ink);
}
.chip-input::placeholder {
  color: var(--ink-faint);
  font-family: var(--font-sans);
}
</style>
