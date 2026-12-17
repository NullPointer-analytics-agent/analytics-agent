<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { API_BASE_URL } from '@/api'
import {
  isMessageDto,
  isParsedBehaviourModelDto,
  isOrchestratorStatus,
  isModelCheckerResult,
  isOrchestratorError,
  isExplanationResponse,
  isFixedPromptDto,
  isAnalysisResult,
  type ResponseFrame,
} from '@/api/behaviour'
import { useRouter } from 'vue-router'
import '@/assets/dialog.css'

const authStore = useAuthStore()
const router = useRouter()

import type { Session, AnalysisTurn } from '@/components/chat/types'
import AnalysisDetails from '@/components/chat/AnalysisDetails.vue'
import { EXAMPLE_PROMPTS } from '@/components/chat/examples'
import {
  EmptyResponseError,
  HttpError,
  STOPPED_INFO,
  describeRequestError,
  describeServiceError,
  describeStageError,
  lateStageNotice,
  noticeText,
} from '@/components/chat/errors'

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
          .map((item) => {
            const interrupted = item.statusText === 'Проверяется'
            return {
              ...item,
              isLoading: false,
              orchestratorStatus: '',
              statusText: interrupted ? 'Не завершено' : item.statusText,
              errorInfo: interrupted
                ? {
                    tone: 'warning' as const,
                    title: 'Проверка была прервана',
                    hint: 'Страница была закрыта или обновлена до завершения ответа. Нажмите «Повторить запрос».',
                    retryable: true,
                  }
                : item.errorInfo,
            }
          })
      : []
  } catch {
    return []
  }
}
const sessions = ref<Session[]>(loadSessions())
const sidebarOpen = ref(true)
const searchQuery = ref('')
const requirements = ref('')
const isEditing = ref(false)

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
const userStopped = new Set<number | null>() // запросы, которые пользователь остановил сам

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

const orchestratorStatusTexts: Record<string, string> = {
  ModelCheckerWorking: 'Модель проверяется в Model Checker…',
  LLMWritingExplanation: 'LLM формулирует объяснение результатов…',
  LLMCorrectingText: 'LLM исправляет требования…',
  RecheckingModel: 'Повторная проверка модели…',
  Finished: '',
}

function orchestratorStatusText(status: string): string {
  return status in orchestratorStatusTexts ? orchestratorStatusTexts[status]! : status
}

