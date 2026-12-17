<script setup lang="ts">
import { computed, ref } from 'vue'
import ExpressionTree from '@/views/ExpressionTree.vue'
import type {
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
}>()
const props = defineProps<{ turn: AnalysisTurn }>()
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

const fixedViolations = computed(() => {
  const fp = props.turn.fixedPrompt
  if (!fp || fp.verified !== false || !fp.checkerResult?.results) return []
  return fp.checkerResult.results.filter((r) => r.status !== 'PROPERTY_HOLDS')
})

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

  const operators: Record<string, string> = {
    Equal: '==',
    NotEqual: '!=',
    Greater: '>',
    Less: '<',
    GreaterOrEqual: '>=',
    LessOrEqual: '<=',
  }

  const variable = token.ReferencedVariableName
  const value = formatValue(token.Value)
  const operator = operators[token.OperatorType] ?? '?'

  return token.LeftIsVariable
    ? `${variable} ${operator} ${value}`
    : `${value} ${operator} ${variable}`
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
      })
    }
  }
  if (stack.length !== 1) return null
  const [root] = stack
  if (!root) return null
  return root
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
    ForbiddenState: 'Запрещённое состояние',
    DeadlockFree: 'Отсутствие тупиков',
  }

  return names[type] ?? 'Неизвестное свойство'
}

const checkerPropertyNames: Record<string, string> = {
  invariant: 'Инвариант',
  reachable: 'Достижимость',
  forbidden_state: 'Запрещённое состояние',
  deadlock_free: 'Отсутствие тупиков',
}

