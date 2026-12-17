<template>
  <div
    v-if="!hidden"
    data-testid="geili-migration-banner"
    role="region"
    :aria-label="t('walletMove.bannerAriaLabel')"
    class="geili-migration-banner relative z-30 overflow-hidden border-b border-emerald-300/35 bg-gradient-to-r from-emerald-600 via-teal-600 to-cyan-600 text-white shadow-[0_6px_22px_-6px_rgba(13,148,136,0.55)] dark:border-emerald-400/30 dark:from-emerald-600 dark:via-teal-500 dark:to-cyan-600"
  >
    <!-- Animated luminous sheen sweep -->
    <div aria-hidden="true" class="geili-banner-sheen pointer-events-none absolute inset-0"></div>

    <!-- Subtle highlight top edge -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-white/55 to-transparent"
    ></div>

    <div
      class="relative mx-auto flex max-w-7xl flex-wrap items-center justify-center gap-x-3 gap-y-2 px-3 py-2.5 text-center sm:flex-nowrap sm:justify-between sm:px-5 sm:text-left"
    >
      <div class="flex min-w-0 flex-wrap items-center justify-center gap-2 sm:flex-nowrap sm:justify-start sm:gap-2.5">
        <!-- Pulsing gold event badge -->
        <span
          class="inline-flex shrink-0 items-center gap-1.5 rounded-full bg-amber-300 px-2.5 py-0.5 text-xs font-extrabold tracking-wide text-amber-950 shadow-xs ring-1 ring-amber-100/80"
        >
          <span class="relative flex h-2 w-2">
            <span
              class="geili-banner-ping absolute inline-flex h-full w-full rounded-full bg-amber-600 opacity-75"
            ></span>
            <span class="relative inline-flex h-2 w-2 rounded-full bg-amber-700"></span>
          </span>
          <svg
            aria-hidden="true"
            class="h-3.5 w-3.5 shrink-0"
            viewBox="0 0 24 24"
            fill="currentColor"
          >
            <path
              d="M9.813 15.904L9 18.75l-.813-2.846a4.5 4.5 0 00-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 003.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 003.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 00-3.09 3.09zM18.259 8.715L18 9.75l-.259-1.035a3.375 3.375 0 00-2.455-2.456L14.25 6l1.036-.259a3.375 3.375 0 002.455-2.456L18 2.25l.259 1.035a3.375 3.375 0 002.456 2.456L21.75 6l-1.035.259a3.375 3.375 0 00-2.456 2.456z"
            />
          </svg>
          <span>{{ t('walletMove.bannerBadge') }}</span>
        </span>

        <!-- Desktop headline -->
        <p class="hidden min-w-0 items-center gap-1.5 text-sm font-semibold leading-snug text-white drop-shadow-[0_1px_1px_rgba(0,0,0,0.18)] sm:flex">
          <span>{{ t('walletMove.bannerPrefix') }}</span>
          <span
            class="inline-flex shrink-0 items-center rounded-md border border-white/30 bg-white/15 px-1.5 py-0.5 font-mono text-xs font-bold tracking-tight text-white backdrop-blur-xs"
          >
            geiliapi.com
          </span>
          <span class="truncate">{{ t('walletMove.bannerSuffix') }}</span>
        </p>

        <!-- Mobile headline -->
        <p class="text-xs font-semibold leading-snug text-white sm:hidden">
          {{ t('walletMove.bannerCompact') }}
        </p>
      </div>

      <!-- High-contrast CTA pill button -->
      <a
        :href="MIGRATION_URL"
        data-testid="geili-migration-cta"
        class="group inline-flex shrink-0 items-center gap-1.5 rounded-full bg-white px-4 py-1.5 text-xs font-extrabold text-emerald-700 shadow-[0_2px_14px_rgba(255,255,255,0.42)] ring-2 ring-white/40 transition-all duration-200 hover:-translate-y-0.5 hover:bg-amber-50 hover:text-emerald-800 hover:shadow-[0_6px_18px_rgba(255,255,255,0.52)] focus:outline-none focus-visible:ring-2 focus-visible:ring-amber-300 focus-visible:ring-offset-2 focus-visible:ring-offset-teal-600 sm:text-sm"
      >
        <span>{{ t('walletMove.bannerCta') }}</span>
        <svg
          aria-hidden="true"
          class="h-4 w-4 transition-transform duration-200 group-hover:translate-x-0.5"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="2.5"
        >
          <path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5L21 12m0 0l-7.5 7.5M21 12H3" />
        </svg>
      </a>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ hidden?: boolean }>(), { hidden: false })

const { t } = useI18n()

const MIGRATION_URL = 'https://geiliapi.com/geili-transfer'
</script>

<style scoped>
.geili-banner-sheen {
  background: linear-gradient(
    110deg,
    transparent 20%,
    rgba(255, 255, 255, 0.16) 46%,
    rgba(255, 255, 255, 0.28) 50%,
    rgba(255, 255, 255, 0.16) 54%,
    transparent 80%
  );
  background-size: 220% 100%;
  animation: geili-sheen-sweep 4.8s ease-in-out infinite;
}

.geili-banner-ping {
  animation: geili-ping-dot 1.8s cubic-bezier(0, 0, 0.2, 1) infinite;
}

@keyframes geili-sheen-sweep {
  0% {
    background-position: 180% 0;
  }
  100% {
    background-position: -80% 0;
  }
}

@keyframes geili-ping-dot {
  0% {
    transform: scale(1);
    opacity: 0.85;
  }
  75%,
  100% {
    transform: scale(2.2);
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .geili-banner-sheen,
  .geili-banner-ping {
    animation: none;
  }
}
</style>
