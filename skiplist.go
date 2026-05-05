package skiplist

import (
	"cmp"
	"math/rand"
)

const P = 0.25

type SkiplistNode[K cmp.Ordered, V any] struct {
	key     K
	value   V
	forward []*SkiplistNode[K, V]
}

type Skiplist[K cmp.Ordered, V any] struct {
	head     *SkiplistNode[K, V]
	level    int
	maxLevel int
}

func NewSkiplist[K cmp.Ordered, V any](maxLevel uint) *Skiplist[K, V] {
	return &Skiplist[K, V]{
		head: &SkiplistNode[K, V]{
			forward: make([]*SkiplistNode[K, V], maxLevel),
		},
		level:    1,
		maxLevel: int(maxLevel),
	}
}

func (sl *Skiplist[K, V]) Insert(key K, value V) {
	update := make([]*SkiplistNode[K, V], sl.maxLevel)
	curr := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < key {
			curr = curr.forward[i]
		}
		update[i] = curr
	}

	lvl := sl.randomLevel()
	if lvl > sl.level {
		for i := sl.level; i < lvl; i++ {
			update[i] = sl.head
		}
		sl.level = lvl
	}

	curr = curr.forward[0]
	if curr != nil && curr.key == key {
		curr.value = value
		return
	}

	newNode := &SkiplistNode[K, V]{
		key:     key,
		value:   value,
		forward: make([]*SkiplistNode[K, V], lvl),
	}

	for i := range lvl {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}

}

func (sl *Skiplist[K, V]) Search(key K) (V, bool) {
	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < key {
			curr = curr.forward[i]
		}
	}

	var zero V
	curr = curr.forward[0]
	if curr == nil || curr.key != key {
		return zero, false
	}

	return curr.value, true
}

func (sl *Skiplist[K, V]) Delete(key K) bool {
	update := make([]*SkiplistNode[K, V], sl.maxLevel)
	curr := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < key {
			curr = curr.forward[i]
		}
		update[i] = curr
	}

	curr = curr.forward[0]
	if curr == nil || curr.key != key {
		return false
	}

	for i := range sl.level {
		if update[i].forward[i] != curr {
			break
		}
		update[i].forward[i] = curr.forward[i]
	}

	for sl.level > 1 && sl.head.forward[sl.level-1] == nil {
		sl.level--
	}
	return true
}

func (sl *Skiplist[K, V]) randomLevel() int {
	lvl := 1
	for rand.Float64() < P && lvl < sl.maxLevel {
		lvl++
	}

	return lvl
}