// авторост поля ввода (только в диалоге; на стартовой карточке высота остаётся из CSS)
const composerRef = ref<HTMLTextAreaElement | null>(null)
const COMPOSER_MAX_HEIGHT = 220
function autoGrow() {
  const el = composerRef.value
  if (!el) return
  if (!activeSession.value) {
    el.style.height = ''
    return
  }
  el.style.height = 'auto'
  const borders = el.offsetHeight - el.clientHeight
  el.style.height = `${Math.min(el.scrollHeight + borders, COMPOSER_MAX_HEIGHT)}px`
}
watch([requirements, activeSessionId], () => nextTick(autoGrow))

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
  currentSession.errorInfo = undefined
  currentSession.fixedPrompt = undefined
  currentSession.showFixedPrompt = false

  let receivedModel = false
  let receivedError = false
  let finished = false // пришла терминальная ошибка: ждать больше нечего, даже если сервер не закрыл поток

  // Исправленный текст — главный результат, поэтому при первом получении раскрываем панель
  function storeFixedPrompt(next: NonNullable<Session['fixedPrompt']>) {
    const hadText = !!currentSession.fixedPrompt?.text?.trim()
    currentSession.fixedPrompt = next
    if (!hadText && next.text?.trim()) currentSession.showFixedPrompt = true
  }

  function handleFrame(frame: ResponseFrame) {
    if (isFixedPromptDto(frame)) {
      storeFixedPrompt({
        ...currentSession.fixedPrompt,
        text: frame.FixedPrompt,
        comment: frame.Comment,
      })
      return
    }

    if (isAnalysisResult(frame)) {
      const hasFix =
        frame.corrected === true ||
        (typeof frame.comment === 'string' && frame.comment.trim() !== '') ||
        !!currentSession.fixedPrompt

      if (hasFix) {
        // Уже полученный fixedPrompt.text приоритетнее frame.text:
        // analysis_result с corrected: true может нести исходный текст, если Corrected == null
        const nextText =
          currentSession.fixedPrompt?.text?.trim() ||
          (frame.corrected && frame.text?.trim()) ||
          frame.text?.trim() ||
          ''
        storeFixedPrompt({
          text: nextText,
          comment: frame.comment ?? currentSession.fixedPrompt?.comment ?? '',
          verified: frame.verified,
          checkerResult: frame.verification ?? undefined,
          model: frame.model ?? undefined,
        })
      }
      return
    }

    if (isOrchestratorStatus(frame)) {
      currentSession.orchestratorStatus = orchestratorStatusText(frame.status)
      return
    }

    if (isModelCheckerResult(frame)) {
      // PROPERTY_VIOLATED и CHECK_INCOMPLETE — это результат проверки, а не ошибка сервера
      currentSession.checkerResult = frame.result

      // Итоговый статус диалога: «Успешно» только если нарушений нет и проверка завершена
      const results = frame.result.results ?? []
      if (results.some((r) => r.status === 'PROPERTY_VIOLATED')) {
        currentSession.status = 'warning'
        currentSession.statusText = 'Есть нарушения'
      } else if (
        frame.result.status !== 'CHECK_COMPLETED' ||
        results.some((r) => r.status === 'TIMEOUT' || r.status === 'ENGINE_ERROR')
      ) {
        currentSession.status = 'warning'
        currentSession.statusText = 'Проверка не завершена'
      } else {
        currentSession.status = 'success'
        currentSession.statusText = 'Требования корректны'
      }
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
      const { info, fatal } = describeStageError(frame.stage, frame.message)
      currentSession.orchestratorStatus = ''

      // Объяснение/исправление не получились — основной результат остаётся на экране
      if (!fatal) {
        currentSession.explanationError = noticeText(info)
        return
      }

      receivedError = true
      finished = true
      currentSession.status = 'error'
      currentSession.statusText = info.title
      currentSession.errorInfo = info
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
          console.log('LLM Error:', frame.MessageType, frame.Message)

          // Модель уже получена, значит сбой на позднем этапе — ничего не стираем
          if (receivedModel) {
            currentSession.explanationError = lateStageNotice()
            return
          }

          const info = describeServiceError(frame.MessageType, frame.Message)
          receivedError = true
          finished = true
          // «Это не описание системы» — не сбой сервера, поэтому не красная ошибка
          currentSession.status = info.tone === 'warning' ? 'warning' : 'error'
          currentSession.statusText = info.tone === 'warning' ? 'Нужно уточнить запрос' : info.title
          currentSession.errorInfo = info
          currentSession.model = null
        }
      }

      return
    }

    if (isParsedBehaviourModelDto(frame)) {
      receivedModel = true

      currentSession.model = frame
      // Итоговый статус выставит результат проверки; пока модель только построена
      currentSession.statusText = 'Модель построена'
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
      body: JSON.stringify({
        Prompt: currentSession.requirements,
        PreviousText: '',
        AutoCorrect: true,
      }),
      signal: controller.signal,
    })

    if (response.status === 401) {
      authStore.logout()
      router.push('/login')
      throw new HttpError(401)
    }

    if (!response.ok) {
      const body = await response.text().catch(() => '')
      throw new HttpError(response.status, body.trim().slice(0, 300))
    }

    if (!response.body) {
      throw new EmptyResponseError()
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

      // После терминальной ошибки данных больше не будет — закрываем поток сами,
      // иначе спиннер висит, пока сервер не оборвёт соединение
      if (finished) {
        await reader.cancel().catch(() => {})
        break
      }
    }

    if (!finished) {
      buffer += decoder.decode()

      if (buffer.trim()) {
        try {
          const frame: ResponseFrame = JSON.parse(buffer)
          handleFrame(frame)
        } catch (e) {
          console.error('Ошибка парсинга:', e)
        }
      }
    }

    if (!receivedModel && !receivedError) {
      throw new EmptyResponseError()
    }

    // Проверка не запускалась (например, оркестратор не прислал её результат), но модель есть
    if (
      receivedModel &&
      !currentSession.errorInfo &&
      !currentSession.checkerResult &&
      currentSession.status === 'warning'
    ) {
      currentSession.status = 'success'
      currentSession.statusText = 'Модель построена'
    }
  } catch (error: unknown) {
    if (error instanceof Error && error.name === 'AbortError') {
      // Отмена нашим же новым запросом или удалением диалога молчит; остановка пользователем — нет
      if (userStopped.delete(sessionId)) {
        currentSession.status = 'warning'
        currentSession.statusText = 'Остановлено'
        currentSession.errorInfo = STOPPED_INFO
      }
    } else {
      console.error('Ошибка:', error)
      const info = describeRequestError(error)

      if (receivedModel) {
        // Часть ответа уже на экране (например, оборвалось соединение) — не стираем её
        currentSession.explanationError = noticeText(info)
      } else {
        currentSession.status = info.tone === 'warning' ? 'warning' : 'error'
        currentSession.statusText = info.title
        currentSession.errorInfo = info
        currentSession.model = null
      }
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

// Повторить последний запрос (после ошибки или остановки) без создания нового сообщения
function retry() {
  const session = activeSession.value
  if (!session || session.isLoading) return
  void askLLM(session.id)
  scrollThreadToBottom()
}

function stopRequest() {
  const id = activeSessionId.value
  if (id === null || !activeSession.value?.isLoading) return
  userStopped.add(id)
  abortControllers.get(id)?.abort()
}

// Лента прокручивается внутри себя, поэтому после отправки опускаем её вниз — к спиннеру и ответу
const threadRef = ref<HTMLElement | null>(null)
function scrollThreadToBottom() {
  nextTick(() => {
    const el = threadRef.value
    if (el) el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
  })
}

// Что показывать во время загрузки: уже готовые шаги и текущее действие
const progressSteps = computed(() => {
  const s = activeSession.value
  if (!s?.isLoading) return []
  const steps: string[] = []
  if (s.model) steps.push('Модель построена')
  if (s.checkerResult) steps.push('Проверка завершена')
  if (s.explanation) steps.push('Объяснение готово')
  if (s.fixedPrompt) steps.push('Исправленные требования готовы')
  return steps
})

const loadingText = computed(() => {
  const s = activeSession.value
  if (!s) return ''
  return (
    s.orchestratorStatus || (s.model ? 'Продолжаем проверку…' : 'Строим модель по вашему тексту…')
  )
})

const historyFallback = { error: 'Ошибка', success: 'Успешно', warning: 'Черновик' } as const
function historyLabel(session: Session): string {
  if (session.status === 'error') return 'Ошибка'
  return session.statusText || historyFallback[session.status]
}

function applyFix(text: string) {
  if (!text.trim()) return
  requirements.value = text
  isEditing.value = false
  nextTick(() => {
    autoGrow()
    composerRef.value?.focus()
    composerRef.value?.setSelectionRange(
      composerRef.value.value.length,
      composerRef.value.value.length,
    )
  })
}

function showFix(turn: AnalysisTurn) {
  if (!turn.fixedPrompt) return
  turn.showFixedPrompt = !turn.showFixedPrompt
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
    showFixedPrompt: false,
  }
  sessions.value.unshift(session)
  activeSessionId.value = session.id
  return session.id
}

function handleStartDialog() {
  if (isEditing.value) {
    saveEdit()
    return
  }
  if (!requirements.value.trim() || activeSession.value?.isLoading) return
  let sessionId = activeSessionId.value
  if (sessionId === null) sessionId = startDialog()
  else saveChanges()
  if (sessionId !== null) {
    requirements.value = ''
    void askLLM(sessionId)
    scrollThreadToBottom()
  }
}

function confirmDiscardDraft(): boolean {
  if (isEditing.value || !requirements.value.trim()) return true
  return window.confirm('В поле ввода есть неотправленный текст. Очистить его?')
}

function newDialog() {
  if (!confirmDiscardDraft()) return
  isEditing.value = false
  activeSessionId.value = null
  requirements.value = ''
  isStartDialog.value = false
}

function openSession(session: Session) {
  if (activeSessionId.value === session.id) return
  if (!confirmDiscardDraft()) return
  isEditing.value = false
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
    errorInfo: session.errorInfo,
    fixedPrompt: session.fixedPrompt,
    showFixedPrompt: session.showFixedPrompt,
  }
  ;(session.previous ??= []).push(previous)
  session.requirements = value
}

