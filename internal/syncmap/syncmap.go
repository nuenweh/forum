package syncmap

import (
	"iter"
	"sync"
)

// I don't want to use go's built-in sync.Map because it uses dynamic typing via the any type (aka interface{})
// You must never copy a struct of this type, or you will get data races. Always use the New() constructor
// The data type is public only because you would most likely store it in a different data structure, in which case you must always store a pointer to it, or you will still get data races.
type SyncMap[K comparable, V any] struct {
	mu    sync.RWMutex
	table map[K]V
	keys  []K
}

func New[K comparable, V any](size int) *SyncMap[K, V] {
	size = max(size, 1)
	return &SyncMap[K, V]{
		table: make(map[K]V, size),
		keys:  make([]K, 0, size),
	}
}

func (a *SyncMap[K, V]) Insert(key K, data V) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.table[key]; !ok {
		a.keys = append(a.keys, key)
	}
	a.table[key] = data
}

func (a *SyncMap[K, V]) Delete(key K) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.table, key)
	for i, k := range a.keys {
		if k == key {
			a.keys = append(a.keys[:i], a.keys[i+1:]...)
			break
		}
	}
}

func (a *SyncMap[K, V]) Read(key K) (data V, exists bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	data, exists = a.table[key]
	return
}

func (a *SyncMap[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		a.mu.RLock()
		cp := make([]K, len(a.keys))
		copy(cp, a.keys)
		a.mu.RUnlock()
		for _, k := range cp {
			if !yield(k) {
				return
			}
		}
	}
}

func (a *SyncMap[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		a.mu.RLock()
		cp := make([]K, len(a.keys))
		copy(cp, a.keys)
		a.mu.RUnlock()
		for _, k := range cp {
			if !yield(a.table[k]) {
				return
			}
		}
	}
}

func (a *SyncMap[K, V]) Entries() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		a.mu.RLock()
		cp := make([]K, len(a.keys))
		copy(cp, a.keys)
		a.mu.RUnlock()
		for _, k := range cp {
			v := a.table[k]
			if !yield(k, v) {
				return
			}
		}
	}
}
