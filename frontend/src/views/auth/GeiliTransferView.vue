<template>
  <AuthLayout hide-migration-banner>
    <div class="space-y-5" aria-live="polite" :aria-busy="busy">
      <!-- Header -->
      <div class="space-y-2">
        <div
          class="inline-flex items-center gap-2 rounded-full border border-primary-500/25 bg-primary-500/10 px-3 py-1 text-xs font-medium text-primary-700 dark:text-primary-300"
        >
          <span class="relative flex h-2 w-2">
            <span
              class="wallet-ping absolute inline-flex h-full w-full rounded-full bg-primary-400 opacity-75"
            ></span>
            <span class="relative inline-flex h-2 w-2 rounded-full bg-primary-500"></span>
          </span>
          {{ t('walletMove.signedIn') }}
        </div>
        <h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">
          {{ t('walletMove.title') }}
        </h1>
      </div>

      <!-- Animated Transfer Route Bridge -->
      <div
        class="flex items-center justify-between gap-2.5 rounded-xl border px-3.5 py-3 transition-colors duration-300"
        :class="
          failed
            ? 'border-red-500/30 bg-red-50/70 dark:border-red-500/30 dark:bg-red-950/20'
            : 'border-gray-200/80 bg-gray-50/80 dark:border-dark-700/80 dark:bg-dark-800/60'
        "
      >
        <div class="min-w-0 flex-1">
          <div class="text-[11px] font-medium uppercase tracking-wide text-gray-500 dark:text-dark-400">
            {{ t('walletMove.oldSite') }}
          </div>
          <div class="truncate font-mono text-xs font-semibold text-gray-900 dark:text-white">
            sub.geiliapi.com
          </div>
        </div>

        <div aria-hidden="true" class="relative flex w-16 shrink-0 items-center justify-center sm:w-20">
          <div
            class="relative h-0.5 w-full overflow-hidden rounded-full"
            :class="failed ? 'bg-red-300 dark:bg-red-800/70' : 'bg-gray-200 dark:bg-dark-600'"
          >
            <span
              v-if="!failed"
              class="wallet-comet absolute inset-y-0 w-9 rounded-full bg-gradient-to-r from-transparent via-primary-500 to-transparent"
              :class="{ 'wallet-comet-fast': busy || approving }"
            ></span>
          </div>
          <span
            class="absolute flex h-6 w-6 items-center justify-center rounded-full border bg-white shadow-xs transition-colors duration-300 dark:bg-dark-900"
            :class="
              failed
                ? 'border-red-400/60 text-red-500'
                : 'border-primary-500/45 text-primary-600 dark:text-primary-400'
            "
          >
            <Icon v-if="failed" name="exclamationTriangle" size="xs" />
            <Icon v-else name="arrowRight" size="xs" />
          </span>
        </div>

        <div class="min-w-0 flex-1 text-right">
          <div class="text-[11px] font-medium uppercase tracking-wide text-gray-500 dark:text-dark-400">
            {{ t('walletMove.newSite') }}
          </div>
          <div class="truncate font-mono text-xs font-semibold text-gray-900 dark:text-white">
            geiliapi.com
          </div>
        </div>
      </div>

      <!-- 3-Step Continuity Stepper -->
      <nav :aria-label="t('walletMove.title')" class="relative px-1">
        <div
          aria-hidden="true"
          class="absolute left-10 right-10 top-3.5 h-0.5 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700"
        >
          <div
            class="h-full origin-left rounded-full bg-primary-500 transition-transform duration-500 ease-out"
            :style="{ transform: `scaleX(${approving ? 1 : 0.5})` }"
          ></div>
        </div>
        <ol class="relative grid grid-cols-3">
          <li class="flex flex-col items-center gap-1.5">
            <span
              class="relative z-10 flex h-7 w-7 items-center justify-center rounded-full border border-emerald-500 bg-emerald-500 text-xs font-medium text-white shadow-xs"
            >
              <Icon name="check" size="xs" :stroke-width="2.5" />
            </span>
            <span class="text-xs font-medium text-gray-900 dark:text-white">
              {{ t('walletMove.stepStart') }}
            </span>
          </li>
          <li :aria-current="!approving ? 'step' : undefined" class="flex flex-col items-center gap-1.5">
            <span
              class="relative z-10 flex h-7 w-7 items-center justify-center rounded-full border text-xs font-medium tabular-nums transition-all duration-300"
              :class="
                approving
                  ? 'border-emerald-500 bg-emerald-500 text-white shadow-xs'
                  : 'border-primary-500 bg-primary-500 text-white shadow-[0_0_0_4px_rgba(20,184,166,0.18)]'
              "
            >
              <Icon v-if="approving" name="check" size="xs" :stroke-width="2.5" />
              <span v-else>2</span>
            </span>
            <span class="text-xs font-medium text-gray-900 dark:text-white">
              {{ t('walletMove.stepVerify') }}
            </span>
          </li>
          <li :aria-current="approving ? 'step' : undefined" class="flex flex-col items-center gap-1.5">
            <span
              class="relative z-10 flex h-7 w-7 items-center justify-center rounded-full border text-xs font-medium tabular-nums transition-all duration-300"
              :class="
                approving
                  ? 'border-primary-500 bg-primary-500 text-white shadow-[0_0_0_4px_rgba(20,184,166,0.18)]'
                  : 'border-gray-300 bg-white text-gray-500 dark:border-dark-600 dark:bg-dark-800 dark:text-dark-400'
              "
            >
              3
            </span>
            <span
              class="text-xs font-medium transition-colors duration-200"
              :class="approving ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-dark-400'"
            >
              {{ t('walletMove.stepDone') }}
            </span>
          </li>
        </ol>
      </nav>

      <!-- State Panel with Smooth Transition -->
      <Transition name="wallet-panel" mode="out-in">
        <!-- Error State -->
        <div
          v-if="failed"
          key="failed"
          class="wallet-shake space-y-4 rounded-xl border border-red-500/25 bg-red-50/70 p-4 dark:border-red-500/30 dark:bg-red-950/20"
        >
          <div class="flex items-start gap-3">
            <div
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-red-500/15 text-red-600 dark:text-red-400"
            >
              <Icon name="exclamationTriangle" size="md" />
            </div>
            <p role="alert" class="text-sm leading-6 text-gray-700 dark:text-gray-200">
              {{ t('walletMove.changed') }}
            </p>
          </div>
          <RouterLink class="btn btn-secondary w-full justify-center" to="/dashboard">
            {{ t('walletMove.back') }}
          </RouterLink>
        </div>

        <!-- Approving / Redirecting State -->
        <div
          v-else-if="approving"
          key="approving"
          role="status"
          class="flex flex-col items-center justify-center gap-4 rounded-xl border border-primary-500/25 bg-primary-500/5 px-6 py-8 text-center"
        >
          <div class="relative flex h-14 w-14 items-center justify-center">
            <span class="wallet-halo absolute inset-0 rounded-full bg-primary-500/20 blur-md"></span>
            <span
              class="wallet-orbit absolute inset-0 rounded-full border-2 border-primary-500/25 border-t-primary-500"
            ></span>
            <span
              class="relative flex h-10 w-10 items-center justify-center rounded-full border border-gray-200 bg-white text-primary-600 shadow-xs dark:border-dark-700 dark:bg-dark-900 dark:text-primary-400"
            >
              <Icon name="shield" size="md" />
            </span>
          </div>
          <p class="text-sm font-medium text-gray-900 dark:text-white">
            {{ t('walletMove.redirecting') }}
          </p>
        </div>

        <!-- Preview & Confirmation State -->
        <div v-else-if="preview" key="preview" class="space-y-4">
          <!-- Balance Hero -->
          <div
            class="wallet-stagger rounded-xl border border-gray-200/80 bg-gradient-to-br from-gray-50 to-primary-50/40 p-4 dark:border-dark-700 dark:from-dark-800/90 dark:to-dark-800/50"
          >
            <div class="flex items-center gap-2 text-xs text-gray-600 dark:text-dark-300">
              <Icon name="userCircle" size="sm" class="shrink-0 text-primary-500" />
              <span class="break-all font-medium">{{ preview.email }}</span>
            </div>
            <div class="mt-3 text-xs font-medium text-gray-500 dark:text-dark-400">
              {{ t('walletMove.amount') }}
            </div>
            <div
              class="mt-1 break-words text-3xl font-bold tracking-tight tabular-nums text-gray-900 dark:text-white"
            >
              {{ formatAmount(preview.balance) }}
            </div>
            <div
              v-if="hasAffBalance"
              class="mt-3 flex items-center justify-between gap-2 rounded-lg border border-sky-500/25 bg-sky-500/10 px-3 py-2 text-xs"
            >
              <span class="font-medium text-sky-700 dark:text-sky-300">
                {{ t('walletMove.affRewards') }}
              </span>
              <span class="font-mono font-semibold tabular-nums text-sky-700 dark:text-sky-300">
                +{{ formatAmount(preview.aff_balance || '0') }}
              </span>
            </div>
          </div>

          <!-- Destination & Combined Balance -->
          <dl
            class="wallet-stagger wallet-stagger-2 space-y-2.5 rounded-xl border border-gray-200/80 bg-white/70 p-4 text-sm dark:border-dark-700/80 dark:bg-dark-800/40"
          >
            <div class="flex items-center justify-between gap-4">
              <dt class="text-gray-500 dark:text-dark-400">{{ t('walletMove.destination') }}</dt>
              <dd class="break-all text-right font-semibold text-gray-900 dark:text-white">
                {{ preview.target || t('walletMove.create') }}
              </dd>
            </div>
            <div
              v-if="preview.target"
              class="flex items-center justify-between gap-4 border-t border-gray-100 pt-2.5 dark:border-dark-700/70"
            >
              <dt class="text-gray-500 dark:text-dark-400">{{ t('walletMove.after') }}</dt>
              <dd class="flex items-center gap-1.5 font-mono text-xs font-semibold tabular-nums sm:text-sm">
                <span class="text-gray-500 dark:text-dark-400">
                  {{ formatAmount(preview.target_balance) }}
                </span>
                <Icon name="arrowRight" size="xs" class="text-primary-500" />
                <span class="text-emerald-600 dark:text-emerald-400">
                  {{ formatAmount(combined) }}
                </span>
              </dd>
            </div>
          </dl>

          <!-- Notice & Negative Balance Warning -->
          <div
            class="wallet-stagger wallet-stagger-3 flex items-start gap-2.5 rounded-xl border border-gray-200/70 bg-gray-50/70 p-3.5 text-xs leading-5 text-gray-600 dark:border-dark-700/70 dark:bg-dark-800/40 dark:text-dark-300"
          >
            <Icon name="key" size="sm" class="mt-0.5 shrink-0 text-primary-500" />
            <p>{{ t('walletMove.notice') }}</p>
          </div>

          <div
            v-if="preview.balance.startsWith('-')"
            class="flex items-start gap-2.5 rounded-xl border border-amber-500/30 bg-amber-50/80 p-3.5 text-xs leading-5 text-amber-800 dark:border-amber-500/30 dark:bg-amber-950/25 dark:text-amber-300"
          >
            <Icon name="exclamationTriangle" size="sm" class="mt-0.5 shrink-0" />
            <p>{{ t('walletMove.debt') }}</p>
          </div>

          <!-- Actions -->
          <div class="wallet-stagger wallet-stagger-4 grid grid-cols-1 gap-2.5 pt-1 sm:grid-cols-2">
            <button
              type="button"
              class="btn btn-secondary w-full justify-center"
              :disabled="busy"
              @click="cancel"
            >
              {{ t('walletMove.cancel') }}
            </button>
            <button
              type="button"
              class="btn btn-primary group w-full justify-center gap-1.5"
              :disabled="busy"
              @click="approve"
            >
              <span>{{ t('walletMove.confirm') }}</span>
              <Icon
                name="arrowRight"
                size="sm"
                class="transition-transform duration-200 group-hover:translate-x-0.5"
              />
            </button>
          </div>
        </div>

        <!-- Initial Loading State -->
        <div
          v-else
          key="loading"
          role="status"
          class="flex flex-col items-center justify-center gap-4 rounded-xl border border-gray-200/70 bg-gray-50/60 px-6 py-8 text-center dark:border-dark-700/70 dark:bg-dark-800/40"
        >
          <div class="relative flex h-14 w-14 items-center justify-center">
            <span class="wallet-halo absolute inset-0 rounded-full bg-primary-500/15 blur-md"></span>
            <span
              class="wallet-orbit absolute inset-0 rounded-full border-2 border-primary-500/20 border-t-primary-500"
            ></span>
            <span
              class="relative flex h-10 w-10 items-center justify-center rounded-full border border-gray-200 bg-white text-primary-600 shadow-xs dark:border-dark-700 dark:bg-dark-900 dark:text-primary-400"
            >
              <Icon name="shield" size="md" />
            </span>
          </div>
          <p class="text-sm font-medium text-gray-600 dark:text-dark-300">
            {{ t('walletMove.loading') }}
          </p>
        </div>
      </Transition>
    </div>
  </AuthLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import Icon from '@/components/icons/Icon.vue'

