// SPDX-License-Identifier: GPL-2.0-or-later

// Translated from Graph::Easy 0.76, Layout/Scout.pm: Graph::Easy::Heap
// (add, extract_top, elements).

package gridlayout

// heap is a priority queue of values by an int key, smallest first.
// Graph::Easy::Heap is a sorted list that inserts a new element after the
// ones with an equal key, so equal keys come out in insertion order; here a
// binary heap keyed by (key, insertion count) gives the same order
// explicitly (ALGORITHM.md §12, item 13).
type heap[T any] struct {
	items []heapItem[T]
	added uint64
}

type heapItem[T any] struct {
	key   int
	seq   uint64
	value T
}

func (h *heap[T]) less(i, j int) bool {
	a, b := h.items[i], h.items[j]
	if a.key != b.key {
		return a.key < b.key
	}
	return a.seq < b.seq
}

func (h *heap[T]) swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }

// add puts value on the heap with key.
func (h *heap[T]) add(key int, value T) {
	h.items = append(h.items, heapItem[T]{key: key, seq: h.added, value: value})
	h.added++
	for i := len(h.items) - 1; i > 0; {
		parent := (i - 1) / 2
		if !h.less(i, parent) {
			break
		}
		h.swap(i, parent)
		i = parent
	}
}

// extractTop removes and returns the value with the smallest key, the
// earliest added among equal keys; ok is false when the heap is empty.
func (h *heap[T]) extractTop() (key int, value T, ok bool) {
	if len(h.items) == 0 {
		return 0, value, false
	}
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	for i := 0; ; {
		l, r, small := 2*i+1, 2*i+2, i
		if l < len(h.items) && h.less(l, small) {
			small = l
		}
		if r < len(h.items) && h.less(r, small) {
			small = r
		}
		if small == i {
			break
		}
		h.swap(i, small)
		i = small
	}
	return top.key, top.value, true
}

// elements is the number of values on the heap.
func (h *heap[T]) elements() int { return len(h.items) }
