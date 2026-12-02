package utils

import "sort"

type entry struct {
	value int
	count int
	pos   int
}

type TopKHeap struct {
	k       int
	items   []*entry
	entries map[int]*entry
}

func NewTopKHeap(k int) *TopKHeap {
	return &TopKHeap{
		k:       k,
		items:   make([]*entry, 0, k),
		entries: make(map[int]*entry),
	}
}

func (h *TopKHeap) Insert(value int) {
	e, ok := h.entries[value]
	if !ok {
		e = &entry{value: value, pos: -1}
		h.entries[value] = e
	}
	e.count++

	switch {
	case e.pos >= 0:
		h.heapifyDown(e.pos)
	case len(h.items) < h.k:
		e.pos = len(h.items)
		h.items = append(h.items, e)
		h.heapifyUp(e.pos)
	case e.count > h.items[0].count:
		h.items[0].pos = -1
		h.items[0] = e
		e.pos = 0
		h.heapifyDown(0)
	}
}

func (h *TopKHeap) BottomK() []int {
	all := make([]*entry, 0, len(h.entries))
	for _, e := range h.entries {
		all = append(all, e)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].count != all[j].count {
			return all[i].count < all[j].count
		}
		return all[i].value < all[j].value
	})

	n := min(h.k, len(all))
	out := make([]int, n)
	for i := range n {
		out[i] = all[i].value
	}
	return out
}

func (h *TopKHeap) TopK() []int {
	out := make([]int, len(h.items))
	for i, e := range h.items {
		out[i] = e.value
	}
	return out
}

func (h *TopKHeap) Length() int {
	return len(h.items)
}

func (h *TopKHeap) swap(a, b int) {
	h.items[a], h.items[b] = h.items[b], h.items[a]
	h.items[a].pos = a
	h.items[b].pos = b
}

func (h *TopKHeap) heapifyDown(idx int) {
	for {
		smallest := idx
		l, r := left(idx), right(idx)

		if l < len(h.items) && h.items[l].count < h.items[smallest].count {
			smallest = l
		}
		if r < len(h.items) && h.items[r].count < h.items[smallest].count {
			smallest = r
		}
		if smallest == idx {
			return
		}

		h.swap(idx, smallest)
		idx = smallest
	}
}

func (h *TopKHeap) heapifyUp(idx int) {
	for idx > 0 {
		p := parent(idx)
		if h.items[p].count <= h.items[idx].count {
			return
		}

		h.swap(p, idx)
		idx = p
	}
}

func left(idx int) int   { return 2*idx + 1 }
func right(idx int) int  { return 2*idx + 2 }
func parent(idx int) int { return (idx - 1) / 2 }
