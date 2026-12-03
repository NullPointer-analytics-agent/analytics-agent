<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { API_BASE_URL } from '@/api'
import type { ParsedExpression, Token } from '@/api/behaviour'
import ExpressionTree from './ExpressionTree.vue'
import {
  isMessageDto,
  isParsedBehaviourModelDto,
  isOrchestratorStatus,
  isModelCheckerResult,
  isOrchestratorError,
  isExplanationResponse,
  type CheckerResult,
  type PropertyResult,
  type Trace,
  type Step,
  type ParsedBehaviourModelDto,
  type ResponseFrame,
  type ValueContainer,
  type VariableType,
  type PropertyType,
} from '@/api/behaviour'
import { useRouter } from 'vue-router'
import '@/assets/dialog.css'

const authStore = useAuthStore()
const router = useRouter()

interface Session {
  id: number
  title: string
  description: string
  date: string
  createdAt: string
  requirements: string
  status: 'error' | 'success' | 'warning'
  isLoading: boolean
  statusText: string
  model: ParsedBehaviourModelDto | null
  orchestratorStatus?: string
  checkerResult?: CheckerResult
  explanation?: { review: string; hints: string[] }
  explanationError?: string
}

const storageKey = computed(() => `analytics-agent-sessions-${authStore.user?.id ?? 'guest'}`)
function loadSessions(): Session[] {
  try {
    const saved = localStorage.getItem(storageKey.value)
    const parsed: unknown = saved ? JSON.parse(saved) : []
    return Array.isArray(parsed)
      ? parsed
          .filter(
            (item): item is Session =>
              item !== null &&
              typeof item === 'object' &&
              typeof item.id === 'number' &&
              typeof item.requirements === 'string' &&
              typeof item.createdAt === 'string' &&
              typeof item.title === 'string',
          )
          .map((item) => ({ ...item, isLoading: false, orchestratorStatus: '' }))
      : []
  } catch {
    return []
  }
}
const sessions = ref<Session[]>(loadSessions())
const sidebarOpen = ref(true)
const searchQuery = ref('')
const requirements = ref('')

if (authStore.isAuthenticated) {
  requirements.value = sessionStorage.getItem('analytics-agent-pending-requirements') ?? ''
  sessionStorage.removeItem('analytics-agent-pending-requirements')
}
const activeSessionId = ref<number | null>(null)
const loadingSessionId = ref<number | null>(null)
const openMenu = ref<string | null>(null)
const pendingDeleteId = ref<number | null>(null)
const pendingDelete = computed(() => sessions.value.find((s) => s.id === pendingDeleteId.value))

function toggleMenu(key: string) {
  openMenu.value = openMenu.value === key ? null : key
}

function requestDelete(id: number) {
  openMenu.value = null
  pendingDeleteId.value = id
}

function confirmDelete() {
  const id = pendingDeleteId.value
  if (id === null) return
  abortControllers.get(id)?.abort()
  abortControllers.delete(id)
  if (loadingSessionId.value === id) loadingSessionId.value = null
  sessions.value = sessions.value.filter((s) => s.id !== id)
  if (activeSessionId.value === id) {
    newDialog()
    isLoading.value = false
  }
  pendingDeleteId.value = null
}

const abortControllers = new Map<number | null, AbortController>()

const isStartDialog = ref(false)
const isLoading = ref(false)
const isEditing = ref(true)
const errorLLM = ref<string | null>(null)

const modelResult = ref<ParsedBehaviourModelDto | null>(null)

const activeSession = computed(() => sessions.value.find((s) => s.id === activeSessionId.value))
const checkerResult = computed(() => activeSession.value?.checkerResult ?? null)
const explanation = computed(() => activeSession.value?.explanation ?? null)
const explanationError = computed(() => activeSession.value?.explanationError ?? '')

// Свёрнуты ли панели результатов
const modelCollapsed = ref(false)
const checkerCollapsed = ref(false)
const explanationCollapsed = ref(false)

// Сводка по свойствам — показывается в заголовке панели, даже когда она свёрнута
const checkerCounts = computed(() => {
  const results = checkerResult.value?.results ?? []
  return {
    holds: results.filter((r) => r.status === 'PROPERTY_HOLDS').length,
    violated: results.filter((r) => r.status === 'PROPERTY_VIOLATED').length,
    other: results.filter((r) => r.status === 'TIMEOUT' || r.status === 'ENGINE_ERROR').length,
  }
})

