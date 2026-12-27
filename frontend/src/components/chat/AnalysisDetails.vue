<script setup lang="ts">
import { computed, ref } from 'vue'
import ExpressionTree from './ExpressionTree.vue'
import { EXAMPLE_PROMPTS } from './examples'
import type {
  CompareToken,
  ParsedExpression,
  Token,
  ValueContainer,
  PropertyType,
  PropertyResult,
  Step,
  Trace,
} from '@/api/behaviour'
import type { AnalysisTurn } from './types'

const emit = defineEmits<{
  (e: 'apply-fix', text: string): void
  (e: 'show-fix', turn: AnalysisTurn): void
  (e: 'retry'): void
}>()
const props = defineProps<{
  turn: AnalysisTurn
  isLast?: boolean
  busy?: boolean
}>()
const modelResult = computed(() => props.turn.model)
const checkerResult = computed(() => props.turn.checkerResult)
const modelCollapsed = ref(true)
const checkerCollapsed = ref(true)
const checkerCounts = computed(() => {
  const results = checkerResult.value?.results ?? []
  return {
    holds: results.filter((r) => r.status === 'PROPERTY_HOLDS').length,
    violated: results.filter((r) => r.status === 'PROPERTY_VIOLATED').length,
    other: results.filter((r) => r.status === 'TIMEOUT' || r.status === 'ENGINE_ERROR').length,
  }
})

const checkerNotice = computed(() => {
  const result = checkerResult.value
  if (!result) return null
  const results = result.results ?? []
  const parts: string[] = []
  if (results.some((r) => r.status === 'TIMEOUT')) {
    parts.push(
      'Model Checker не успел проверить часть правил (истёк таймаут). Попробуйте упростить требования: уменьшите диапазоны чисел или уберите лишние переменные.',
    )
  }
  if (results.some((r) => r.status === 'ENGINE_ERROR')) {
    parts.push(
      'Движок проверки вернул ошибку для части правил — подробности в блоке «Результаты проверки».',
    )
  }
  if (result.status !== 'CHECK_COMPLETED' && !parts.length) {
    parts.push('Проверка завершилась не полностью, поэтому выводы ниже могут быть неточными.')
  }
  if (result.error) parts.push(result.error)
  return parts.length ? parts.join(' ') : null
})

const fixedViolations = computed(() => {
  const fp = props.turn.fixedPrompt
  if (!fp || fp.verified !== false) return []
  const results = fp.checkerResult?.results ?? []
  return results.filter((r) => r.status !== 'PROPERTY_HOLDS')
})

const fixedModel = computed(() => props.turn.fixedPrompt?.model ?? null)
const fixedChecker = computed(() => props.turn.fixedPrompt?.checkerResult ?? null)

const fixedModelCollapsed = ref(true)
const fixedCheckerCollapsed = ref(true)

const fixedCheckerCounts = computed(() => {
  const results = fixedChecker.value?.results ?? []
  return {
    holds: results.filter((r) => r.status === 'PROPERTY_HOLDS').length,
    violated: results.filter((r) => r.status === 'PROPERTY_VIOLATED').length,
    other: results.filter((r) => r.status === 'TIMEOUT' || r.status === 'ENGINE_ERROR').length,
  }
})

function fixedMatchedGuard(result: PropertyResult, index: number): ParsedExpression | null {
  const property = fixedModel.value?.Properties?.[index]
  if (!property?.Guard?.Infix?.length) return null
  if (
    normalizePropertyType(property.PropertyType) !== normalizePropertyType(result.property_type)
  ) {
    return null
  }
  return property.Guard
}

function fixedPropertyFormula(result: PropertyResult, index: number): string | null {
  const guard = fixedMatchedGuard(result, index)
  return guard ? formatExpression(guard) : null
}

function formatValue(value: ValueContainer): string {
  if (value?.IntValue != null) return String(value.IntValue)
  if (value?.BoolValue != null) return String(value.BoolValue)
  if (value?.EnumValue != null) return value.EnumValue
  return 'Не задано'
}

function formatToken(token: Token): string {
  if (token.token_type === 'operator') {
    const operators: Record<string, string> = {
      And: 'AND',
      Or: 'OR',
      Not: 'NOT',
      LeftBracket: '(',
      RightBracket: ')',
    }

    return operators[token.OperatorType] ?? '?'
  }

  const parts = tokenParts(token)
  return `${parts.left}  ${parts.op} ${parts.right}`
}