interface Preview {
  email: string
  balance: string
  aff_balance?: string
  target: string
  target_balance: string
  proof: string
  cancel: string
}

const { t } = useI18n()
const route = useRoute()
const preview = ref<Preview>()
const busy = ref(false)
const approving = ref(false)
const failed = ref(false)
let generation = 0

const pretty = (value: string) =>
  value.includes('.') ? value.replace(/0+$/, '').replace(/\.$/, '') : value

const formatAmount = (value: string) => {
  const trimmed = value.trim()
  if (!trimmed) return '$0'
  const negative = trimmed.startsWith('-')
  const clean = pretty(negative ? trimmed.slice(1) : trimmed)
  return `${negative ? '-' : ''}$${clean || '0'}`
}

const hasAffBalance = computed(() => {
  const raw = preview.value?.aff_balance?.trim()
  if (!raw || raw.startsWith('-')) return false
  return /[1-9]/.test(raw)
})

// Sum the displayed decimal strings without rounding away debt or small balances.
const combined = computed(() => {
  if (!preview.value?.target_balance) return ''
  const amounts = [preview.value.target_balance, preview.value.balance]
  const places = Math.max(...amounts.map((v) => v.split('.')[1]?.length ?? 0))
  const total = amounts.reduce((sum, v) => {
    const [whole, fraction = ''] = v.split('.')
    return sum + BigInt(whole + fraction.padEnd(places, '0'))
  }, BigInt(0))
  if (!places) return total.toString()
  const digits = total.toString().replace('-', '').padStart(places + 1, '0')
  return pretty(
    (total < 0 ? '-' : '') + digits.slice(0, -places) + '.' + digits.slice(-places)
  )
})

