using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;
using System;
using System.Collections.Generic;
using System.Text;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal static class RpnBuilder
{
    public static List<Token> Build(List<Token> infix)
    {
        Stack<Operator> operatorStack = [];
        List<Token> output = [];

        int openedBrackets = 0;

        foreach(Token token in infix)
        {
            if(token is Compare compareOperand)
            {
                output.Add(compareOperand);
            }
            else if(token is Operator currentOperator)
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
                        throw new ArgumentException("Invalid closing bracket");
                    }

                    while (true)
                    {
                        Operator fromStack = operatorStack.Pop();

                        if (fromStack.IsLeftBracket) break;

                        output.Add(fromStack);
                    }
                    openedBrackets--;
                }
                else
                {
                    while (operatorStack.Count > 0 && !operatorStack.Peek().IsLeftBracket)
                    {
                        Operator fromStack = operatorStack.Peek();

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
            throw new ArgumentException("Missing closing bracket");
        }

        while (operatorStack.Count > 0)
        {
            output.Add(operatorStack.Pop());
        }

        return output;
    }
}
