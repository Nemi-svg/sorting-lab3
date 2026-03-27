package list

import (
	"reflect"
	"testing"
)

func TestNew(t *testing.T) {
	ll := New[int]()
	if ll == nil {
		t.Error("New() вернул nil")
	}
	if !ll.IsEmpty() {
		t.Error("Новый список должен быть пустым")
	}
	if ll.Size() != 0 {
		t.Errorf("Размер нового списка должен быть 0, получено %d", ll.Size())
	}
}

func TestAddFirst(t *testing.T) {
	ll := New[int]()

	ll.AddFirst(10)
	if ll.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", ll.Size())
	}

	val, _ := ll.GetFirst()
	if val != 10 {
		t.Errorf("Первый элемент должен быть 10, получено %d", val)
	}

	ll.AddFirst(20)
	ll.AddFirst(30)

	if ll.Size() != 3 {
		t.Errorf("Размер должен быть 3, получено %d", ll.Size())
	}

	val, _ = ll.GetFirst()
	if val != 30 {
		t.Errorf("Первый элемент должен быть 30, получено %d", val)
	}

	// Проверяем порядок
	expected := []int{30, 20, 10}
	result := ll.ToSlice()
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestAddLast(t *testing.T) {
	ll := New[int]()

	ll.AddLast(10)
	if ll.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", ll.Size())
	}

	val, _ := ll.GetFirst()
	if val != 10 {
		t.Errorf("Первый элемент должен быть 10, получено %d", val)
	}

	ll.AddLast(20)
	ll.AddLast(30)

	if ll.Size() != 3 {
		t.Errorf("Размер должен быть 3, получено %d", ll.Size())
	}

	val, _ = ll.GetLast()
	if val != 30 {
		t.Errorf("Последний элемент должен быть 30, получено %d", val)
	}

	// Проверяем порядок
	expected := []int{10, 20, 30}
	result := ll.ToSlice()
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestRemoveFirst(t *testing.T) {
	ll := New[int]()
	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	val, ok := ll.RemoveFirst()
	if !ok {
		t.Error("RemoveFirst вернул false")
	}
	if val != 10 {
		t.Errorf("RemoveFirst должен вернуть 10, получено %d", val)
	}

	if ll.Size() != 2 {
		t.Errorf("Размер должен быть 2, получено %d", ll.Size())
	}

	val, _ = ll.GetFirst()
	if val != 20 {
		t.Errorf("Первый элемент после удаления должен быть 20, получено %d", val)
	}

	// Удаляем все элементы
	ll.RemoveFirst()
	ll.RemoveFirst()

	if !ll.IsEmpty() {
		t.Error("Список должен быть пустым")
	}
}

func TestRemoveFirstEmpty(t *testing.T) {
	ll := New[int]()

	val, ok := ll.RemoveFirst()
	if ok {
		t.Error("RemoveFirst из пустого списка должен вернуть false")
	}

	var zero int
	if val != zero {
		t.Errorf("RemoveFirst из пустого списка должен вернуть zero value, получено %v", val)
	}
}

func TestRemoveLast(t *testing.T) {
	ll := New[int]()
	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	val, ok := ll.RemoveLast()
	if !ok {
		t.Error("RemoveLast вернул false")
	}
	if val != 30 {
		t.Errorf("RemoveLast должен вернуть 30, получено %d", val)
	}

	if ll.Size() != 2 {
		t.Errorf("Размер должен быть 2, получено %d", ll.Size())
	}

	val, _ = ll.GetLast()
	if val != 20 {
		t.Errorf("Последний элемент после удаления должен быть 20, получено %d", val)
	}

	// Удаляем все элементы
	ll.RemoveLast()
	ll.RemoveLast()

	if !ll.IsEmpty() {
		t.Error("Список должен быть пустым")
	}
}

func TestRemoveLastSingleElement(t *testing.T) {
	ll := New[int]()
	ll.AddLast(10)

	val, ok := ll.RemoveLast()
	if !ok {
		t.Error("RemoveLast вернул false")
	}
	if val != 10 {
		t.Errorf("RemoveLast должен вернуть 10, получено %d", val)
	}

	if !ll.IsEmpty() {
		t.Error("Список должен быть пустым после удаления единственного элемента")
	}
	if ll.head != nil || ll.tail != nil {
		t.Error("head и tail должны быть nil")
	}
}

func TestRemoveLastEmpty(t *testing.T) {
	ll := New[int]()

	val, ok := ll.RemoveLast()
	if ok {
		t.Error("RemoveLast из пустого списка должен вернуть false")
	}

	var zero int
	if val != zero {
		t.Errorf("RemoveLast из пустого списка должен вернуть zero value, получено %v", val)
	}
}

func TestGetFirst(t *testing.T) {
	ll := New[int]()
	ll.AddLast(10)
	ll.AddLast(20)

	val, ok := ll.GetFirst()
	if !ok {
		t.Error("GetFirst вернул false")
	}
	if val != 10 {
		t.Errorf("GetFirst должен вернуть 10, получено %d", val)
	}

	// Проверяем, что элемент не удалился
	if ll.Size() != 2 {
		t.Errorf("Размер после GetFirst должен быть 2, получено %d", ll.Size())
	}
}

