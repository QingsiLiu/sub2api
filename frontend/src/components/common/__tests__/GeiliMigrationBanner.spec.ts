import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import GeiliMigrationBanner from '../GeiliMigrationBanner.vue'

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

describe('GeiliMigrationBanner', () => {
  it('renders prominent migration banner with direct link to new site transfer page', () => {
    const wrapper = mount(GeiliMigrationBanner)
    const banner = wrapper.get('[data-testid="geili-migration-banner"]')
    expect(banner.attributes('role')).toBe('region')
    expect(banner.text()).toContain('walletMove.bannerBadge')
    expect(banner.text()).toContain('geiliapi.com')

    const cta = wrapper.get('[data-testid="geili-migration-cta"]')
    expect(cta.attributes('href')).toBe('https://geiliapi.com/geili-transfer')
    expect(cta.text()).toContain('walletMove.bannerCta')
  })

  it('hides banner when hidden prop is true', () => {
    const wrapper = mount(GeiliMigrationBanner, {
      props: { hidden: true },
    })
    expect(wrapper.find('[data-testid="geili-migration-banner"]').exists()).toBe(false)
  })
})
