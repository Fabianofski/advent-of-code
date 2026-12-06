package lib

type Queue[T any] struct {
	elements []T
}

func (q *Queue[T]) Enqueue(value T) {
	q.elements = append(q.elements, value)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if q.IsEmpty() {
		return zero, true
	}

	frontElement := q.elements[0]
	q.elements[0] = zero
	q.elements = q.elements[1:]
	return frontElement, false
}

func (q *Queue[T]) Peek() (T, bool) {
	var zero T
	if q.IsEmpty() {
		return zero, true
	}
	return q.elements[0], false
}

func (q *Queue[T]) IsEmpty() bool {
	return len(q.elements) == 0
}