const compareSymbols: Record<string, string> = {
  Equal: '==',
  NotEqual: '!=',
  Greater: '>',
  Less: '<',
  GreaterOrEqual: '>=',
  LessOrEqual: '<=',
}

function tokenParts(token: CompareToken) {
  const variable = token.ReferencedVariableName
  const value = formatValue(token.Value)
  const op = compareSymbols[token.OperatorType] ?? '?'
  return token.LeftIsVariable
    ? { left: variable, op, right: value, variableOnLeft: true }
    : { left: value, op, right: variable, variableOnLeft: false }
}

type ExpressionTreeNode =
  | {
      kind: 'operator'
      label: string
      children: ExpressionTreeNode[]
    }
  | {
      kind: 'operand'
      label: string
      parts?: { left: string; op: string; right: string; variableOnLeft: boolean }
    }

function buildExpressionTree(rpn: Token[] | null): ExpressionTreeNode | null {
  if (!rpn?.length) return null

  const stack: ExpressionTreeNode[] = []

  for (const token of rpn) {
    if (token.token_type === 'operator') {
      switch (token.OperatorType) {
        case 'Not': {
          if (stack.length < 1) return null
          const child = stack.pop()!
          stack.push({
            kind: 'operator',
            label: 'NOT',
            children: [child],
          })
          break
        }

        case 'And':
        case 'Or': {
          if (stack.length < 2) return null
          const right = stack.pop()!
          const left = stack.pop()!
          stack.push({
            kind: 'operator',
            label: token.OperatorType.toUpperCase(),
            children: [left, right],
          })
          break
        }

        case 'LeftBracket':
        case 'RightBracket':
          return null

        default:
          return null
      }
    } else {
      stack.push({
        kind: 'operand',
        label: formatToken(token),
        parts: tokenParts(token),
      })
    }
  }
  if (stack.length !== 1) return null
  const [root] = stack
  if (!root) return null
  return root
}

function treeOf(expression: ParsedExpression | null): ExpressionTreeNode | null {
  const root = buildExpressionTree(expression?.Rpn ?? null)
  return root?.kind === 'operator' ? root : null
}

function formatExpression(
  expression: ParsedExpression | null,
  fallback = 'Нет дополнительных условий',
): string {
  if (!expression || !expression.Infix?.length) return fallback

  return (expression.Infix ?? []).map(formatToken).join(' ')
}

function formatPropertyName(type: PropertyType): string {
  const names: Record<PropertyType, string> = {
    Invariant: 'Инвариант',
    Reachable: 'Достижимость',
    ReachableTerminal: 'Достижимость финала',
    ForbiddenState: 'Запрещённое состояние',
    DeadlockFree: 'Отсутствие тупиков',
  }

  return names[type] ?? 'Неизвестное свойство'
}

const checkerPropertyNames: Record<string, string> = {
  invariant: 'Инвариант',
  reachable: 'Достижимость',
  reachable_terminal: 'Достижимость финала',
  forbidden_state: 'Запрещённое состояние',
  deadlock_free: 'Отсутствие тупиков',
}

const propertyStatusTexts: Record<string, string> = {
  PROPERTY_HOLDS: 'Выполняется',
  PROPERTY_VIOLATED: 'Нарушено',
  TIMEOUT: 'Таймаут',
  ENGINE_ERROR: 'Ошибка движка',
}

function formatPropertyStatus(result: PropertyResult): string {
  if (result.property_type === 'reachable_terminal') {
    if (result.status === 'PROPERTY_HOLDS') return 'Достижим'
    if (result.status === 'PROPERTY_VIOLATED') return 'Недостижим'
  }
  return propertyStatusTexts[result.status] ?? result.status
}

const propertyStatusClasses: Record<string, string> = {
  PROPERTY_HOLDS: 'success',
  PROPERTY_VIOLATED: 'error',
  TIMEOUT: 'warning',
  ENGINE_ERROR: 'error',
}

function normalizePropertyType(type: string): string {
  return type.replace(/_/g, '').toLowerCase()
}

function matchedGuard(result: PropertyResult, index: number): ParsedExpression | null {
  const property = modelResult.value?.Properties?.[index]
  if (!property?.Guard?.Infix?.length) return null
  if (
    normalizePropertyType(property.PropertyType) !== normalizePropertyType(result.property_type)
  ) {
    return null
  }
  return property.Guard
}