func TestGetFirstEmpty(t *testing.T) {
	ll := New[int]()

	val, ok := ll.GetFirst()
	if ok {
		t.Error("GetFirst из пустого списка должен вернуть false")
	}

	var zero int
	if val != zero {
		t.Errorf("GetFirst из пустого списка должен вернуть zero value, получено %v", val)
	}
}

func TestGetLast(t *testing.T) {
	ll := New[int]()
	ll.AddLast(10)
	ll.AddLast(20)

	val, ok := ll.GetLast()
	if !ok {
		t.Error("GetLast вернул false")
	}
	if val != 20 {
		t.Errorf("GetLast должен вернуть 20, получено %d", val)
	}

	// Проверяем, что элемент не удалился
	if ll.Size() != 2 {
		t.Errorf("Размер после GetLast должен быть 2, получено %d", ll.Size())
	}
}

func TestGetLastEmpty(t *testing.T) {
	ll := New[int]()

	val, ok := ll.GetLast()
	if ok {
		t.Error("GetLast из пустого списка должен вернуть false")
	}

	var zero int
	if val != zero {
		t.Errorf("GetLast из пустого списка должен вернуть zero value, получено %v", val)
	}
}

func TestIsEmpty(t *testing.T) {
	ll := New[int]()

	if !ll.IsEmpty() {
		t.Error("Новый список должен быть пустым")
	}

	ll.AddLast(10)
	if ll.IsEmpty() {
		t.Error("Список не должен быть пустым после AddLast")
	}

	ll.RemoveFirst()
	if !ll.IsEmpty() {
		t.Error("Список должен быть пустым после RemoveFirst")
	}
}

func TestSize(t *testing.T) {
	ll := New[int]()

	if ll.Size() != 0 {
		t.Errorf("Размер должен быть 0, получено %d", ll.Size())
	}

	ll.AddLast(10)
	if ll.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", ll.Size())
	}

	ll.AddFirst(20)
	if ll.Size() != 2 {
		t.Errorf("Размер должен быть 2, получено %d", ll.Size())
	}

	ll.RemoveFirst()
	if ll.Size() != 1 {
		t.Errorf("Размер должен быть 1, получено %d", ll.Size())
	}

	ll.RemoveLast()
	if ll.Size() != 0 {
		t.Errorf("Размер должен быть 0, получено %d", ll.Size())
	}
}

func TestToSlice(t *testing.T) {
	ll := New[int]()

	// Пустой список
	slice := ll.ToSlice()
	if len(slice) != 0 {
		t.Errorf("ToSlice для пустого списка должен вернуть пустой срез, получено %v", slice)
	}

	// С добавлением в конец
	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	expected := []int{10, 20, 30}
	result := ll.ToSlice()
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}

	// С добавлением в начало
	ll2 := New[int]()
	ll2.AddFirst(30)
	ll2.AddFirst(20)
	ll2.AddFirst(10)

	expected = []int{10, 20, 30}
	result = ll2.ToSlice()
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

func TestLinkedListWithStrings(t *testing.T) {
	ll := New[string]()

	ll.AddLast("first")
	ll.AddLast("second")
	ll.AddLast("third")

	val, _ := ll.GetFirst()
	if val != "first" {
		t.Errorf("Ожидалось 'first', получено '%s'", val)
	}

	val, _ = ll.GetLast()
	if val != "third" {
		t.Errorf("Ожидалось 'third', получено '%s'", val)
	}

	val, _ = ll.RemoveFirst()
	if val != "first" {
		t.Errorf("Ожидалось 'first', получено '%s'", val)
	}

	val, _ = ll.RemoveLast()
	if val != "third" {
		t.Errorf("Ожидалось 'third', получено '%s'", val)
	}

	expected := []string{"second"}
	result := ll.ToSlice()
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

// Бенчмарк для списка
func BenchmarkLinkedListAddFirst(b *testing.B) {
	ll := New[int]()
	for i := 0; i < b.N; i++ {
		ll.AddFirst(i)
	}
}

func BenchmarkLinkedListAddLast(b *testing.B) {
	ll := New[int]()
	for i := 0; i < b.N; i++ {
		ll.AddLast(i)
	}
}

func BenchmarkLinkedListRemoveFirst(b *testing.B) {
	ll := New[int]()
	for i := 0; i < b.N; i++ {
		ll.AddLast(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ll.RemoveFirst()
	}
}

func BenchmarkLinkedListRemoveLast(b *testing.B) {
	ll := New[int]()
	for i := 0; i < b.N; i++ {
		ll.AddLast(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ll.RemoveLast()
	}
}

func BenchmarkLinkedListToSlice(b *testing.B) {
	ll := New[int]()
	for i := 0; i < 1000; i++ {
		ll.AddLast(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ll.ToSlice()
	}
}
