import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AnalysisDetails from '../components/chat/AnalysisDetails.vue'
import type { AnalysisTurn } from '../components/chat/types'
import type { CompareToken, ParsedBehaviourModelDto, PropertyResult } from '../api/behaviour'

const token: CompareToken = {
  token_type: 'compare_operand',
  ReferencedVariableName: 'Status',
  OperatorType: 'Equal',
  Value: { EnumValue: 'Closed', IntValue: null, BoolValue: null },
  LeftIsVariable: true,
}

const model: ParsedBehaviourModelDto = {
  type: 'parsed_behaviour_model_dto',
  Definitions: [],
  InitialStates: [],
  Transitions: [],
  Properties: [
    {
      PropertyType: 'ReachableTerminal',
      Guard: { TokenListLength: 1, Infix: [token], Rpn: [token], TreeRoot: null },
    },
    { PropertyType: 'DeadlockFree', Guard: null },
  ],
}

function createTurn(status: PropertyResult['status']): AnalysisTurn {
  const result: PropertyResult = {
    property_id: 'Property1',
    property_type: 'reachable_terminal',
    status,
  }
  if (status === 'PROPERTY_HOLDS') {
    result.witness = {
      steps: [
        { number: 1, state: { Status: 'Open' } },
        { number: 2, transition: 'Close', state: { Status: 'Closed' } },
      ],
    }
  }
  return {
    requirements: 'Закрыто — финальное состояние.',
    status: status === 'PROPERTY_HOLDS' ? 'success' : 'warning',
    statusText: '',
    model,
    checkerResult: {
      status:
        status === 'TIMEOUT' || status === 'ENGINE_ERROR' ? 'CHECK_INCOMPLETE' : 'CHECK_COMPLETED',
      engine: 'TLC',
      results: [
        result,
        { property_id: 'Property2', property_type: 'deadlock_free', status: 'PROPERTY_HOLDS' },
      ],
    },
  }
}

describe('ReachableTerminal', () => {
  it('displays a reachable final state in the model and checker, with its witness', () => {
    const wrapper = mount(AnalysisDetails, { props: { turn: createTurn('PROPERTY_HOLDS') } })
    expect(wrapper.findAll('.prop-reachableterminal').map((badge) => badge.text())).toEqual([
      'Достижимость финала',
      'Достижимость финала',
    ])
    const result = wrapper.get('.checker-results .property-card')
    expect(result.text()).toContain('Достижим')
    expect(result.text()).toMatch(/Status\s+==\s+Closed/)
    expect(result.get('.trace-witness').text()).toContain('Путь к финальному состоянию')
    expect(result.get('.trace-flag').text()).toBe('Финал достигнут')
    expect(wrapper.get('.checker-results .prop-deadlockfree').text()).toBe('Отсутствие тупиков')
    wrapper.unmount()
  })

  it('shows an unreachable final without inventing a counterexample', () => {
    const wrapper = mount(AnalysisDetails, { props: { turn: createTurn('PROPERTY_VIOLATED') } })
    const result = wrapper.get('.checker-results .property-card')
    expect(result.get('.checker-badge').text()).toBe('Недостижим')
    expect(result.get('.checker-badge').classes()).toContain('error')
    expect(result.find('.checker-trace').exists()).toBe(false)
    wrapper.unmount()
  })

  it('uses the new label for remaining violations and repeat verification', () => {
    const turn = createTurn('PROPERTY_VIOLATED')
    turn.fixedPrompt = {
      text: 'Исправленные требования',
      comment: '',
      verified: false,
      checkerResult: turn.checkerResult,
      model,
    }
    turn.showFixedPrompt = true
    const wrapper = mount(AnalysisDetails, { props: { turn } })
    const remaining = wrapper.get('.fixed-violations-list .property-card')
    expect(remaining.get('.property-badge').text()).toBe('Достижимость финала')
    expect(remaining.get('.checker-badge').text()).toBe('Недостижим')
    const repeated = wrapper.get('.fixed-prompt-checker .property-card')
    expect(repeated.get('.property-badge').classes()).toContain('prop-reachableterminal')
    expect(repeated.get('.checker-badge').text()).toBe('Недостижим')
    expect(repeated.get('.property-guard').text()).toMatch(/Status\s+==\s+Closed/)
    wrapper.unmount()
  })

  it('keeps a timeout separate from an unreachable final', () => {
    const wrapper = mount(AnalysisDetails, { props: { turn: createTurn('TIMEOUT') } })
    const result = wrapper.get('.checker-results .property-card')
    expect(result.get('.checker-badge').text()).toBe('Таймаут')
    expect(result.get('.checker-badge').classes()).toContain('warning')
    wrapper.unmount()
  })
})
