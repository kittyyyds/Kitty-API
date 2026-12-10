<template>
  <pre class="key-guide-snippet"><code><span v-for="(token, index) in tokens" :key="index" :class="token.kind && `syntax-${token.kind}`">{{ token.text }}</span></code></pre>
</template>
<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ content: string }>()
// Interpolate tokens as text; never interpret snippets or credentials as HTML.
const tokens = computed(() => {
  const source = props.content
  const pattern = /(#.*$)|("(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*')|(\$env:|\b(?:export|set|true|false|null)\b)|([\w.-]+(?=\s*=))|([=:[\]{},])/gm
  const parts: { kind: string; text: string }[] = []
  let cursor = 0
  for (const m of source.matchAll(pattern)) {
    if (m.index > cursor) parts.push({ kind: '', text: source.slice(cursor, m.index) })
    cursor = m.index + m[0].length
    const kind = m[1] ? 'comment' : m[2] ? (/^\s*:/.test(source.slice(cursor)) ? 'variable' : 'string') : m[3] ? 'keyword' : m[4] ? 'variable' : 'operator'
    parts.push({ kind, text: m[0] })
  }
  if (cursor < source.length) parts.push({ kind: '', text: source.slice(cursor) })
  return parts
})
</script>