function startEdit() {
  const session = activeSession.value
  if (!session || session.isLoading) return

  requirements.value = session.requirements
  isEditing.value = true
  nextTick(() => {
    autoGrow()
    composerRef.value?.focus()
    composerRef.value?.setSelectionRange(
      composerRef.value.value.length,
      composerRef.value.value.length,
    )
  })
}

function cancelEdit() {
  isEditing.value = false
  requirements.value = ''
  nextTick(autoGrow)
}

function saveEdit() {
  const session = activeSession.value
  const value = requirements.value.trim()
  if (!session || !value || session.isLoading) return
  session.requirements = value
  if (!session.previous?.length) {
    session.title = value.length > 45 ? `${value.slice(0, 45)}…` : value
    session.description = value.length > 85 ? `${value.slice(0, 85)}…` : value
  }
  isEditing.value = false
  requirements.value = ''
  void askLLM(session.id)
  scrollThreadToBottom()
}
</script>

<template>
  <div
    class="dialog-page"
    :class="{ 'sidebar-collapsed': !sidebarOpen, 'chat-mode': !!activeSession }"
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

          <ol class="dialog-steps">
            <li>
              <strong>Опишите правила</strong>
              <span>обычным текстом: какие бывают состояния, события и ограничения</span>
            </li>
            <li>
              <strong>Агент построит модель</strong>
              <span>и проверит её формальным верификатором</span>
            </li>
            <li>
              <strong>Получите разбор</strong>
              <span>где требования противоречат друг другу и как их исправить</span>
            </li>
          </ol>
        </header>

        <div v-if="activeSession" ref="threadRef" class="chat-thread">
          <article
            v-for="(turn, index) in [...(activeSession.previous ?? []), activeSession]"
            :key="`${activeSession.id}-${index}`"
            class="chat-turn"
          >
            <div class="chat-user-message">
              <div class="chat-user-head">
                <strong>Вы</strong>
              </div>
              <p>{{ turn.requirements }}</p>
              <button
                v-if="index === (activeSession.previous?.length ?? 0) && !activeSession.isLoading"
                type="button"
                class="chat-copy edit"
                @click="startEdit"
              >
                <span class="edit-icon"></span>
                Редактировать
              </button>
            </div>
            <AnalysisDetails
              :turn="turn"
              :is-last="index === (activeSession.previous?.length ?? 0)"
              :busy="activeSession.isLoading"
              @apply-fix="applyFix"
              @show-fix="showFix(turn)"
              @retry="retry"
            />
          </article>
          <div
            v-if="activeSession.isLoading"
            class="thinking-spinner"
            role="status"
            aria-live="polite"
          >
            <div class="spinner"></div>
            <p class="thinking-text">{{ loadingText }}</p>
            <ul v-if="progressSteps.length" class="progress-steps">
              <li v-for="step in progressSteps" :key="step">{{ step }}</li>
            </ul>
            <button type="button" class="stop-request" @click="stopRequest">Остановить</button>
          </div>
        </div>
        <section class="new-dialog-card" :class="{ 'chat-composer': activeSession }">
          <label for="dialog-requirements" :class="{ 'sr-only': activeSession }">
            {{
              isEditing
                ? 'Редактирование последнего запроса'
                : activeSession
                  ? 'Новая версия требований'
                  : 'Новый диалог: опишите требования'
            }}
          </label>
          <div class="composer-field">
            <textarea
              id="dialog-requirements"
              ref="composerRef"
              v-model="requirements"
              rows="1"
              :placeholder="
                activeSession
                  ? isEditing
                    ? 'Измените требования и отправьте повторно…'
                    : 'Внесите правки и отправьте новую версию на проверку… (Ctrl+Enter)'
                  : 'Опишите правила системы обычным текстом...'
              "
              @keydown.ctrl.enter.prevent="handleStartDialog"
            ></textarea>
            <button
              v-if="activeSession && isEditing"
              type="button"
              class="composer-cancel"
              @click="cancelEdit"
            >
              Отмена
            </button>
            <button
              v-if="activeSession"
              type="button"
              class="composer-send"
              aria-label="Отправить на проверку"
              :title="
                isEditing ? 'Отправить заново (Ctrl+Enter)' : 'Отправить на проверку (Ctrl+Enter)'
              "
              :disabled="!requirements.trim() || activeSession.isLoading"
              @click="handleStartDialog"
            >
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2.2"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path d="M12 19V5M5 12l7-7 7 7" />
              </svg>
            </button>
          </div>
          <div v-if="!activeSession" class="new-dialog-actions">
            <button
              type="button"
              class="start-dialog-button"
              :disabled="!requirements.trim()"
              @click="handleStartDialog"
            >
              Начать диалог
            </button>
          </div>
        </section>

        <!-- Примеры для знакомства с интерфейсом -->
        <section v-if="!activeSession" class="examples">
          <h3 class="examples-title">Не знаете, с чего начать? Попробуйте пример</h3>
          <div class="examples-grid">
            <button
              v-for="example in EXAMPLE_PROMPTS"
              :key="example.id"
              type="button"
              class="example-card"
              @click="applyFix(example.text)"
            >
              <span class="example-tag">{{ example.tag }}</span>
              <strong class="example-title">{{ example.title }}</strong>
              <span class="example-text">{{ example.text }}</span>
              <span class="example-action">Подставить в поле ввода →</span>
            </button>
          </div>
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
                {{ historyLabel(session) }}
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
