package queue

import "errors"

// Queue - структура очереди с дженериками
type Queue[T any] struct {
	elements []T
}

// New - создает новую очередь
func New[T any]() *Queue[T] {
	return &Queue[T]{
		elements: make([]T, 0),
	}
}

// Enqueue - добавляет элемент в конец очереди
func (q *Queue[T]) Enqueue(element T) {
	q.elements = append(q.elements, element)
}

// Dequeue - удаляет и возвращает элемент из начала очереди
func (q *Queue[T]) Dequeue() (T, error) {
	var zero T
	if q.IsEmpty() {
		return zero, errors.New("очередь пуста")
	}

	element := q.elements[0]
	q.elements = q.elements[1:]

	return element, nil
}

// Front - возвращает первый элемент без удаления
func (q *Queue[T]) Front() (T, error) {
	var zero T
	if q.IsEmpty() {
		return zero, errors.New("очередь пуста")
	}

	return q.elements[0], nil
}

// IsEmpty - проверяет, пуста ли очередь
func (q *Queue[T]) IsEmpty() bool {
	return len(q.elements) == 0
}

// Size - возвращает размер очереди
func (q *Queue[T]) Size() int {
	return len(q.elements)
}

// Clear - очищает очередь
func (q *Queue[T]) Clear() {
	q.elements = make([]T, 0)
}
