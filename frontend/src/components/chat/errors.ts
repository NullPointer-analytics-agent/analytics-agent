import type { ErrorInfo } from './types'

// ---------- Классы ошибок запроса ----------

export class HttpError extends Error {
  status: number
  constructor(status: number, message = '') {
    super(message || `HTTP ${status}`)
    this.name = 'HttpError'
    this.status = status
  }
}

export class EmptyResponseError extends Error {
  constructor() {
    super('Backend не вернул модель')
    this.name = 'EmptyResponseError'
  }
}

export function noticeText(info: ErrorInfo): string {
  return info.hint ? `${info.title}. ${info.hint}` : info.title
}

export const STOPPED_INFO: ErrorInfo = {
  tone: 'warning',
  title: 'Запрос остановлен',
  hint: 'Показано то, что успело прийти. Нажмите «Повторить запрос», чтобы запустить проверку заново.',
  retryable: true,
}

export function lateStageNotice(): string {
  return 'Не удалось получить объяснение или исправленный текст от языковой модели. Результаты проверки выше остаются в силе — можно повторить запрос.'
}

export function describeServiceError(type: string, message: string | null): ErrorInfo {
  const text = (message ?? '').trim()

  switch (type) {
    case 'UserPromptInvalid':
      return {
        tone: 'warning',
        title: 'Это не похоже на описание поведения системы',
        hint: 'Опишите, какие у системы бывают состояния, какие в ней происходят события и какие действуют правила. Можно начать с одного из примеров.',
        reason: text || undefined,
        suggestExample: true,
      }
    case 'BehaviourModelInvalid':
      return {
        tone: 'error',
        title: 'Не удалось построить модель по этому тексту',
        hint: 'Языковая модель вернула ответ в неподходящем формате. Переформулируйте требования короче и конкретнее.',
        details: text || undefined,
        retryable: false,
      }
    case 'LlmConnectionError':
      return {
        tone: 'error',
        title: 'Нет связи с языковой моделью',
        hint: 'Сервис ИИ временно недоступен. Подождите немного и повторите запрос.',
        details: text || undefined,
        retryable: true,
      }
    case 'UnknownException':
      return {
        tone: 'error',
        title: 'Внутренняя ошибка сервиса',
        hint: 'Это сбой на стороне сервера, а не проблема в ваших требованиях. Повторите запрос; если ошибка остаётся — сообщите команде.',
        details: text || undefined,
        retryable: true,
      }
    default:
      return {
        tone: 'error',
        title: 'Сервис вернул ошибку',
        hint: 'Это неожиданный ответ сервиса. Проверьте текст требований или сообщите команде, приложив технические подробности.',
        details: text ? `${type}: ${text}` : type,
        retryable: false,
      }
  }
}

export function describeStageError(
  stage: string,
  message: string,
): { info: ErrorInfo; fatal: boolean } {
  const details = message.trim() || undefined

  if (stage === 'llm') {
    const match = /^(UserPromptInvalid|BehaviourModelInvalid|LlmConnectionError|UnknownException):\s*([\s\S]*)$/.exec(message)
    if (match) return { info: describeServiceError(match[1]!, match[2] ?? ''), fatal: true }
  }
  if (stage === 'correction' && message.startsWith('Не удалось подтвердить сохранение')) {
    return {
      fatal: false,
      info: {
        tone: 'warning',
        title: 'Исправление отклонено',
        hint: 'Не удалось подтвердить, что все исходные требования сохранены. Показана исходная проверка.',
      },
    }
  }

  switch (stage) {
    case 'llm':
      return {
        fatal: true,
        info: {
          tone: 'error',
          title: 'Не удалось построить модель',
          hint: 'Языковая модель не смогла обработать этот текст. Переформулируйте или упростите требования.',
          details,
          retryable: false,
        },
      }
    case 'model_checker':
      return {
        fatal: true,
        info: {
          tone: 'error',
          title: 'Не удалось проверить модель',
          hint: 'Model Checker не вернул результат. Упростите требования: уменьшите диапазоны чисел, уберите лишние переменные или сократите число правил. Если модель построена, она показана ниже.',
          details,
          retryable: false,
        },
      }
    case 'property_validation':
      return {
        fatal: true,
        info: {
          tone: 'error',
          title: 'Не удалось подготовить правила для проверки',
          hint: 'Модель построена, но заданные в ней правила нельзя проверить. Уточните в тексте, что должно выполняться всегда, и отправьте новую версию.',
          details,
          retryable: false,
        },
      }
    case 'explanation':
      return {
        fatal: false,
        info: {
          tone: 'warning',
          title: 'Не удалось сформулировать объяснение',
          hint: 'Результаты проверки ниже остаются в силе — разберите контрпример вручную или повторите запрос.',
          details,
          retryable: true,
        },
      }
    case 'correction':
      return {
        fatal: false,
        info: {
          tone: 'warning',
          title: 'Не удалось автоматически исправить требования',
          hint: 'Скорректируйте текст вручную по результатам проверки или повторите запрос.',
          details,
          retryable: true,
        },
      }
    default:
      return {
        fatal: true,
        info: {
          tone: 'error',
          title: 'Ошибка при обработке запроса',
          hint: 'Повторите запрос. Если ошибка остаётся — сообщите команде.',
          details,
          retryable: true,
        },
      }
  }
}

