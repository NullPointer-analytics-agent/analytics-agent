import type { ParsedBehaviourModelDto, CheckerResult } from '@/api/behaviour'

export interface Session {
  previous?: AnalysisTurn[]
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

export type AnalysisTurn = Pick<Session, 'requirements' | 'status' | 'statusText' | 'model' | 'checkerResult' | 'explanation' | 'explanationError'>