function propertyFormula(result: PropertyResult, index: number): string | null {
  const guard = matchedGuard(result, index)
  return guard ? formatExpression(guard) : null
}

interface TraceVar {
  name: string
  value: string
  prev?: string
  changed: boolean
}

interface TraceRow {
  step: Step
  vars: TraceVar[]
}

type TraceKind = 'counterexample' | 'witness'

const canApplyFix = computed(() => {
  const text = props.turn.fixedPrompt?.text?.trim() ?? ''
  return !!text && text !== (props.turn.requirements ?? '').trim()
})

function traceRows(trace: Trace): TraceRow[] {
  let previous: Step['state'] | null = null
  return trace.steps.map((step) => {
    const before = previous
    const vars = Object.entries(step.state).map(([name, value]) => {
      const changed = before !== null && before[name] !== value
      return {
        name,
        value: String(value),
        prev: changed && before !== null && name in before ? String(before[name]) : undefined,
        changed,
      }
    })
    previous = step.state
    return { step, vars }
  })
}

function tracesOf(result: PropertyResult): { kind: TraceKind; title: string; rows: TraceRow[] }[] {
  const traces: { kind: TraceKind; title: string; rows: TraceRow[] }[] = []
  if (result.counterexample) {
    traces.push({
      kind: 'counterexample',
      title: 'Контрпример',
      rows: traceRows(result.counterexample),
    })
  }
  if (result.witness) {
    traces.push({
      kind: 'witness',
      title:
        result.property_type === 'reachable_terminal'
          ? 'Путь к финальному состоянию'
          : 'Свидетельство достижимости',
      rows: traceRows(result.witness),
    })
  }
  return traces
}
</script>

