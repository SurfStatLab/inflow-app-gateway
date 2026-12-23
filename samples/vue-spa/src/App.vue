<script setup lang="ts">
import { ref } from 'vue'

const label = ref('Hello from Vite + Vue')
const output = ref('')
const busy = ref(false)

/** Flow path segment on this app (see pack-and-register.sh). */
const flowPath = 'run'

async function submit() {
  busy.value = true
  output.value = ''
  try {
    const res = await fetch(flowPath, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ message: label.value, at: new Date().toISOString() }),
    })
    output.value = await res.text()
  } catch (e) {
    output.value = String(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="wrap">
    <h1>Vue SPA on App Gateway</h1>
    <p class="muted">
      Served under <code>/a/&lt;slug&gt;/</code>. Submit POSTs to the relative flow route
      <code>{{ flowPath }}</code>.
    </p>
    <label>
      Payload message
      <input v-model="label" type="text" />
    </label>
    <button type="button" :disabled="busy" @click="submit">
      {{ busy ? 'Posting…' : 'POST flow route' }}
    </button>
  </div>
  <pre v-if="output" class="out">{{ output }}</pre>
</template>

<style scoped>
.wrap {
  font-family: system-ui, sans-serif;
  max-width: 28rem;
  margin: 2rem auto;
  padding: 0 1rem;
  display: grid;
  gap: 0.85rem;
}
.muted {
  margin: 0;
  color: #57534e;
  font-size: 0.9rem;
}
label {
  display: grid;
  gap: 0.25rem;
  font-size: 0.85rem;
  color: #78716c;
}
input {
  padding: 0.5rem;
  border: 1px solid #e7e5e4;
  border-radius: 8px;
  font: inherit;
}
button {
  padding: 0.55rem 0.9rem;
  border: 0;
  border-radius: 8px;
  background: #0f766e;
  color: #fff;
  font: inherit;
  cursor: pointer;
}
button:disabled {
  opacity: 0.6;
  cursor: wait;
}
.out {
  white-space: pre-wrap;
  background: #f5f5f4;
  padding: 0.75rem;
  border-radius: 8px;
  font-size: 0.85rem;
}
</style>