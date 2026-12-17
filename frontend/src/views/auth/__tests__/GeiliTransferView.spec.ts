import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import GeiliTransferView from '@/views/auth/GeiliTransferView.vue'

const { routeState, apiPostMock, replaceMock } = vi.hoisted(() => ({
  routeState: {
    query: {} as Record<string, unknown>
  },
  apiPostMock: vi.fn(),
  replaceMock: vi.fn()
}))

vi.mock('vue-router', () => ({
  useRoute: () => routeState
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    post: (...args: unknown[]) => apiPostMock(...args)
  }
}))

vi.mock('@/components/layout/AuthLayout.vue', () => ({
  default: {
    template: '<div data-testid="auth-layout"><slot /></div>'
  }
}))

function mountView() {
  return mount(GeiliTransferView, {
    global: {
      stubs: {
        RouterLink: {
          props: ['to'],
          template: '<a :href="to"><slot /></a>'
        },
        Transition: {
          props: ['name', 'mode'],
          template: '<slot />'
        }
      }
    }
  })
}

describe('GeiliTransferView', () => {
  beforeEach(() => {
    routeState.query = {}
    apiPostMock.mockReset()
    replaceMock.mockReset()
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { replace: replaceMock }
    })
  })

  it('renders formatted balance, exact combined projection, and redirects on confirm', async () => {
    const flow = 'a'.repeat(64)
    routeState.query = { flow }
    apiPostMock.mockImplementation((url: string) => {
      if (url === '/geili/preview') {
        return Promise.resolve({
          data: {
            email: 'alice@example.com',
            balance: '12.3750',
            aff_balance: '19.75000000',
            target: 'a***e (ID 42)',
            target_balance: '10.125',
            proof: 'proof-token-1',
            cancel: 'https://geiliapi.com/'
          }
        })
      }
      if (url === '/geili/approve') {
        return Promise.resolve({
          data: { callback: 'https://geiliapi.com/geili-transfer#flow=abc&code=def' }
        })
      }
      return Promise.reject(new Error(`Unexpected POST ${url}`))
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('alice@example.com')
    expect(wrapper.text()).toContain('$12.375')
    expect(wrapper.text()).toContain('walletMove.affRewards')
    expect(wrapper.text()).toContain('+$19.75')
    expect(wrapper.text()).toContain('$10.125')
    expect(wrapper.text()).toContain('$22.5')
    expect(wrapper.text()).toContain('a***e (ID 42)')

    const confirmBtn = wrapper.findAll('button').find((b) => b.text().includes('walletMove.confirm'))
    expect(confirmBtn).toBeDefined()
    await confirmBtn!.trigger('click')
    await flushPromises()

    expect(apiPostMock).toHaveBeenCalledWith('/geili/approve', {
      flow,
      proof: 'proof-token-1'
    })
    expect(replaceMock).toHaveBeenCalledWith(
      'https://geiliapi.com/geili-transfer#flow=abc&code=def'
    )
  })

  it('shows negative balance warning and navigates to cancel URL', async () => {
    const flow = 'b'.repeat(64)
    routeState.query = { flow }
    apiPostMock.mockResolvedValueOnce({
      data: {
        email: 'debt@example.com',
        balance: '-5.50',
        target: '',
        target_balance: '',
        proof: 'proof-token-2',
        cancel: 'https://geiliapi.com/'
      }
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('-$5.5')
    expect(wrapper.text()).toContain('walletMove.debt')
    expect(wrapper.text()).toContain('walletMove.create')

    const cancelBtn = wrapper.findAll('button').find((b) => b.text().includes('walletMove.cancel'))
    await cancelBtn!.trigger('click')
    expect(replaceMock).toHaveBeenCalledWith('https://geiliapi.com/')
  })

  it('shows error state and dashboard link when flow parameter is invalid', async () => {
    routeState.query = { flow: 'not-a-valid-flow' }

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[role="alert"]').text()).toContain('walletMove.changed')
    expect(wrapper.find('a[href="/dashboard"]').exists()).toBe(true)
    expect(apiPostMock).not.toHaveBeenCalled()
  })
})
