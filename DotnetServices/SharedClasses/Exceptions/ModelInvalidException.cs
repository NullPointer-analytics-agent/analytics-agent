using System;
namespace SharedClasses.Exceptions;

public class ModelInvalidException(string message) : Exception(message);