const userName = computed(() => authStore.user?.name || 'Имя Фамилия')

const userEmail = computed(() => authStore.user?.email || 'name@mail.ru')

const firstName = computed(() => userName.value.split(' ')[0] || 'Имя')

const initials = computed(() =>
  userName.value
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => word.charAt(0))
    .join('')
    .toUpperCase(),
)

const filteredSessions = computed(() =>
  sessions.value.filter((session) =>
    `${session.title} ${session.description} ${session.requirements}`
      .toLowerCase()
      .includes(searchQuery.value.toLowerCase().trim()),
  ),
)
function groupFor(session: Session): 'today' | 'yesterday' | 'earlier' {
  const date = new Date(session.createdAt)
  const now = new Date()
  if (date.toDateString() === now.toDateString()) return 'today'
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1)
  if (date.toDateString() === yesterday.toDateString()) return 'yesterday'
  return 'earlier'
}
const todaySessions = computed(() => filteredSessions.value.filter((s) => groupFor(s) === 'today'))
const yesterdaySessions = computed(() =>
  filteredSessions.value.filter((s) => groupFor(s) === 'yesterday'),
)
const earlierSessions = computed(() =>
  filteredSessions.value.filter((s) => groupFor(s) === 'earlier'),
)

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

// Узел дерева выражения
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

// --- Оркестратор и Model Checker ---
const orchestratorStatusTexts: Record<string, string> = {
  ModelCheckerWorking: 'Модель проверяется в Model Checker…',
  LLMWritingExplanation: 'LLM формулирует объяснение результатов…',
  Finished: '',
}

function orchestratorStatusText(status: string): string {
  return status in orchestratorStatusTexts ? orchestratorStatusTexts[status]! : status
}

const stageNames: Record<string, string> = {
  llm: 'Ошибка LLM',
  model_checker: 'Ошибка Model Checker',
  explanation: 'Ошибка объяснения',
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
  prev?: string // значение на предыдущем шаге, если переменная изменилась
  changed: boolean
}

interface TraceRow {
  step: Step
  vars: TraceVar[]
}

type TraceKind = 'counterexample' | 'witness'

// Для каждого шага помечаем переменные, изменившиеся по сравнению с предыдущим шагом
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

