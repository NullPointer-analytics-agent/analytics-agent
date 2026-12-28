import { afterEach, describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createPinia } from 'pinia'
import App from '../App.vue'
import DialogView from '../views/DialogView.vue'

afterEach(() => {
  vi.unstubAllGlobals()
  Reflect.deleteProperty(HTMLElement.prototype, 'scrollTo')
  localStorage.clear()
})

async function submit(frames: object[]) {
  Object.defineProperty(HTMLElement.prototype, 'scrollTo', { configurable: true, value: vi.fn() })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', component: DialogView }],
  })
  await router.push('/')
  await router.isReady()
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(frames.map((f) => JSON.stringify(f)).join('\n'))),
  )
  const wrapper = mount(App, {
    global: { plugins: [router, createPinia()], stubs: { AnalysisDetails: true } },
  })
  const input = wrapper.get('#dialog-requirements')
  await input.setValue('Test requirements')
  await input.trigger('keydown', { key: 'Enter', ctrlKey: true })
  await flushPromises()
  wrapper.unmount()
  return JSON.parse(localStorage.getItem('analytics-agent-sessions-guest') ?? '[]')[0]
}

describe('App analysis stream', () => {
  const model = { type: 'parsed_behaviour_model_dto', Definitions: [] }
  it('does not report success on a truncated stream', async () => {
    const session = await submit([model])
    expect(session.status).toBe('warning')
    expect(session.statusText).toBe('Проверка не завершена')
  })
  it('preserves the original violation and hides a rejected draft', async () => {
    const result = { status: 'CHECK_COMPLETED', results: [{ status: 'PROPERTY_VIOLATED' }] }
    const session = await submit([
      model,
      { type: 'model_checker_result', result },
      { type: 'fixed_prompt_dto', FixedPrompt: 'draft', Comment: '' },
      { type: 'orchestrator_error', stage: 'correction', message: 'failed' },
    ])
    expect(session.fixedPrompt).toBeUndefined()
    expect(session.checkerResult).toEqual(result)
    expect(session.explanationError).toBeTruthy()
  })
})
