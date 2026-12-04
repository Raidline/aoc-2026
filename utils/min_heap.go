package utils

type MinHeap struct {
	items []string
}

func NewMinHeap(strs []string) *MinHeap {
	h := &MinHeap{items: append([]string(nil), strs...)}
	for i := parent(len(h.items) - 1); i >= 0 && len(h.items) > 1; i-- {
		h.down(i)
	}
	return h
}

func (h *MinHeap) Push(s string) {
	h.items = append(h.items, s)
	h.up(len(h.items) - 1)
}

func (h *MinHeap) Peek() (string, bool) {
	if len(h.items) == 0 {
		return "", false
	}
	return h.items[0], true
}

func (h *MinHeap) Pop() (string, bool) {
	if len(h.items) == 0 {
		return "", false
	}
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	if last > 0 {
		h.down(0)
	}
	return top, true
}

func (h *MinHeap) Length() int { return len(h.items) }

func (h *MinHeap) down(idx int) {
	for {
		smallest := idx
		l, r := left(idx), right(idx)
		if l < len(h.items) && len(h.items[l]) < len(h.items[smallest]) {
			smallest = l
		}
		if r < len(h.items) && len(h.items[r]) < len(h.items[smallest]) {
			smallest = r
		}
		if smallest == idx {
			return
		}
		h.items[idx], h.items[smallest] = h.items[smallest], h.items[idx]
		idx = smallest
	}
}

func (h *MinHeap) up(idx int) {
	for idx > 0 {
		p := parent(idx)
		if len(h.items[p]) <= len(h.items[idx]) {
			return
		}
		h.items[p], h.items[idx] = h.items[idx], h.items[p]
		idx = p
	}
}
