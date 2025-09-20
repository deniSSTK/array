package array

import "fmt"

type Dynamic[T any] struct {
	items []T
	Len   int
}

func NewDynamic[T any](items ...T) Array[T] {
	return &Dynamic[T]{items: items, Len: len(items)}
}

func (l *Dynamic[T]) Add(item T) error {
	l.items = append(l.items, item)
	l.updateLength()
	return nil
}

func (l *Dynamic[T]) Get(index int) (T, error) {
	if index < 0 {
		var zero T
		return zero, ErrIndexCannotBeLessThanZero
	} else if index >= len(l.items) {
		var zero T
		return zero, ErrIndexOutOfRange
	}
	return l.items[index], nil
}

func (l *Dynamic[T]) GetAll() []T {
	return l.items
}

//func (l *Dynamic[T]) RemoveLast(item T) error {}

//func (l *Dynamic[T]) RemoveFirst(item T) error {}

func (l *Dynamic[T]) RemoveByIndex(index int) error {
	fmt.Println(index)
	if index < 0 {
		return ErrIndexCannotBeLessThanZero
	} else if index >= len(l.items) {
		return ErrIndexOutOfRange
	}

	l.items = append(l.items[:index], l.items[index+1:]...)
	return nil
}

func (l *Dynamic[T]) updateLength() {
	l.Len = len(l.items)
}