const propertyStatusTexts: Record<string, string> = {
  PROPERTY_HOLDS: 'Выполняется',
  PROPERTY_VIOLATED: 'Нарушено',
  TIMEOUT: 'Таймаут',
  ENGINE_ERROR: 'Ошибка движка',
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

// Формула свойства из модели. В результате проверки нет формулы, только property_id,
// поэтому сопоставляем по порядку и типу; если не совпало — формулу не показываем.
function propertyFormula(result: PropertyResult, index: number): string | null {
  const property = modelResult.value?.Properties?.[index]
  if (!property?.Guard?.Infix?.length) return null
  if (
    normalizePropertyType(property.PropertyType) !== normalizePropertyType(result.property_type)
  ) {
    return null
  }
  return formatExpression(property.Guard)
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
  const text = props.turn.fixedPrompt?.text.trim()
  return !!text && text !== props.turn.requirements.trim()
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
      title: 'Свидетельство достижимости',
      rows: traceRows(result.witness),
    })
  }
  return traces
}
</script>
<template>
  <div class="chat-answer">
    <h3>Агент-аналитик</h3>
    <p v-if="turn.status === 'error'" class="error-content">{{ turn.statusText }}</p>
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
    <p v-if="turn.explanationError" class="error-content">{{ turn.explanationError }}</p>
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
          <!-- Бейдж статуса повторной проверки -->
          <span v-if="turn.fixedPrompt.verified === false" class="checker-badge warning">
            Нарушения остались ({{ fixedViolations.length }})
          </span>
          <span v-else-if="turn.fixedPrompt.verified === true" class="checker-badge success">
            Проверка пройдена
          </span>
          <span class="result-panel-chevron" :class="{ collapsed: !turn.showFixedPrompt }"></span>
        </span>
      </button>

      <div v-show="turn.showFixedPrompt" class="result-panel-body fixed-prompt-body">
        <!-- Предупреждение, если проверка не пройдена -->
        <p v-if="turn.fixedPrompt.verified === false" class="fixed-prompt-warning">
          Автоисправление не устранило все нарушения. Проверьте оставшиеся замечания перед
          применением:
        </p>

        <!-- Подтверждение, если повторная проверка пройдена -->
        <p v-else-if="turn.fixedPrompt.verified === true" class="fixed-prompt-success">
          Повторная проверка пройдена: все свойства модели выполнены, нарушений не обнаружено.
        </p>

        <p v-if="turn.fixedPrompt.text" class="explanation-review">
          {{ turn.fixedPrompt.text }}
        </p>
        <p v-if="turn.fixedPrompt.comment" class="fixed-prompt-comment">
          <strong>Что изменено:</strong> {{ turn.fixedPrompt.comment }}
        </p>

        <!-- Список оставшихся нарушений -->
        <div v-if="fixedViolations.length" class="fixed-violations-list">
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
                {{ propertyStatusTexts[res.status] ?? res.status }}
              </span>
            </div>
            <p v-if="res.error" class="error-content">{{ res.error }}</p>
          </div>
        </div>

        <button
          v-if="canApplyFix"
          type="button"
          class="fixed-prompt-apply"
          @click="emit('apply-fix', turn.fixedPrompt!.text)"
        >
          Подставить в поле ввода
        </button>
      </div>
    </div>

    <div v-if="modelResult || checkerResult" class="result-sections-wrapper">
      <!-- Панель: модель, построенная LLM -->
      <section v-if="modelResult" class="result-panel">
        <button
          type="button"
          class="result-panel-header"
          :aria-expanded="!modelCollapsed"
          @click="modelCollapsed = !modelCollapsed"
        >
          <span class="result-panel-title">Модель (LLM)</span>
          <span class="result-panel-meta">
            Переменных: {{ modelResult.Definitions.length }} · Переходов:
            {{ modelResult.Transitions.length }} · Свойств:
            {{ modelResult.Properties.length }}
          </span>
          <span class="result-panel-chevron" :class="{ collapsed: modelCollapsed }"></span>
        </button>

        <div v-show="!modelCollapsed" class="result-panel-body">
          <!-- 1. Переменные состояния (Definitions) -->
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

          <!-- 2. Начальное состояние (InitialStates) -->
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

          <!-- 3. Свойства (Properties) -->
          <section v-if="modelResult" class="result-section">
            <h3 class="result-section-title">Проверяемые свойства</h3>
            <div class="properties-list">
              <div
                v-for="(prop, index) in modelResult?.Properties"
                :key="index"
                class="property-card"
              >
                <!-- Бейдж типа свойства -->
                <div class="property-header">
                  <span class="property-badge" :class="'prop-' + prop.PropertyType.toLowerCase()">
                    {{ formatPropertyName(prop.PropertyType) }}
                  </span>
                </div>

                <!-- Сама формула (Guard) -->
                <div class="property-guard">
                  <code>{{ formatExpression(prop.Guard) }}</code>
                </div>
                <ExpressionTree
                  v-if="prop.Guard?.Rpn?.length"
                  :node="buildExpressionTree(prop.Guard.Rpn)"
                />
              </div>
            </div>
          </section>

          <!-- 3. Переходы (Transitions) -->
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
                    <ExpressionTree
                      v-if="transition.Guard?.Rpn?.length"
                      :node="buildExpressionTree(transition.Guard.Rpn)"
                    />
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

      <!-- Панель: результат проверки Model Checker -->
      <section v-if="checkerResult" class="result-panel">
        <button
          type="button"
          class="result-panel-header"
          :aria-expanded="!checkerCollapsed"
          @click="checkerCollapsed = !checkerCollapsed"
        >
          <span class="result-panel-title">Проверка модели (Model Checker)</span>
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
                  {{ propertyStatusTexts[res.status] ?? res.status }}
                </span>
              </div>

              <div v-if="propertyFormula(res, index)" class="property-guard">
                <code>{{ propertyFormula(res, index) }}</code>
              </div>
              <!-- <p class="checker-id">ID: {{ res.property_id }}</p> -->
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
                          {{ item.kind === 'counterexample' ? 'Нарушение' : 'Цель достигнута' }}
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
    </div>
  </div>
</template>
