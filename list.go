package list

import "fmt"

// Node - узел односвязного списка с дженериками
type Node[T any] struct {
	Data T
	next *Node[T]
}

// LinkedList - структура односвязного списка с дженериками
type LinkedList[T any] struct {
	head *Node[T]
	tail *Node[T]
	size int
}

// New - создает новый список
func New[T any]() *LinkedList[T] {
	return &LinkedList[T]{
		head: nil,
		tail: nil,
		size: 0,
	}
}

// AddFirst - добавляет элемент в начало списка
func (ll *LinkedList[T]) AddFirst(data T) {
	newNode := &Node[T]{Data: data, next: ll.head}

	if ll.head == nil {
		ll.tail = newNode
	}

	ll.head = newNode
	ll.size++
}

// AddLast - добавляет элемент в конец списка
func (ll *LinkedList[T]) AddLast(data T) {
	newNode := &Node[T]{Data: data, next: nil}

	if ll.head == nil {
		ll.head = newNode
		ll.tail = newNode
	} else {
		ll.tail.next = newNode
		ll.tail = newNode
	}

	ll.size++
}

// RemoveFirst - удаляет первый элемент
func (ll *LinkedList[T]) RemoveFirst() (T, bool) {
	var zero T
	if ll.head == nil {
		return zero, false
	}

	data := ll.head.Data
	ll.head = ll.head.next

	if ll.head == nil {
		ll.tail = nil
	}

	ll.size--
	return data, true
}

// RemoveLast - удаляет последний элемент
func (ll *LinkedList[T]) RemoveLast() (T, bool) {
	var zero T
	if ll.head == nil {
		return zero, false
	}

	if ll.head == ll.tail {
		data := ll.head.Data
		ll.head = nil
		ll.tail = nil
		ll.size--
		return data, true
	}

	current := ll.head
	for current.next != ll.tail {
		current = current.next
	}

	data := ll.tail.Data
	current.next = nil
	ll.tail = current
	ll.size--

	return data, true
}

// GetFirst - возвращает первый элемент
func (ll *LinkedList[T]) GetFirst() (T, bool) {
	var zero T
	if ll.head == nil {
		return zero, false
	}
	return ll.head.Data, true
}

// GetLast - возвращает последний элемент
func (ll *LinkedList[T]) GetLast() (T, bool) {
	var zero T
	if ll.tail == nil {
		return zero, false
	}
	return ll.tail.Data, true
}

// Size - возвращает размер списка
func (ll *LinkedList[T]) Size() int {
	return ll.size
}

// IsEmpty - проверяет, пуст ли список
func (ll *LinkedList[T]) IsEmpty() bool {
	return ll.size == 0
}

// Print - выводит все элементы списка (только для типов, поддерживающих fmt.Stringer)
func (ll *LinkedList[T]) Print() {
	fmt.Print("Список: ")
	current := ll.head
	for current != nil {
		fmt.Printf("%v ", current.Data)
		current = current.next
	}
	fmt.Println()
}

// ToSlice - преобразует список в срез
func (ll *LinkedList[T]) ToSlice() []T {
	result := make([]T, 0, ll.size)
	current := ll.head
	for current != nil {
		result = append(result, current.Data)
		current = current.next
	}
	return result
}