// ---------- Ошибки соединения и HTTP ----------

function describeHttpError(error: HttpError): ErrorInfo {
  const details =
    error.message && error.message !== `HTTP ${error.status}`
      ? `HTTP ${error.status}: ${error.message}`
      : `HTTP ${error.status}`
  const status = error.status

  if (status === 401) {
    return {
      tone: 'warning',
      title: 'Сессия истекла',
      hint: 'Войдите в аккаунт снова.',
      details,
    }
  }
  if (status === 403) {
    return {
      tone: 'error',
      title: 'Нет доступа к сервису',
      hint: 'У вашего аккаунта нет прав на этот запрос. Обратитесь к администратору.',
      details,
    }
  }
  if (status === 404) {
    return {
      tone: 'error',
      title: 'Сервис не найден',
      hint: 'Адрес API недоступен: проверьте, что шлюз запущен и маршрут /api/chat/ настроен.',
      details,
      retryable: true,
    }
  }
  if (status === 408 || status === 504) {
    return {
      tone: 'error',
      title: 'Сервер не ответил вовремя',
      hint: 'Запрос выполнялся слишком долго. Повторите позже или сократите текст требований.',
      details,
      retryable: true,
    }
  }
  if (status === 413) {
    return {
      tone: 'error',
      title: 'Текст слишком длинный',
      hint: 'Сократите описание или разбейте его на несколько независимых частей.',
      details,
    }
  }
  if (status === 400 || status === 422) {
    return {
      tone: 'error',
      title: 'Сервер не принял запрос',
      hint: 'Проверьте текст требований: возможно, он содержит недопустимые символы.',
      details,
    }
  }
  if (status === 429) {
    return {
      tone: 'warning',
      title: 'Слишком много запросов',
      hint: 'Подождите минуту и повторите запрос.',
      details,
      retryable: true,
    }
  }
  if (status === 502 || status === 503) {
    return {
      tone: 'error',
      title: 'Сервис временно недоступен',
      hint: 'Бэкенд не отвечает или перезапускается. Повторите запрос через минуту.',
      details,
      retryable: true,
    }
  }
  if (status >= 500) {
    return {
      tone: 'error',
      title: 'Ошибка на стороне сервера',
      hint: 'Это сбой сервиса, а не проблема в ваших требованиях. Повторите запрос; если ошибка остаётся — сообщите команде.',
      details,
      retryable: true,
    }
  }
  return {
    tone: 'error',
    title: 'Не удалось выполнить запрос',
    hint: 'Повторите запрос. Если ошибка остаётся — сообщите команде.',
    details,
    retryable: true,
  }
}

export function describeRequestError(error: unknown): ErrorInfo {
  if (error instanceof HttpError) return describeHttpError(error)

  if (error instanceof EmptyResponseError) {
    return {
      tone: 'error',
      title: 'Сервер завершил ответ, не прислав модель',
      hint: 'Повторите запрос. Если так происходит снова — это проблема на стороне сервера.',
      retryable: true,
    }
  }

  // fetch() выбрасывает TypeError при обрыве соединения, в том числе посреди потока
  if (error instanceof TypeError) {
    return {
      tone: 'error',
      title: 'Нет связи с сервером',
      hint: 'Проверьте подключение к интернету и что бэкенд запущен, затем повторите запрос. Если ответ уже начал приходить, соединение могло оборваться.',
      details: error.message,
      retryable: true,
    }
  }

  return {
    tone: 'error',
    title: 'Непредвиденная ошибка',
    hint: 'Повторите запрос. Если ошибка повторяется — сообщите команде.',
    details: error instanceof Error ? error.message : String(error),
    retryable: true,
  }
}
