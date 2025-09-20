package array

import (
	"errors"
)

var ErrIndexOutOfRange = errors.New("array: index out of range")
var ErrIndexCannotBeLessThanZero = errors.New("array: index cannot be less than zero")

type Array[T any] interface {
	Add(item T) error
	Get(index int) (T, error)
	GetAll() []T

	//RemoveLast(item T) error
	//RemoveFirst(item T) error
	RemoveByIndex(index int) error

	//Map()
	//Filter()
	//AddFirst(item T) error
}

type ArrayComparable[T comparable] interface {
	Array[T]
	Remove(item T) error

	//Find()
}
