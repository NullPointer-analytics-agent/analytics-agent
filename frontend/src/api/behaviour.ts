export type VariableType = 'Integer' | 'Enum' | 'Boolean'

export interface VariableDefinition {
  VariableName: string
  VariableType: VariableType
  IntegerMin: number | null
  IntegerMax: number | null
  EnumValues: string[] | null
}

export type PropertyType = 'Invariant' | 'Reachable' | 'ForbiddenState' | 'DeadlockFree'

export interface ValueContainer {
  EnumValue: string | null
  IntValue: number | null
  BoolValue: boolean | null
}

export interface ParsedVariableState {
  ReferencedVariableName: string
  Value: ValueContainer
}

export type OperatorType = 'And' | 'Or' | 'Not' | 'LeftBracket' | 'RightBracket'

export type CompareOperatorType =
  'Equal' | 'NotEqual' | 'Greater' | 'Less' | 'GreaterOrEqual' | 'LessOrEqual'

export interface OperatorToken {
  token_type: 'operator'
  OperatorType: OperatorType
}

export interface CompareToken {
  token_type: 'compare_operand'
  ReferencedVariableName: string
  OperatorType: CompareOperatorType
  Value: ValueContainer
  LeftIsVariable: boolean
}

export type Token = OperatorToken | CompareToken

export interface ParsedExpression {
  TokenListLength: number
  Infix: Token[] | null
  Rpn: Token[] | null
  TreeRoot: null
}

export interface ParsedTransition {
  Name: string
  Guard: ParsedExpression | null
  Effects: ParsedVariableState[]
}

export interface ParsedProperty {
  PropertyType: PropertyType
  Guard: ParsedExpression | null
}

export interface ParsedBehaviourModelDto {
  type: 'parsed_behaviour_model_dto'
  Definitions: VariableDefinition[]
  InitialStates: ParsedVariableState[]
  Transitions: ParsedTransition[]
  Properties: ParsedProperty[]
}

export type MessageType = string

export interface MessageDto {
  type: 'message_dto'
  MessageType: MessageType
  Message: string | null
}

// --- Кадры оркестратора (контракт от бэкенда) ---
export interface OrchestratorStatus {
  type: 'orchestrator_status'
  status: 'ModelCheckerWorking' | 'LLMWritingExplanation' | 'Finished'
}

export interface Step {
  number: number
  transition?: string
  state: Record<string, string | number | boolean>
}

export interface Trace {
  steps: Step[]
}

export interface PropertyResult {
  property_id: string
  property_type: 'invariant' | 'forbidden_state' | 'reachable' | 'deadlock_free'
  status: 'PROPERTY_HOLDS' | 'PROPERTY_VIOLATED' | 'TIMEOUT' | 'ENGINE_ERROR'
  counterexample?: Trace // последовательность состояний, приводящая к нарушению свойства
  witness?: Trace // последовательность состояний, подтверждающая достижимость
  error?: string
}

export interface CheckerResult {
  status: 'CHECK_COMPLETED' | 'CHECK_INCOMPLETE'
  engine: string
  results?: PropertyResult[]
  error?: string
}

export interface ModelCheckerResult {
  type: 'model_checker_result'
  result: CheckerResult
}

export interface OrchestratorError {
  type: 'orchestrator_error'
  stage: 'llm' | 'model_checker' | 'explanation'
  message: string
}

// Итоговое объяснение результатов проверки (контракт с C# согласовывается, см. handleFrame)
export interface ExplanationResponseDto {
  type: 'explanation_response_dto'
  Review: string
  Hints: string[]
}

export type ResponseFrame =
  | MessageDto
  | ParsedBehaviourModelDto
  | OrchestratorStatus
  | ModelCheckerResult
  | OrchestratorError
  | ExplanationResponseDto

export function isMessageDto(frame: ResponseFrame): frame is MessageDto {
  return frame.type === 'message_dto'
}

export function isParsedBehaviourModelDto(frame: ResponseFrame): frame is ParsedBehaviourModelDto {
  return frame.type === 'parsed_behaviour_model_dto'
}

export function isOrchestratorStatus(frame: ResponseFrame): frame is OrchestratorStatus {
  return frame.type === 'orchestrator_status'
}

export function isModelCheckerResult(frame: ResponseFrame): frame is ModelCheckerResult {
  return frame.type === 'model_checker_result'
}

export function isOrchestratorError(frame: ResponseFrame): frame is OrchestratorError {
  return frame.type === 'orchestrator_error'
}

export function isExplanationResponse(frame: ResponseFrame): frame is ExplanationResponseDto {
  return frame.type === 'explanation_response_dto'
}
