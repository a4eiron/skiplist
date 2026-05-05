package skiplist

import (
	"cmp"
)

type Iterator[K cmp.Ordered, V any] struct {
	curr *SkiplistNode[K, V]
}

func (sl *Skiplist[K, V]) Iterator() *Iterator[K, V] {
	return &Iterator[K, V]{
		curr: sl.head.forward[0],
	}
}

func (iter *Iterator[K, V]) Next() {
	if iter.curr != nil {
		iter.curr = iter.curr.forward[0]
	}
}

func (iter *Iterator[K, V]) Valid() bool {
	return iter.curr != nil
}

func (iter *Iterator[K, V]) Key() K {
	if iter.curr != nil {
		return iter.curr.key
	}
	var zero K
	return zero
}

func (iter *Iterator[K, V]) Value() V {
	if iter.curr != nil {
		return iter.curr.value
	}
	var zero V
	return zero
}
