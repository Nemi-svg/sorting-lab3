package queue

import "testing"

func TestNew(t *testing.T) {
	q := New[int]()
	if q == nil {
		t.Error("New() вернул nil")
	}
	if !q.IsEmpty() {
		t.Error("Новая очередь должна быть пустой")
	}
	if q.Size() != 0 {
		t.Errorf("Размер новой очереди должен быть 0, получено %d", q.Size())
	}
}

func TestEnqueue(t *testing.T) {
	q := New[int]()

	q.Enqueue(10)
	if q.IsEmpty() {
		t.Error("Очередь не должна быть пустой после Enqueue")
	}
	if q.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", q.Size())
	}

	q.Enqueue(20)
	q.Enqueue(30)
	if q.Size() != 3 {
		t.Errorf("Размер должен быть 3, получено %d", q.Size())
	}
}

func TestDequeue(t *testing.T) {
	q := New[int]()
	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	// Проверяем порядок FIFO
	val, err := q.Dequeue()
	if err != nil {
		t.Errorf("Dequeue вернул ошибку: %v", err)
	}
	if val != 10 {
		t.Errorf("Dequeue должен вернуть 10, получено %d", val)
	}

	val, err = q.Dequeue()
	if val != 20 {
		t.Errorf("Dequeue должен вернуть 20, получено %d", val)
	}

	val, err = q.Dequeue()
	if val != 30 {
		t.Errorf("Dequeue должен вернуть 30, получено %d", val)
	}

	if q.Size() != 0 {
		t.Errorf("Размер после всех Dequeue должен быть 0, получено %d", q.Size())
	}
}

func TestDequeueEmpty(t *testing.T) {
	q := New[int]()

	val, err := q.Dequeue()
	if err == nil {
		t.Error("Dequeue из пустой очереди должен вернуть ошибку")
	}

	var zero int
	if val != zero {
		t.Errorf("Dequeue из пустой очереди должен вернуть zero value, получено %v", val)
	}
}

func TestFront(t *testing.T) {
	q := New[int]()
	q.Enqueue(10)
	q.Enqueue(20)

	val, err := q.Front()
	if err != nil {
		t.Errorf("Front вернул ошибку: %v", err)
	}
	if val != 10 {
		t.Errorf("Front должен вернуть 10, получено %d", val)
	}

	// Проверяем, что Front не удаляет элемент
	if q.Size() != 2 {
		t.Errorf("Размер после Front должен остаться 2, получено %d", q.Size())
	}
}

func TestFrontEmpty(t *testing.T) {
	q := New[int]()

	val, err := q.Front()
	if err == nil {
		t.Error("Front из пустой очереди должен вернуть ошибку")
	}

	var zero int
	if val != zero {
		t.Errorf("Front из пустой очереди должен вернуть zero value, получено %v", val)
	}
}

func TestIsEmpty(t *testing.T) {
	q := New[int]()

	if !q.IsEmpty() {
		t.Error("Новая очередь должна быть пустой")
	}

	q.Enqueue(10)
	if q.IsEmpty() {
		t.Error("Очередь не должна быть пустой после Enqueue")
	}

	q.Dequeue()
	if !q.IsEmpty() {
		t.Error("Очередь должна быть пустой после Dequeue")
	}
}

func TestSize(t *testing.T) {
	q := New[int]()

	if q.Size() != 0 {
		t.Errorf("Размер должен быть 0, получено %d", q.Size())
	}

	for i := 1; i <= 5; i++ {
		q.Enqueue(i)
		if q.Size() != i {
			t.Errorf("Размер должен быть %d, получено %d", i, q.Size())
		}
	}

	for i := 4; i >= 0; i-- {
		q.Dequeue()
		if q.Size() != i {
			t.Errorf("Размер после Dequeue должен быть %d, получено %d", i, q.Size())
		}
	}
}

func TestClear(t *testing.T) {
	q := New[int]()
	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	q.Clear()

	if !q.IsEmpty() {
		t.Error("Очередь должна быть пустой после Clear")
	}
	if q.Size() != 0 {
		t.Errorf("Размер после Clear должен быть 0, получено %d", q.Size())
	}

	// Проверяем, что можно использовать после Clear
	q.Enqueue(40)
	if q.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", q.Size())
	}

	val, _ := q.Front()
	if val != 40 {
		t.Errorf("Front должен вернуть 40, получено %d", val)
	}
}

func TestQueueWithStrings(t *testing.T) {
	q := New[string]()

	q.Enqueue("first")
	q.Enqueue("second")
	q.Enqueue("third")

	val, _ := q.Dequeue()
	if val != "first" {
		t.Errorf("Ожидалось 'first', получено '%s'", val)
	}

	val, _ = q.Front()
	if val != "second" {
		t.Errorf("Ожидалось 'second', получено '%s'", val)
	}
}

// Бенчмарк для очереди
func BenchmarkQueueEnqueue(b *testing.B) {
	q := New[int]()
	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
	}
}

func BenchmarkQueueDequeue(b *testing.B) {
	q := New[int]()
	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		q.Dequeue()
	}
}
