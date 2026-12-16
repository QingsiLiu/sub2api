<template>
  <main class="flex min-h-screen items-center justify-center bg-gray-50 px-4 py-12 dark:bg-dark-950">
    <section class="card w-full max-w-md space-y-5 p-6 sm:p-8" aria-live="polite" :aria-busy="busy">
      <div class="flex items-center gap-2 text-sm font-medium text-primary-600 dark:text-primary-400">
        <span class="h-2 w-2 rounded-full bg-primary-500"></span>{{ t('walletMove.signedIn') }}
      </div>
      <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('walletMove.title') }}</h1>
      <template v-if="failed">
        <p role="alert" class="text-sm text-gray-600 dark:text-gray-300">{{ t('walletMove.changed') }}</p>
        <RouterLink class="btn btn-secondary" to="/dashboard">{{ t('walletMove.back') }}</RouterLink>
      </template>
      <template v-else-if="preview">
        <div class="rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
          <div class="break-all text-sm text-gray-600 dark:text-gray-300">{{ preview.email }}</div>
          <div class="mt-3 text-xs text-gray-500 dark:text-gray-400">{{ t('walletMove.amount') }}</div>
          <div class="break-words text-3xl font-semibold tabular-nums text-gray-900 dark:text-white">{{ pretty(preview.balance) }}</div>
        </div>
        <dl class="space-y-3 text-sm text-gray-700 dark:text-gray-200">
          <div class="flex justify-between gap-4"><dt>{{ t('walletMove.destination') }}</dt><dd class="break-all text-right font-medium">{{ preview.target || t('walletMove.create') }}</dd></div>
          <div v-if="preview.target" class="flex justify-between gap-4"><dt>{{ t('walletMove.after') }}</dt><dd class="tabular-nums">{{ pretty(preview.target_balance) }} → {{ combined }}</dd></div>
        </dl>
        <p class="text-sm leading-6 text-gray-600 dark:text-gray-300">{{ t('walletMove.notice') }}</p>
        <p v-if="preview.balance.startsWith('-')" class="text-sm text-amber-700 dark:text-amber-400">{{ t('walletMove.debt') }}</p>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" :disabled="busy" @click="cancel">{{ t('walletMove.cancel') }}</button>
          <button class="btn btn-primary" :disabled="busy" @click="approve">{{ t('walletMove.confirm') }}</button>
        </div>
      </template>
      <p v-else class="text-gray-500">{{ t('walletMove.loading') }}</p>
    </section>
  </main>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'

interface Preview { email: string; balance: string; target: string; target_balance: string; proof: string; cancel: string }
const { t } = useI18n()
const route = useRoute()
const preview = ref<Preview>()
const busy = ref(false)
const failed = ref(false)
let generation = 0
const pretty = (value: string) => value.includes('.') ? value.replace(/0+$/, '').replace(/\.$/, '') : value
// Sum the displayed decimal strings without rounding away debt or small balances.
const combined = computed(() => {
  if (!preview.value?.target_balance) return ''
  const amounts = [preview.value.target_balance, preview.value.balance]
  const places = Math.max(...amounts.map(v => v.split('.')[1]?.length ?? 0))
  const total = amounts.reduce((sum, v) => {
    const [whole, fraction = ''] = v.split('.')
    return sum + BigInt(whole + fraction.padEnd(places, '0'))
  }, BigInt(0))
  if (!places) return total.toString()
  const digits = total.toString().replace('-', '').padStart(places + 1, '0')
  return pretty((total < 0 ? '-' : '') + digits.slice(0, -places) + '.' + digits.slice(-places))
})
watch(() => route.query.flow, async flow => {
  const current = ++generation
  preview.value = undefined
  failed.value = false
  busy.value = true
  try {
    if (typeof flow !== 'string' || !/^[0-9a-f]{64}$/.test(flow)) throw new Error()
    const { data } = await apiClient.post<Preview>('/geili/preview', { flow })
    if (generation === current) preview.value = data
  } catch {
    if (generation === current) failed.value = true
  } finally {
    if (generation === current) busy.value = false
  }
}, { immediate: true })
async function approve() {
  if (!preview.value || busy.value) return
  const current = generation
  busy.value = true
  try {
    const { data } = await apiClient.post<{ callback: string }>('/geili/approve', { flow: route.query.flow, proof: preview.value.proof })
    if (generation === current) window.location.replace(data.callback)
  } catch {
    if (generation === current) { failed.value = true; busy.value = false }
  }
}
function cancel() {
  if (preview.value) window.location.replace(preview.value.cancel)
}
</script>
