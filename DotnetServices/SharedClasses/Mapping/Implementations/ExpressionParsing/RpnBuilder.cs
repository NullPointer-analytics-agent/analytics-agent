using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;
using SharedClasses.Exceptions;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal static class RpnBuilder
{
    public static List<Token> Build(List<Token> infix)
    {
        Stack<LogicOperator> operatorStack = [];
        List<Token> output = [];

        int openedBrackets = 0;

        foreach(Token token in infix)
        {
            if(token is Compare compareOperand)
            {
                output.Add(compareOperand);
            }
            else if(token is LogicOperator currentOperator)
            {
                if (currentOperator.IsLeftBracket)
                {
                    operatorStack.Push(currentOperator);
                    openedBrackets++;
                }
                else if (currentOperator.IsRightBracket)
                {
                    if (openedBrackets == 0)
                    {
                        throw new ModelInvalidException("Invalid closing bracket");
                    }

                    while (true)
                    {
                        LogicOperator fromStack = operatorStack.Pop();

                        if (fromStack.IsLeftBracket) break;

                        output.Add(fromStack);
                    }
                    openedBrackets--;
                }
                else
                {
                    while (operatorStack.Count > 0 && !operatorStack.Peek().IsLeftBracket)
                    {
                        LogicOperator fromStack = operatorStack.Peek();

                        if (
                            fromStack.Priority > currentOperator.Priority ||
                            fromStack.Priority == currentOperator.Priority &&
                            currentOperator.IsLeftAssociative
                        ) output.Add(operatorStack.Pop());

                        else break;
                    }
                    operatorStack.Push(currentOperator);
                }
            }
        }

        if(openedBrackets > 0)
        {
            throw new ModelInvalidException("Missing closing bracket");
        }

        while (operatorStack.Count > 0)
        {
            output.Add(operatorStack.Pop());
        }

        return output;
    }
}
