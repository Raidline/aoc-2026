package utils

type node[T any] struct {
	value T
	next  *node[T]
}

type LinkedList[T any] struct {
	head *node[T]
	tail *node[T]
	size int
}

func NewLinkedList[T any](vals ...T) *LinkedList[T] {
	l := &LinkedList[T]{}
	for _, v := range vals {
		l.Push(v)
	}
	return l
}

func (l *LinkedList[T]) Push(v T) {
	n := &node[T]{value: v}
	if l.tail == nil {
		l.head = n
	} else {
		l.tail.next = n
	}
	l.tail = n
	l.size++
}

func (l *LinkedList[T]) Peek() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	return l.head.value, true
}

func (l *LinkedList[T]) Pop() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	v := l.head.value
	l.head = l.head.next
	if l.head == nil {
		l.tail = nil
	}
	l.size--
	return v, true
}

// Get returns the value at index i.
func (l *LinkedList[T]) Get(i int) (T, bool) {
	if i < 0 || i >= l.size {
		var zero T
		return zero, false
	}
	n := l.head
	for ; i > 0; i-- {
		n = n.next
	}
	return n.value, true
}

// Find returns the first value for which match returns true.
func (l *LinkedList[T]) Find(match func(T) bool) (T, bool) {
	for n := l.head; n != nil; n = n.next {
		if match(n.value) {
			return n.value, true
		}
	}
	var zero T
	return zero, false
}

// RemoveFirst removes the first element for which match returns true.
func (l *LinkedList[T]) RemoveFirst(match func(T) bool) bool {
	var prev *node[T]
	for n := l.head; n != nil; prev, n = n, n.next {
		if !match(n.value) {
			continue
		}
		if prev == nil {
			l.head = n.next
		} else {
			prev.next = n.next
		}
		if n == l.tail {
			l.tail = prev
		}
		l.size--
		return true
	}
	return false
}

// Reverse reverses the list in place.
func (l *LinkedList[T]) Reverse() {
	var prev *node[T]
	n := l.head
	l.tail = l.head
	for n != nil {
		n.next, prev, n = prev, n, n.next
	}
	l.head = prev
}

func (l *LinkedList[T]) Each(fn func(T)) {
	for n := l.head; n != nil; n = n.next {
		fn(n.value)
	}
}

func (l *LinkedList[T]) ToSlice() []T {
	out := make([]T, 0, l.size)
	l.Each(func(v T) { out = append(out, v) })
	return out
}

func (l *LinkedList[T]) Length() int { return l.size }
