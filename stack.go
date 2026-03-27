package stack

import "errors"

// Stack - структура стека с дженериками
type Stack[T any] struct {
	elements []T
}

// New - создает новый стек
func New[T any]() *Stack[T] {
	return &Stack[T]{
		elements: make([]T, 0),
	}
}

// Push - добавляет элемент на вершину стека
func (s *Stack[T]) Push(element T) {
	s.elements = append(s.elements, element)
}

// Pop - удаляет и возвращает элемент с вершины стека
func (s *Stack[T]) Pop() (T, error) {
	var zero T
	if s.IsEmpty() {
		return zero, errors.New("стек пуст")
	}

	index := len(s.elements) - 1
	element := s.elements[index]
	s.elements = s.elements[:index]

	return element, nil
}

// Peek - возвращает элемент с вершины стека без удаления
func (s *Stack[T]) Peek() (T, error) {
	var zero T
	if s.IsEmpty() {
		return zero, errors.New("стек пуст")
	}

	return s.elements[len(s.elements)-1], nil
}

// IsEmpty - проверяет, пуст ли стек
func (s *Stack[T]) IsEmpty() bool {
	return len(s.elements) == 0
}

// Size - возвращает размер стека
func (s *Stack[T]) Size() int {
	return len(s.elements)
}