watch(
  () => route.query.flow,
  async (flow) => {
    const current = ++generation
    preview.value = undefined
    approving.value = false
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
  },
  { immediate: true }
)

async function approve() {
  if (!preview.value || busy.value) return
  const current = generation
  busy.value = true
  approving.value = true
  try {
    const { data } = await apiClient.post<{ callback: string }>('/geili/approve', {
      flow: route.query.flow,
      proof: preview.value.proof
    })
    if (generation === current) window.location.replace(data.callback)
  } catch {
    if (generation === current) {
      approving.value = false
      failed.value = true
      busy.value = false
    }
  }
}

function cancel() {
  if (preview.value) window.location.replace(preview.value.cancel)
}
</script>

<style scoped>
.wallet-panel-enter-active,
.wallet-panel-leave-active {
  transition:
    opacity 240ms cubic-bezier(0.33, 1, 0.68, 1),
    transform 240ms cubic-bezier(0.33, 1, 0.68, 1);
}
.wallet-panel-enter-from {
  opacity: 0;
  transform: translateY(8px) scale(0.985);
}
.wallet-panel-leave-to {
  opacity: 0;
  transform: translateY(-6px) scale(0.985);
}

.wallet-comet {
  animation: wallet-comet 2.4s ease-in-out infinite;
}
.wallet-comet-fast {
  animation-duration: 1.1s;
}
.wallet-orbit {
  animation: wallet-spin 1.1s linear infinite;
}
.wallet-halo {
  animation: wallet-pulse 2.2s ease-in-out infinite;
}
.wallet-ping {
  animation: wallet-ping 1.8s cubic-bezier(0, 0, 0.2, 1) infinite;
}
.wallet-shake {
  animation: wallet-shake 360ms ease-in-out;
}
.wallet-stagger {
  animation: wallet-rise 280ms cubic-bezier(0.33, 1, 0.68, 1) both;
}
.wallet-stagger-2 {
  animation-delay: 45ms;
}
.wallet-stagger-3 {
  animation-delay: 90ms;
}
.wallet-stagger-4 {
  animation-delay: 135ms;
}

@keyframes wallet-comet {
  0% {
    transform: translateX(-120%);
  }
  100% {
    transform: translateX(260%);
  }
}
@keyframes wallet-spin {
  to {
    transform: rotate(360deg);
  }
}
@keyframes wallet-pulse {
  0%,
  100% {
    transform: scale(0.92);
    opacity: 0.45;
  }
  50% {
    transform: scale(1.16);
    opacity: 0.85;
  }
}
@keyframes wallet-ping {
  75%,
  100% {
    transform: scale(2);
    opacity: 0;
  }
}
@keyframes wallet-shake {
  0%,
  100% {
    transform: translateX(0);
  }
  20% {
    transform: translateX(-6px);
  }
  40% {
    transform: translateX(6px);
  }
  60% {
    transform: translateX(-4px);
  }
  80% {
    transform: translateX(4px);
  }
}
@keyframes wallet-rise {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .wallet-panel-enter-active,
  .wallet-panel-leave-active,
  .wallet-comet,
  .wallet-orbit,
  .wallet-halo,
  .wallet-ping,
  .wallet-shake,
  .wallet-stagger {
    animation: none !important;
    transition: none !important;
  }
}
</style>
