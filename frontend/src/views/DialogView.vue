<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { API_BASE_URL } from '@/api'
import {
  isMessageDto,
  isParsedBehaviourModelDto,
  isOrchestratorStatus,
  isModelCheckerResult,
  isOrchestratorError,
  isExplanationResponse,
  type ResponseFrame,
} from '@/api/behaviour'
import { useRouter } from 'vue-router'
import '@/assets/dialog.css'

const authStore = useAuthStore()
const router = useRouter()

import type { Session, AnalysisTurn } from '@/components/chat/types'
import AnalysisDetails from '@/components/chat/AnalysisDetails.vue'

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
  }
  pendingDeleteId.value = null
}

const abortControllers = new Map<number | null, AbortController>()

const isStartDialog = ref(false)


const activeSession = computed(() => sessions.value.find((s) => s.id === activeSessionId.value))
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

async function askLLM(sessionId: number | null) {
  const session = sessions.value.find((s) => s.id === sessionId)
  if (!session) return
  const currentSession = session

  if (abortControllers.has(sessionId)) {
    abortControllers.get(sessionId)?.abort()
  }

  const controller = new AbortController()
  abortControllers.set(sessionId, controller)

  currentSession.status = 'warning'
  currentSession.statusText = 'Проверяется'
  currentSession.isLoading = true
  loadingSessionId.value = sessionId
  isStartDialog.value = true
  currentSession.model = null
  currentSession.orchestratorStatus = ''
  currentSession.checkerResult = undefined
  currentSession.explanation = undefined
  currentSession.explanationError = undefined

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
        }
      }

      return
    }

    if (isParsedBehaviourModelDto(frame)) {
      receivedModel = true

      currentSession.model = frame
      currentSession.status = 'success'
      currentSession.statusText = 'Успешно'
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
      body: JSON.stringify({ Prompt: currentSession.requirements }),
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
      if (!receivedModel) currentSession.model = null
    }
  } finally {
    if (abortControllers.get(sessionId) === controller) {
      abortControllers.delete(sessionId)
      currentSession.isLoading = false
      currentSession.orchestratorStatus = ''
    }

    if (loadingSessionId.value === sessionId) {
      loadingSessionId.value = null
    }
  }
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
    date: now.toLocaleString('ru-RU'),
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
  if (!requirements.value.trim() || activeSession.value?.isLoading) return
  let sessionId = activeSessionId.value
  if (sessionId === null) sessionId = startDialog()
  else saveChanges()
  if (sessionId !== null) {
    requirements.value = ''
    void askLLM(sessionId)
  }
}

function openSession(session: Session) {
  activeSessionId.value = session.id
  requirements.value = ''
  isStartDialog.value = true
}

function saveChanges() {
  const session = sessions.value.find((s) => s.id === activeSessionId.value)
  if (!session || !requirements.value.trim()) return
  const value = requirements.value.trim()
  const previous: AnalysisTurn = {
    requirements: session.requirements,
    status: session.status,
    statusText: session.statusText,
    model: session.model,
    checkerResult: session.checkerResult,
    explanation: session.explanation,
    explanationError: session.explanationError,
  }
  ;(session.previous ??= []).push(previous)
  session.requirements = value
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

        <div v-if="activeSession" class="chat-thread">
          <article v-for="(turn, index) in [...(activeSession.previous ?? []), activeSession]" :key="`${activeSession.id}-${index}`" class="chat-turn">
            <div class="chat-user-message"><strong>Вы</strong><p>{{ turn.requirements }}</p><button type="button" class="chat-copy" @click="requirements = turn.requirements">Использовать для исправления</button></div>
            <AnalysisDetails :turn="turn" />
          </article>
          <div v-if="activeSession.isLoading" class="thinking-spinner">
            <div class="spinner"></div><p class="thinking-text">{{ activeSession.orchestratorStatus || 'Проверяем требования…' }}</p>
          </div>
        </div>
        <section class="new-dialog-card" :class="{ 'chat-composer': activeSession }">
          <label for="dialog-requirements">{{ activeSession ? 'Исправленные требования' : 'Новый диалог: опишите требования' }}</label>
          <textarea id="dialog-requirements" v-model="requirements" placeholder="Опишите правила системы обычным текстом..." @keydown.ctrl.enter.prevent="handleStartDialog"></textarea>
          <div class="new-dialog-actions"><button type="button" class="start-dialog-button" :disabled="!requirements.trim() || activeSession?.isLoading" @click="handleStartDialog">{{ activeSession ? 'Отправить на проверку' : 'Начать диалог' }}</button></div>
        </section>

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