async function askLLM(sessionId: number | null) {
  if (!requirements.value.trim()) return

  const session = sessions.value.find((s) => s.id === sessionId)
  if (!session) return
  const currentSession = session

  if (abortControllers.has(sessionId)) {
    abortControllers.get(sessionId)?.abort()
  }

  const controller = new AbortController()
  abortControllers.set(sessionId, controller)

  currentSession.isLoading = true
  loadingSessionId.value = sessionId
  isLoading.value = true
  isStartDialog.value = true
  isEditing.value = false
  errorLLM.value = null
  modelResult.value = null
  currentSession.model = null
  currentSession.orchestratorStatus = ''
  currentSession.checkerResult = undefined
  currentSession.explanation = undefined
  currentSession.explanationError = undefined
  modelCollapsed.value = false
  checkerCollapsed.value = false
  explanationCollapsed.value = false

  let receivedModel = false
  let receivedError = false

  function handleFrame(frame: ResponseFrame) {
    if (isOrchestratorStatus(frame)) {
      currentSession.orchestratorStatus = orchestratorStatusText(frame.status)
      return
    }

    if (isModelCheckerResult(frame)) {
      // PROPERTY_VIOLATED и CHECK_INCOMPLETE — это результат проверки, а не ошибка сервера
      currentSession.checkerResult = frame.result
      return
    }

    if (isExplanationResponse(frame)) {
      // Приводим к своему формату в одном месте: если контракт с C# изменится, правим только здесь
      currentSession.explanation = {
        review: frame.Review ?? '',
        hints: Array.isArray(frame.Hints) ? frame.Hints : [],
      }
      currentSession.explanationError = undefined
      return
    }

    if (isOrchestratorError(frame)) {
      const message = `${stageNames[frame.stage] ?? 'Ошибка оркестратора'}: ${
        frame.message || 'Ошибка при обработке запроса'
      }`

      // Ошибка объяснения — модель и результат Model Checker остаются как есть
      if (frame.stage === 'explanation') {
        currentSession.explanationError = message
        currentSession.orchestratorStatus = ''
        return
      }

      receivedError = true
      currentSession.status = 'error'
      currentSession.statusText = message
      currentSession.orchestratorStatus = ''
      if (!receivedModel) currentSession.model = null // уже полученную модель не стираем

      if (activeSessionId.value === sessionId) {
        errorLLM.value = message
        if (!receivedModel) {
          modelResult.value = null
          isEditing.value = true
        }
      }
      return
    }

    if (isMessageDto(frame)) {
      switch (frame.MessageType) {
        case 'RequestStarted':
          break

        case 'ChunkRecieved':
          break

        default: {
          receivedError = true

          const message =
            frame.MessageType + ': ' + (frame.Message || 'Ошибка при обработке запроса')
          console.log('LLM Error:', message, frame.MessageType)

          // Модель уже получена, значит ошибка пришла на этапе объяснения — ничего не стираем
          if (receivedModel) {
            receivedError = false
            currentSession.explanationError = message
            return
          }

          currentSession.status = 'error'
          currentSession.statusText = message
          currentSession.model = null

          if (activeSessionId.value === sessionId) {
            modelResult.value = null
            errorLLM.value = message
            isEditing.value = true
          }
        }
      }

      return
    }

    if (isParsedBehaviourModelDto(frame)) {
      receivedModel = true

      currentSession.model = frame
      currentSession.status = 'success'
      currentSession.statusText = 'Успешно'

      if (activeSessionId.value === sessionId) {
        modelResult.value = frame
        errorLLM.value = null
      }
    }
  }

  try {
    // Шлюз: POST /api/chat/ (слэш в конце важен — без него возможен редирект, и POST превратится в GET)
    const response = await fetch(`${API_BASE_URL}/chat/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/x-ndjson',
        Authorization: `Bearer ${authStore.token}`,
      },
      body: JSON.stringify({ Prompt: requirements.value }),
      signal: controller.signal,
    })

    if (response.status === 401) {
      authStore.logout()
      router.push('/login')
      throw new Error('Сессия истекла, войдите снова')
    }

    if (!response.ok) {
      throw new Error(`Ошибка сервера: ${response.status}`)
    }

    if (!response.body) {
      throw new Error('Нет тела ответа')
    }

    const reader = response.body.getReader()
    const decoder = new TextDecoder('utf-8')
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()

      if (done) break

      buffer += decoder.decode(value, { stream: true })

      const lines = buffer.split('\n')
      buffer = lines.pop() || ''

      for (const line of lines) {
        if (!line.trim()) continue

        try {
          const frame: ResponseFrame = JSON.parse(line)
          handleFrame(frame)
        } catch (e) {
          console.error('Ошибка парсинга:', e)
        }
      }
    }

    buffer += decoder.decode()

    if (buffer.trim()) {
      try {
        const frame: ResponseFrame = JSON.parse(buffer)
        handleFrame(frame)
      } catch (e) {
        console.error('Ошибка парсинга:', e)
      }
    }

    if (!receivedModel && !receivedError) {
      throw new Error('Backend не вернул модель')
    }
  } catch (error: unknown) {
    if (error instanceof Error && error.name !== 'AbortError') {
      console.error('Ошибка:', error)

      currentSession.status = 'error'
      currentSession.statusText = error.message
      currentSession.model = null

      if (activeSessionId.value === sessionId) {
        modelResult.value = null
        errorLLM.value = error.message
        isEditing.value = true
      }
    }
  } finally {
    if (abortControllers.get(sessionId) === controller) {
      abortControllers.delete(sessionId)
      currentSession.isLoading = false
      currentSession.orchestratorStatus = ''
    }

    if (activeSessionId.value === sessionId) {
      isLoading.value = false
    }

    if (loadingSessionId.value === sessionId) {
      loadingSessionId.value = null
    }
  }
}

function edit() {
  const currentSessionId = activeSessionId.value
  if (currentSessionId !== null && abortControllers.has(currentSessionId)) {
    // Обрываем запрос именно для этой сессии
    abortControllers.get(currentSessionId)?.abort()
    abortControllers.delete(currentSessionId)
  }

  const session = sessions.value.find((s) => s.id === currentSessionId)
  if (session) {
    session.status = 'warning'
    session.statusText = ''
    session.isLoading = false
    session.orchestratorStatus = ''
  }

  isLoading.value = false
  isEditing.value = true
  errorLLM.value = null
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}

watch(
  sessions,
  (value) => {
    try {
      localStorage.setItem(storageKey.value, JSON.stringify(value))
    } catch {
      /* Storage unavailable */
    }
  },
  { deep: true },
)
watch(storageKey, () => {
  openMenu.value = null
  pendingDeleteId.value = null
  sessions.value = loadSessions()
  activeSessionId.value = null
  requirements.value = ''
})

function newDialog() {
  activeSessionId.value = null
  requirements.value = ''
  modelResult.value = null
  errorLLM.value = null
  isEditing.value = true
  isStartDialog.value = false
}

function startDialog(): number | null {
  const value = requirements.value.trim()
  if (!value) return null
  const now = new Date()
  const session: Session = {
    id: now.getTime(),
    title: value.length > 45 ? `${value.slice(0, 45)}…` : value,
    description: value.length > 85 ? `${value.slice(0, 85)}…` : value,
    requirements: value,
    date: now.toLocaleString('ru-RU', {/* ... */}),
    createdAt: now.toISOString(),
    status: 'warning',
    statusText: 'Черновик',
    isLoading: true,
    model: null,
  }
  sessions.value.unshift(session)
  activeSessionId.value = session.id
  return session.id
}

function handleStartDialog() {
  let sessionId = activeSessionId.value

  if (sessionId === null) {
    sessionId = startDialog()
  } else {
    saveChanges()
  }

  if (sessionId !== null) {
    askLLM(sessionId)
  }
}

function openSession(session: Session) {
  modelCollapsed.value = false
  checkerCollapsed.value = false
  explanationCollapsed.value = false
  activeSessionId.value = session.id
  requirements.value = session.requirements
  modelResult.value = session.model
  if (session.status !== 'success') errorLLM.value = session.statusText
  else errorLLM.value = null
  isStartDialog.value = true
  isEditing.value = false
  modelResult.value = session.model
}

function saveChanges() {
  const session = sessions.value.find((s) => s.id === activeSessionId.value)
  if (!session || !requirements.value.trim()) return
  const value = requirements.value.trim()
  session.requirements = value
  session.title = value.length > 45 ? `${value.slice(0, 45)}…` : value
  session.description = value.length > 85 ? `${value.slice(0, 85)}…` : value
}
</script>

<template>
  <div
    class="dialog-page"
    :class="{ 'sidebar-collapsed': !sidebarOpen }"
    @click="openMenu = null"
    @keydown.esc="((openMenu = null), (pendingDeleteId = null))"
  >
    <aside class="dialog-sidebar" :class="{ collapsed: !sidebarOpen }">
      <!-- Закреплённая верхняя часть -->
      <div class="sidebar-header">
        <button
          type="button"
          class="sidebar-close"
          aria-label="Свернуть историю"
          @click="sidebarOpen = false"
        >
          ‹
        </button>

        <h1 class="sidebar-logo">Агент-аналитик</h1>

        <button type="button" class="new-dialog-button" @click="newDialog">
          <span class="plus-icon">+</span>
          Новый диалог
        </button>

        <input
          class="sidebar-search"
          v-model="searchQuery"
          type="text"
          placeholder="Поиск по сессиям"
        />
      </div>

      <!-- Прокручиваемая история -->
      <div class="sidebar-history">
        <!-- СЕГОДНЯ -->
        <div v-if="todaySessions.length > 0" class="sidebar-group">
          <p class="sidebar-group-title">СЕГОДНЯ</p>

          <div
            v-for="session in todaySessions"
            :key="session.id"
            class="sidebar-session"
            :class="{ selected: activeSessionId === session.id }"
            @click="openSession(session)"
          >
            <p class="sidebar-session-title">
              {{ session.title }}
            </p>

            <p class="sidebar-session-description">
              {{ session.description }}
            </p>
            <div class="session-menu" @click.stop>
              <button
                type="button"
                class="session-menu-trigger"
                aria-label="Действия с диалогом"
                :aria-expanded="openMenu === 'sidebar-' + session.id"
                @click="toggleMenu('sidebar-' + session.id)"
              >
                ⋮
              </button>
              <div v-if="openMenu === 'sidebar-' + session.id" class="session-menu-popup">
                <button type="button" @click="requestDelete(session.id)">Удалить</button>
              </div>
            </div>
          </div>
        </div>

        <!-- ВЧЕРА -->
        <div v-if="yesterdaySessions.length > 0" class="sidebar-group">
          <p class="sidebar-group-title">ВЧЕРА</p>

          <div
            v-for="session in yesterdaySessions"
            :key="session.id"
            class="sidebar-session"
            :class="{ selected: activeSessionId === session.id }"
            @click="openSession(session)"
          >
            <p class="sidebar-session-title">
              {{ session.title }}
            </p>

            <p class="sidebar-session-description">
              {{ session.description }}
            </p>
            <div class="session-menu" @click.stop>
              <button
                type="button"
                class="session-menu-trigger"
                aria-label="Действия с диалогом"
                :aria-expanded="openMenu === 'sidebar-' + session.id"
                @click="toggleMenu('sidebar-' + session.id)"
              >
                ⋮
              </button>
              <div v-if="openMenu === 'sidebar-' + session.id" class="session-menu-popup">
                <button type="button" @click="requestDelete(session.id)">Удалить</button>
              </div>
            </div>
          </div>
        </div>

        <!-- РАНЕЕ -->
        <div v-if="earlierSessions.length > 0" class="sidebar-group">
          <p class="sidebar-group-title">РАНЕЕ</p>

          <div
            v-for="session in earlierSessions"
            :key="session.id"
            class="sidebar-session"
            :class="{ selected: activeSessionId === session.id }"
            @click="openSession(session)"
          >
            <p class="sidebar-session-title">
              {{ session.title }}
            </p>

            <p class="sidebar-session-description">
              {{ session.description }}
            </p>
            <div class="session-menu" @click.stop>
              <button
                type="button"
                class="session-menu-trigger"
                aria-label="Действия с диалогом"
                :aria-expanded="openMenu === 'sidebar-' + session.id"
                @click="toggleMenu('sidebar-' + session.id)"
              >
                ⋮
              </button>
              <div v-if="openMenu === 'sidebar-' + session.id" class="session-menu-popup">
                <button type="button" @click="requestDelete(session.id)">Удалить</button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Закреплённая нижняя часть -->
      <div class="sidebar-user">
        <div class="user-avatar">
          {{ initials }}
        </div>

        <div class="user-info">
          <p class="user-name">{{ userName }}</p>
          <p class="user-email">{{ userEmail }}</p>
        </div>

        <button @click="handleLogout()" class="logout-link">Выйти</button>
      </div>
    </aside>

    <main class="dialog-main">
      <button
        type="button"
        class="sidebar-toggle"
        :aria-label="sidebarOpen ? 'Свернуть историю' : 'Открыть историю'"
        @click="sidebarOpen = !sidebarOpen"
      >
        {{ sidebarOpen ? '‹' : '☰' }}
      </button>
      <div class="dialog-content">
        <!-- Приветствие -->
        <header v-if="!isStartDialog" class="dialog-welcome">
          <h2>Здравствуйте, {{ firstName }}</h2>

          <p>Начните новый диалог или вернитесь к прошлой сессии.</p>
        </header>

        <section class="new-dialog-card" :class="{ 'card-transparent': !isEditing }">
          <label v-if="isEditing" for="dialog-requirements">
            Новый диалог: опишите требования
          </label>

          <textarea
            v-if="isEditing"
            id="dialog-requirements"
            v-model="requirements"
            placeholder="Опишите правила системы обычным текстом..."
          ></textarea>

          <div v-else class="prompt-readonly-text">
            {{ requirements }}
            <div>
              <p @click="edit()" class="edit">
                Редактировать
                <span class="edit-icon"></span>
              </p>
            </div>
          </div>

          <div class="new-dialog-actions">
            <button
              type="button"
              @click="handleStartDialog"
              class="start-dialog-button"
              :disabled="!requirements.trim()"
              v-if="isEditing"
            >
              {{ activeSessionId === null ? 'Начать диалог' : 'Сохранить изменения' }}
            </button>
          </div>
        </section>
        <div
          v-if="sessions.find((s) => s.id === activeSessionId)?.isLoading"
          class="thinking-spinner"
        >
          <div class="spinner"></div>
          <p class="thinking-text">Я очень стараюсь. Подождите минутку))</p>
          <p v-if="activeSession?.orchestratorStatus" class="thinking-text">
            {{ activeSession.orchestratorStatus }}
          </p>
        </div>
        <p
          v-if="
            activeSessionId && sessions.find((s) => s.id === activeSessionId)?.status === 'error'
          "
          class="error-content"
        >
          {{ errorLLM }}
        </p>

        <div v-if="modelResult" class="result-content">
          <div class="result-sections-wrapper">
            <!-- Панель: модель, построенная LLM -->
            <section class="result-panel">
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
                          <span class="value-badge"
                            >{{ def.IntegerMin }} — {{ def.IntegerMax }}</span
                          >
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
                        <span
                          class="property-badge"
                          :class="'prop-' + prop.PropertyType.toLowerCase()"
                        >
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
                  <span
                    v-if="checkerResult.status !== 'CHECK_COMPLETED'"
                    class="checker-badge warning"
                  >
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
                  <span
                    class="result-panel-chevron"
                    :class="{ collapsed: checkerCollapsed }"
                  ></span>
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
                                {{
                                  item.kind === 'counterexample' ? 'Нарушение' : 'Цель достигнута'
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

            <!-- Панель: объяснение результатов от LLM -->
            <section v-if="explanation || explanationError" class="result-panel">
              <button
                type="button"
                class="result-panel-header"
                :aria-expanded="!explanationCollapsed"
                @click="explanationCollapsed = !explanationCollapsed"
              >
                <span class="result-panel-title">Объяснение результатов (LLM)</span>
                <span class="result-panel-aside">
                  <span v-if="explanation?.hints.length" class="checker-badge success">
                    Рекомендаций: {{ explanation.hints.length }}
                  </span>
                  <span v-if="explanationError" class="checker-badge error">Ошибка</span>
                  <span
                    class="result-panel-chevron"
                    :class="{ collapsed: explanationCollapsed }"
                  ></span>
                </span>
              </button>

              <div v-show="!explanationCollapsed" class="result-panel-body">
                <p v-if="explanationError" class="error-content">{{ explanationError }}</p>

                <div v-if="explanation?.review" class="explanation-card">
                  <h4 class="explanation-heading">Что показала проверка</h4>
                  <p class="explanation-review">{{ explanation.review }}</p>
                </div>

                <div v-if="explanation?.hints.length" class="explanation-card">
                  <h4 class="explanation-heading">Рекомендации</h4>
                  <ol class="explanation-hints">
                    <li v-for="(hint, i) in explanation.hints" :key="i">
                      <span class="hint-number">{{ i + 1 }}</span>
                      <span class="hint-text">{{ hint }}</span>
                    </li>
                  </ol>
                </div>
              </div>
            </section>
          </div>
        </div>

        <section v-if="!isStartDialog" class="session-history">
          <h3>История сессий</h3>
          <div v-if="filteredSessions.length > 0" class="history-table">
            <div v-for="session in filteredSessions" :key="session.id" class="history-row">
              <span class="history-name" :title="session.title">
                {{ session.title }}
              </span>

              <span class="history-date">
                {{ session.date }}
              </span>

              <span class="history-status" :class="session.status">
                {{ { error: 'Ошибка', success: 'Успешно', warning: 'Черновик' }[session.status] }}
              </span>
              <button type="button" class="open-session-button" @click="openSession(session)">
                Открыть
              </button>
            </div>
          </div>

          <div v-else class="empty-history">
            <p>{{ sessions.length ? 'Ничего не найдено' : 'У вас пока нет диалогов' }}</p>

            <span>
              {{
                sessions.length
                  ? 'Попробуйте изменить поисковый запрос.'
                  : 'Начните первый диалог, чтобы он появился здесь.'
              }}
            </span>
          </div>
        </section>
      </div>
    </main>
    <Teleport to="body">
      <div
        v-if="pendingDelete"
        class="delete-overlay"
        @click.self="pendingDeleteId = null"
        @keydown.esc="pendingDeleteId = null"
      >
        <section
          class="delete-modal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="delete-title"
        >
          <h3 id="delete-title">Удалить диалог?</h3>
          <p>
            Диалог «{{ pendingDelete.title }}» будет удалён из истории. Это действие нельзя
            отменить.
          </p>
          <div class="delete-actions">
            <button type="button" @click="pendingDeleteId = null">Отмена</button>
            <button type="button" class="delete-confirm" @click="confirmDelete">Удалить</button>
          </div>
        </section>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.history-table {
  max-height: min(320px, 35vh);
  overflow-y: auto;
  overscroll-behavior-y: contain;
}
.history-row {
  min-width: 0;
}
.history-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
