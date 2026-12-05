package queue

type node[T any] struct {
	data T
	next *node[T]
}

type queue[T any] struct {
	head, tail *node[T]
	length     int
}

func New[T any]() queue[T] {
	return queue[T]{head: nil, tail: nil, length: 0}
}

func (q *queue[T]) Push(data T) {
	node := &node[T]{data: data, next: nil}
	if q.Len() == 0 {
		q.head = node
		q.tail = node
		q.length++
		return
	}
	q.tail.next = node
	q.tail = node
	q.length++
}

func (q *queue[T]) Peek() T {
	var data T
	if q.head != nil {
		data = q.head.data
	}
	return data
}

func (q *queue[T]) Pop() T {
	var data T
	if q.head == nil {
		return data
	}
	data = q.head.data
	q.head = q.head.next
	q.length--
	return data
}

func (q queue[T]) Len() int {
	return q.length
}

func (q queue[T]) ToList() []T {
	current := q.head
	list := []T{}
	for current != nil {
		list = append(list, current.data)
		current = current.next
	}
	return list
}
