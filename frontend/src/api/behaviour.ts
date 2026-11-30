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

export type OperatorType = 0 | 1 | 2 | 3 | 4

export type CompareOperatorType = 0 | 1 | 2 | 3 | 4 | 5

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

export type MessageType = 0 | 1 | 2 | 3 | 4 | 5

export interface MessageDto {
  type: 'message_dto'
  MessageType: MessageType
  Message: string | null
}

export type ResponseFrame = MessageDto | ParsedBehaviourModelDto

export function isMessageDto(frame: ResponseFrame): frame is MessageDto {
  return frame.type === 'message_dto'
}

export function isParsedBehaviourModelDto(frame: ResponseFrame): frame is ParsedBehaviourModelDto {
  return frame.type === 'parsed_behaviour_model_dto'
}