<template>
  <div class="chat-answer">
    <h3>Агент-аналитик</h3>

    <div
      v-if="turn.errorInfo"
      class="answer-notice"
      :class="turn.errorInfo.tone"
      :role="turn.errorInfo.tone === 'error' ? 'alert' : 'status'"
    >
      <p class="answer-notice-title">{{ turn.errorInfo.title }}</p>
      <p v-if="turn.errorInfo.hint" class="answer-notice-text">{{ turn.errorInfo.hint }}</p>
      <p v-if="turn.errorInfo.reason" class="answer-notice-reason">
        <span>Ответ агента:</span> {{ turn.errorInfo.reason }}
      </p>
      <details v-if="turn.errorInfo.details" class="answer-notice-details">
        <summary>Технические подробности</summary>
        <pre>{{ turn.errorInfo.details }}</pre>
      </details>
      <div
        v-if="isLast && (turn.errorInfo.retryable || turn.errorInfo.suggestExample)"
        class="answer-notice-actions"
      >
        <button
          v-if="turn.errorInfo.retryable"
          type="button"
          class="notice-button"
          :disabled="busy"
          @click="emit('retry')"
        >
          Повторить запрос
        </button>
        <template v-if="turn.errorInfo.suggestExample">
          <span class="answer-notice-label">Попробуйте пример:</span>
          <button
            v-for="example in EXAMPLE_PROMPTS"
            :key="example.id"
            type="button"
            class="notice-button"
            :disabled="busy"
            @click="emit('apply-fix', example.text)"
          >
            {{ example.title }}
          </button>
        </template>
      </div>
    </div>
    <p v-else-if="turn.status === 'error'" class="error-content">{{ turn.statusText }}</p>

    <p v-if="checkerCounts.violated" class="checker-badge error">Обнаружены нарушения модели</p>
    <p
      v-else-if="
        checkerResult?.status === 'CHECK_COMPLETED' &&
        checkerCounts.holds &&
        !checkerCounts.other &&
        turn.status !== 'error'
      "
      class="checker-badge success"
    >
      Свойства построенной модели выполнены
    </p>
    <p v-else-if="checkerResult" class="checker-badge warning">
      Проверка не подтверждена полностью
    </p>

    <p v-if="checkerNotice" class="answer-notice warning" role="status">
      <span class="answer-notice-text">{{ checkerNotice }}</span>
    </p>

    <div v-if="turn.explanationError" class="answer-notice warning" role="status">
      <p class="answer-notice-text">{{ turn.explanationError }}</p>
      <div v-if="isLast" class="answer-notice-actions">
        <button type="button" class="notice-button" :disabled="busy" @click="emit('retry')">
          Повторить запрос
        </button>
      </div>
    </div>

    <div v-if="modelResult || checkerResult" class="result-sections-wrapper">
      <section v-if="modelResult" class="result-panel">
        <button
          type="button"
          class="result-panel-header"
          :aria-expanded="!modelCollapsed"
          @click="modelCollapsed = !modelCollapsed"
        >
          <span class="result-panel-title">Построенная модель</span>
          <span class="result-panel-meta">
            Переменных: {{ modelResult.Definitions.length }} · Переходов:
            {{ modelResult.Transitions.length }} · Свойств:
            {{ modelResult.Properties.length }}
          </span>
          <span class="result-panel-chevron" :class="{ collapsed: modelCollapsed }"></span>
        </button>
        <div v-show="!modelCollapsed" class="result-panel-body">
          <p class="panel-lead">
            Так агент понял ваш текст: переменные, начальное состояние, события и правила, которые
            проверяются. Если здесь что-то не соответствует задумке — уточните это в требованиях.
          </p>
          <section class="result-section">
            <h3 class="result-section-title">Переменные состояния</h3>
            <div class="behaviour-table">
              <div class="behaviour-table-header">
                <div>Переменная</div>
                <div>Тип</div>
                <div>Допустимые значения</div>
              </div>
              <div
                v-for="def in modelResult.Definitions"
                :key="def.VariableName"
                class="behaviour-table-row"
              >
                <div class="behaviour-var-name">{{ def.VariableName }}</div>
                <div class="behaviour-var-type">
                  <span class="type-badge" :class="'type-' + def.VariableType.toLowerCase()">
                    {{ def.VariableType }}
                  </span>
                </div>
                <div class="behaviour-var-values">
                  <template v-if="def.VariableType === 'Enum'">
                    <span v-for="val in def.EnumValues" :key="val" class="value-badge">{{
                      val
                    }}</span>
                  </template>
                  <template v-else-if="def.VariableType === 'Integer'">
                    <span class="value-badge">{{ def.IntegerMin }} — {{ def.IntegerMax }}</span>
                  </template>
                  <template v-else>
                    <span class="value-badge">true, false</span>
                  </template>
                </div>
              </div>
            </div>
          </section>
          <section class="result-section">
            <h3 class="result-section-title">Начальное состояние</h3>
            <div class="initial-state-card">
              <div
                v-for="init in modelResult.InitialStates"
                :key="init.ReferencedVariableName"
                class="initial-state-item"
              >
                <span class="init-var-name">{{ init.ReferencedVariableName }}</span>
                <span class="init-eq">=</span>
                <span class="init-val">{{ formatValue(init.Value) }}</span>
              </div>
            </div>
          </section>
          <section v-if="modelResult" class="result-section">
            <h3 class="result-section-title">Проверяемые свойства</h3>
            <div class="properties-list">
              <div
                v-for="(prop, index) in modelResult?.Properties"
                :key="index"
                class="property-card"
              >
                <div class="property-header">
                  <span class="property-badge" :class="'prop-' + prop.PropertyType.toLowerCase()">
                    {{ formatPropertyName(prop.PropertyType) }}
                  </span>
                </div>
                <div class="property-guard">
                  <code>{{ formatExpression(prop.Guard) }}</code>
                </div>
                <details v-if="treeOf(prop.Guard)" class="tree-details">
                  <summary>Дерево разбора условия</summary>
                  <div class="tree-scroll">
                    <ExpressionTree :node="treeOf(prop.Guard)" />
                  </div>
                  <p class="tree-legend">
                    AND — выполняются оба условия · OR — хотя бы одно · NOT — условие не выполняется
                  </p>
                </details>
              </div>
            </div>
          </section>
          <section class="result-section">
            <h3 class="result-section-title">Переходы (События)</h3>
            <div class="transitions-grid">
              <div
                v-for="transition in modelResult.Transitions"
                :key="transition.Name"
                class="transition-card"
              >
                <div class="transition-header">
                  <span class="transition-name">{{ transition.Name }}</span>
                </div>
                <div class="transition-body">
                  <div class="transition-row">
                    <span class="transition-label">Условие (Guard):</span>
                    <code class="transition-code">
                      {{ formatExpression(transition.Guard, 'Всегда') }}
                    </code>
                    <details v-if="treeOf(transition.Guard)" class="tree-details">
                      <summary>Дерево разбора условия</summary>
                      <div class="tree-scroll">
                        <ExpressionTree :node="treeOf(transition.Guard)" />
                      </div>
                      <p class="tree-legend">
                        AND — выполняются оба условия · OR — хотя бы одно · NOT — условие не
                        выполняется
                      </p>
                    </details>
                  </div>
                  <div class="transition-row">
                    <span class="transition-label">Эффекты:</span>
                    <div class="transition-effects">
                      <span
                        v-for="effect in transition.Effects"
                        :key="effect.ReferencedVariableName"
                        class="effect-badge"
                      >
                        {{ effect.ReferencedVariableName }} := {{ formatValue(effect.Value) }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </section>
        </div>
      </section>
    </div>

    <section v-if="checkerResult" class="result-panel">
      <button
        type="button"
        class="result-panel-header"
        :aria-expanded="!checkerCollapsed"
        @click="checkerCollapsed = !checkerCollapsed"
      >
        <span class="result-panel-title">Результаты проверки</span>
        <span class="result-panel-aside">
          <span v-if="checkerResult.status !== 'CHECK_COMPLETED'" class="checker-badge warning">
            Не завершена
          </span>
          <span v-if="checkerCounts.holds" class="checker-badge success">
            Выполняется: {{ checkerCounts.holds }}
          </span>
          <span v-if="checkerCounts.violated" class="checker-badge error">
            Нарушено: {{ checkerCounts.violated }}
          </span>
          <span v-if="checkerCounts.other" class="checker-badge warning">
            Не проверено: {{ checkerCounts.other }}
          </span>
          <span class="result-panel-chevron" :class="{ collapsed: checkerCollapsed }"></span>
        </span>
      </button>
      <div v-show="!checkerCollapsed" class="result-panel-body">
        <p class="panel-lead">
          Для каждого свойства показан результат проверки. Для достижимости достаточно одного пути к
          цели. Финальное состояние разрешает завершение процесса и не считается тупиком. Если
          проверка нашла путь к цели или контрпример, ниже показаны его шаги.
        </p>
        <div class="checker-summary">
          <span
            class="checker-badge"
            :class="checkerResult.status === 'CHECK_COMPLETED' ? 'success' : 'warning'"
          >
            {{
              checkerResult.status === 'CHECK_COMPLETED'
                ? 'Проверка завершена'
                : 'Проверка не завершена'
            }}
          </span>
          <span v-if="checkerResult.engine" class="checker-engine">
            Движок: {{ checkerResult.engine }}
          </span>
        </div>
        <p v-if="checkerResult.error" class="error-content">{{ checkerResult.error }}</p>
        <div class="properties-list checker-results">
          <div
            v-for="(res, index) in checkerResult.results ?? []"
            :key="`${res.property_id}-${index}`"
            class="property-card"
          >
            <div class="property-header">
              <span
                class="property-badge"
                :class="'prop-' + normalizePropertyType(res.property_type)"
              >
                {{ checkerPropertyNames[res.property_type] ?? res.property_type }}
              </span>
              <span class="checker-badge" :class="propertyStatusClasses[res.status]">
                {{ formatPropertyStatus(res) }}
              </span>
            </div>
            <div v-if="propertyFormula(res, index)" class="property-guard">
              <code>{{ propertyFormula(res, index) }}</code>
            </div>
            <details v-if="treeOf(matchedGuard(res, index))" class="tree-details">
              <summary>Дерево разбора условия</summary>
              <div class="tree-scroll">
                <ExpressionTree :node="treeOf(matchedGuard(res, index))" />
              </div>
              <p class="tree-legend">
                AND — выполняются оба условия · OR — хотя бы одно · NOT — условие не выполняется
              </p>
            </details>
            <p v-if="res.error" class="error-content">{{ res.error }}</p>
            <div
              v-for="item in tracesOf(res)"
              :key="item.kind"
              class="checker-trace"
              :class="'trace-' + item.kind"
            >
              <div class="checker-trace-title">
                <span>{{ item.title }}</span>
                <span class="trace-count">Шагов: {{ item.rows.length }}</span>
              </div>
              <p class="trace-hint">Подсвечены переменные, изменившиеся на этом шаге</p>
              <ol class="trace-timeline">
                <li
                  v-for="(row, i) in item.rows"
                  :key="row.step.number"
                  class="trace-step"
                  :class="{ 'is-last': i === item.rows.length - 1 }"
                >
                  <span class="trace-marker">{{ row.step.number }}</span>
                  <div class="trace-card">
                    <div class="trace-card-head">
                      <span v-if="row.step.transition" class="trace-transition">
                        {{ row.step.transition }}
                      </span>
                      <span v-else class="trace-transition trace-initial">
                        Начальное состояние
                      </span>
                      <span v-if="i === item.rows.length - 1" class="trace-flag">
                        {{
                          item.kind === 'counterexample'
                            ? 'Нарушение'
                            : res.property_type === 'reachable_terminal'
                              ? 'Финал достигнут'
                              : 'Цель достигнута'
                        }}
                      </span>
                    </div>
                    <div class="trace-vars">
                      <span
                        v-for="v in row.vars"
                        :key="v.name"
                        class="trace-var"
                        :class="{ changed: v.changed }"
                      >
                        <span class="trace-var-name">{{ v.name }}</span>
                        <span class="trace-var-eq">=</span>
                        <template v-if="v.prev !== undefined">
                          <span class="trace-var-prev">{{ v.prev }}</span>
                          <span class="trace-var-arrow">→</span>
                        </template>
                        <span class="trace-var-value">{{ v.value }}</span>
                      </span>
                    </div>
                  </div>
                </li>
              </ol>
            </div>
          </div>
        </div>
      </div>
    </section>

    <div v-if="turn.explanation?.review" class="explanation-card">
      <h4 class="explanation-heading">Что показала проверка</h4>
      <p class="explanation-review">{{ turn.explanation.review }}</p>
    </div>
    <div v-if="turn.explanation?.hints.length" class="explanation-card">
      <h4 class="explanation-heading">Рекомендации</h4>
      <ol class="explanation-hints">
        <li v-for="(hint, i) in turn.explanation.hints" :key="i">
          <span class="hint-number">{{ i + 1 }}</span
          ><span class="hint-text">{{ hint }}</span>
        </li>
      </ol>
    </div>

    <div v-if="turn.fixedPrompt" class="result-panel fixed-prompt-panel">
      <button
        type="button"
        class="result-panel-header"
        :aria-expanded="!!turn.showFixedPrompt"
        @click="emit('show-fix', turn)"
      >
        <span class="result-panel-title">Исправленные требования</span>
        <span class="result-panel-aside">
          <span v-if="turn.fixedPrompt.verified === false" class="checker-badge warning">
            Нарушения остались ({{ fixedViolations.length }})
          </span>
          <span v-else-if="turn.fixedPrompt.verified === true" class="checker-badge success">
            Проверка пройдена
          </span>
          <span v-else class="checker-badge warning">Проверка не выполнена</span>
          <span class="result-panel-chevron" :class="{ collapsed: !turn.showFixedPrompt }"></span>
        </span>
      </button>

      <div v-show="turn.showFixedPrompt" class="result-panel-body fixed-prompt-body">
        <p v-if="turn.fixedPrompt.verified === false" class="fixed-prompt-warning">
          Автоисправление не устранило все нарушения. Проверьте оставшиеся замечания перед
          применением:
        </p>
        <p v-else-if="turn.fixedPrompt.verified === true" class="fixed-prompt-success">
          Повторная проверка пройдена: все свойства модели выполнены, нарушений не обнаружено.
        </p>

        <p v-if="canApplyFix && turn.fixedPrompt.text" class="explanation-review">
          {{ turn.fixedPrompt.text }}
        </p>
        <p v-else-if="turn.fixedPrompt.text" class="fixed-prompt-unchanged">
          Предложенный текст совпадает с исходным — автоматическая правка не была применена.
        </p>

        <button
          v-if="canApplyFix"
          type="button"
          class="fixed-prompt-apply"
          @click="emit('apply-fix', turn.fixedPrompt!.text)"
        >
          Подставить в поле ввода
        </button>

        <p v-if="turn.fixedPrompt.comment" class="fixed-prompt-comment">
          <strong>Что изменено:</strong> {{ turn.fixedPrompt.comment }}
        </p>

        <div v-if="fixedViolations.length" class="fixed-violations-list">
          <h4 class="explanation-heading">Оставшиеся нарушения:</h4>
          <div
            v-for="(res, idx) in fixedViolations"
            :key="`${res.property_id}-${idx}`"
            class="property-card"
          >
            <div class="property-header">
              <span
                class="property-badge"
                :class="'prop-' + normalizePropertyType(res.property_type)"
              >
                {{ checkerPropertyNames[res.property_type] ?? res.property_type }}
              </span>
              <span class="checker-badge" :class="propertyStatusClasses[res.status]">
                {{ formatPropertyStatus(res) }}
              </span>
            </div>
            <p v-if="res.error" class="error-content">{{ res.error }}</p>
          </div>
        </div>

        <section v-if="fixedModel" class="result-panel fixed-prompt-model">
          <button
            type="button"
            class="result-panel-header"
            :aria-expanded="!fixedModelCollapsed"
            @click="fixedModelCollapsed = !fixedModelCollapsed"
          >
            <span class="result-panel-title">Построенная модель (исправленные требования)</span>
            <span class="result-panel-meta">
              Переменных: {{ fixedModel.Definitions.length }} · Переходов:
              {{ fixedModel.Transitions.length }} · Свойств:
              {{ fixedModel.Properties.length }}
            </span>
            <span class="result-panel-chevron" :class="{ collapsed: fixedModelCollapsed }"></span>
          </button>
          <div v-show="!fixedModelCollapsed" class="result-panel-body">
            <section class="result-section">
              <h3 class="result-section-title">Переходы (События)</h3>
              <div class="transitions-grid">
                <div
                  v-for="transition in fixedModel.Transitions"
                  :key="transition.Name"
                  class="transition-card"
                >
                  <div class="transition-header">
                    <span class="transition-name">{{ transition.Name }}</span>
                  </div>
                  <div class="transition-body">
                    <div class="transition-row">
                      <span class="transition-label">Условие (Guard):</span>
                      <code class="transition-code">
                        {{ formatExpression(transition.Guard, 'Всегда') }}
                      </code>
                      <details v-if="treeOf(transition.Guard)" class="tree-details">
                        <summary>Дерево разбора условия</summary>
                        <div class="tree-scroll">
                          <ExpressionTree :node="treeOf(transition.Guard)" />
                        </div>
                      </details>
                    </div>
                    <div class="transition-row">
                      <span class="transition-label">Эффекты:</span>
                      <div class="transition-effects">
                        <span
                          v-for="effect in transition.Effects"
                          :key="effect.ReferencedVariableName"
                          class="effect-badge"
                        >
                          {{ effect.ReferencedVariableName }} := {{ formatValue(effect.Value) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </section>
          </div>
        </section>

        <section v-if="fixedChecker" class="result-panel fixed-prompt-checker">
          <button
            type="button"
            class="result-panel-header"
            :aria-expanded="!fixedCheckerCollapsed"
            @click="fixedCheckerCollapsed = !fixedCheckerCollapsed"
          >
            <span class="result-panel-title">Результаты повторной проверки</span>
            <span class="result-panel-aside">
              <span v-if="fixedCheckerCounts.holds" class="checker-badge success">
                Выполняется: {{ fixedCheckerCounts.holds }}
              </span>
              <span v-if="fixedCheckerCounts.violated" class="checker-badge error">
                Нарушено: {{ fixedCheckerCounts.violated }}
              </span>
              <span v-if="fixedCheckerCounts.other" class="checker-badge warning">
                Не проверено: {{ fixedCheckerCounts.other }}
              </span>
              <span
                class="result-panel-chevron"
                :class="{ collapsed: fixedCheckerCollapsed }"
              ></span>
            </span>
          </button>
          <div v-show="!fixedCheckerCollapsed" class="result-panel-body">
            <div class="properties-list checker-results">
              <div
                v-for="(res, index) in fixedChecker.results ?? []"
                :key="`${res.property_id}-${index}`"
                class="property-card"
              >
                <div class="property-header">
                  <span
                    class="property-badge"
                    :class="'prop-' + normalizePropertyType(res.property_type)"
                  >
                    {{ checkerPropertyNames[res.property_type] ?? res.property_type }}
                  </span>
                  <span class="checker-badge" :class="propertyStatusClasses[res.status]">
                    {{ formatPropertyStatus(res) }}
                  </span>
                </div>
                <div v-if="fixedPropertyFormula(res, index)" class="property-guard">
                  <code>{{ fixedPropertyFormula(res, index) }}</code>
                </div>
                <details v-if="treeOf(fixedMatchedGuard(res, index))" class="tree-details">
                  <summary>Дерево разбора условия</summary>
                  <div class="tree-scroll">
                    <ExpressionTree :node="treeOf(fixedMatchedGuard(res, index))" />
                  </div>
                </details>
                <p v-if="res.error" class="error-content">{{ res.error }}</p>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>
