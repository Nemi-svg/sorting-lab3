package stack

import "testing"

func TestNew(t *testing.T) {
	s := New[int]()
	if s == nil {
		t.Error("New() вернул nil")
	}
	if !s.IsEmpty() {
		t.Error("Новый стек должен быть пустым")
	}
	if s.Size() != 0 {
		t.Errorf("Размер нового стека должен быть 0, получено %d", s.Size())
	}
}

func TestPush(t *testing.T) {
	s := New[int]()

	// Добавляем элементы
	s.Push(10)
	if s.IsEmpty() {
		t.Error("Стек не должен быть пустым после Push")
	}
	if s.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", s.Size())
	}

	s.Push(20)
	s.Push(30)
	if s.Size() != 3 {
		t.Errorf("Размер должен быть 3, получено %d", s.Size())
	}
}

func TestPop(t *testing.T) {
	s := New[int]()
	s.Push(10)
	s.Push(20)
	s.Push(30)

	// Проверяем порядок LIFO
	val, err := s.Pop()
	if err != nil {
		t.Errorf("Pop вернул ошибку: %v", err)
	}
	if val != 30 {
		t.Errorf("Pop должен вернуть 30, получено %d", val)
	}

	val, err = s.Pop()
	if val != 20 {
		t.Errorf("Pop должен вернуть 20, получено %d", val)
	}

	val, err = s.Pop()
	if val != 10 {
		t.Errorf("Pop должен вернуть 10, получено %d", val)
	}

	if s.Size() != 0 {
		t.Errorf("Размер после всех Pop должен быть 0, получено %d", s.Size())
	}
}

func TestPopEmpty(t *testing.T) {
	s := New[int]()

	val, err := s.Pop()
	if err == nil {
		t.Error("Pop из пустого стека должен вернуть ошибку")
	}

	var zero int
	if val != zero {
		t.Errorf("Pop из пустого стека должен вернуть zero value, получено %v", val)
	}
}

func TestPeek(t *testing.T) {
	s := New[int]()
	s.Push(10)
	s.Push(20)

	val, err := s.Peek()
	if err != nil {
		t.Errorf("Peek вернул ошибку: %v", err)
	}
	if val != 20 {
		t.Errorf("Peek должен вернуть 20, получено %d", val)
	}

	// Проверяем, что Peek не удаляет элемент
	if s.Size() != 2 {
		t.Errorf("Размер после Peek должен остаться 2, получено %d", s.Size())
	}
}

func TestPeekEmpty(t *testing.T) {
	s := New[int]()

	val, err := s.Peek()
	if err == nil {
		t.Error("Peek из пустого стека должен вернуть ошибку")
	}

	var zero int
	if val != zero {
		t.Errorf("Peek из пустого стека должен вернуть zero value, получено %v", val)
	}
}

func TestIsEmpty(t *testing.T) {
	s := New[int]()

	if !s.IsEmpty() {
		t.Error("Новый стек должен быть пустым")
	}

	s.Push(10)
	if s.IsEmpty() {
		t.Error("Стек не должен быть пустым после Push")
	}

	s.Pop()
	if !s.IsEmpty() {
		t.Error("Стек должен быть пустым после Pop")
	}
}

func TestSize(t *testing.T) {
	s := New[int]()

	if s.Size() != 0 {
		t.Errorf("Размер должен быть 0, получено %d", s.Size())
	}

	for i := 1; i <= 5; i++ {
		s.Push(i)
		if s.Size() != i {
			t.Errorf("Размер должен быть %d, получено %d", i, s.Size())
		}
	}

	for i := 4; i >= 0; i-- {
		s.Pop()
		if s.Size() != i {
			t.Errorf("Размер после Pop должен быть %d, получено %d", i, s.Size())
		}
	}
}

func TestStackWithStrings(t *testing.T) {
	s := New[string]()

	s.Push("first")
	s.Push("second")
	s.Push("third")

	val, _ := s.Pop()
	if val != "third" {
		t.Errorf("Ожидалось 'third', получено '%s'", val)
	}

	val, _ = s.Peek()
	if val != "second" {
		t.Errorf("Ожидалось 'second', получено '%s'", val)
	}
}

// Бенчмарк для стека
func BenchmarkStackPush(b *testing.B) {
	s := New[int]()
	for i := 0; i < b.N; i++ {
		s.Push(i)
	}
}

func BenchmarkStackPop(b *testing.B) {
	s := New[int]()
	for i := 0; i < b.N; i++ {
		s.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Pop()
	}
}
