package main

import (
	"reflect"
	"testing"
)

func insertionSort(arr []int) {
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1

		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

func TestInsertionSort_FromLesson(t *testing.T) {
	arr := []int{542, -565, 531, -294, -56, 14, 270, -51, -914, 605, -117, -768, 331, 708, -603, 84, -548, 579, 434, 751, 592, -349, 408, -602, 721, 909, 170, -432, -970, -171, -972, 316, 405, -676, -929, -795, -682, -646, 46, -609, -84, 180, -158, -662, -384, 854, -721, 39, 180, -197, -818, -946, -529, -555, -36, -853, -322, 540, -936, -919, 473, 978, 782, 586, 869, 333, -977, -548, -789, 988, -393, 807, -609, 997, 824, -480, -205, -576, 856, 494, 131, 40, -601, 467, 221, -640, 34, -220, 482, 948, 523, -27, -771, -914, 438, 957, 205, -411, -749, -723}

	insertionSort(arr)

	for i := 1; i < len(arr); i++ {
		if arr[i] < arr[i-1] {
			t.Errorf("Массив не отсортирован: arr[%d]=%d > arr[%d]=%d",
				i-1, arr[i-1], i, arr[i])
		}
	}
}

func TestInsertionSort_Empty(t *testing.T) {
	arr := []int{}
	insertionSort(arr)

	if len(arr) != 0 {
		t.Errorf("Ожидалась пустой слайс, получен %v", arr)
	}
}

func TestInsertionSort_SingleElement(t *testing.T) {
	arr := []int{42}
	expected := []int{42}
	insertionSort(arr)

	if !reflect.DeepEqual(arr, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, arr)
	}
}

func TestInsertionSort_AlreadySorted(t *testing.T) {
	arr := []int{-10, -5, 0, 5, 10}
	expected := []int{-10, -5, 0, 5, 10}
	insertionSort(arr)

	if !reflect.DeepEqual(arr, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, arr)
	}
}

func TestInsertionSort_ReverseSorted(t *testing.T) {
	arr := []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	insertionSort(arr)

	if !reflect.DeepEqual(arr, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, arr)
	}
}

func TestInsertionSort_Duplicates(t *testing.T) {
	arr := []int{5, 2, 5, 1, 5, 3, 5, 4}
	expected := []int{1, 2, 3, 4, 5, 5, 5, 5}
	insertionSort(arr)

	if !reflect.DeepEqual(arr, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, arr)
	}
}
