package lib

import "slices"

type Stack[T comparable] struct {
	elements []T
}

func (s *Stack[T]) Push(value T) {
	s.elements = append(s.elements, value)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if s.IsEmpty() {
		return zero, true
	}

	topIndex := len(s.elements) - 1
	topElement := s.elements[topIndex]
	s.elements[topIndex] = zero
	s.elements = s.elements[:topIndex]
	return topElement, false
}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if s.IsEmpty() {
		return zero, true
	}
	return s.elements[len(s.elements)-1], false
}

func (s *Stack[T]) Contains(value T) bool {
	return slices.Contains(s.elements, value)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.elements) == 0
}
