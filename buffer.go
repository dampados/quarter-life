package main

import "sync"

type TripleBuffer struct {
	mu    sync.Mutex
	front *Grid
	back  *Grid
	spare *Grid
	ready bool
}

func NewTripleBuffer(front, back, spare *Grid) *TripleBuffer {
	return &TripleBuffer{front: front, back: back, spare: spare}
}

func (tb *TripleBuffer) ReadSource() *Grid {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	if tb.ready {
		return tb.spare
	}
	return tb.front
}

func (tb *TripleBuffer) Back() *Grid {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return tb.back
}

func (tb *TripleBuffer) Publish() {
	tb.mu.Lock()
	tb.back, tb.spare = tb.spare, tb.back
	tb.ready = true
	tb.mu.Unlock()
}

func (tb *TripleBuffer) Acquire() *Grid {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	if tb.ready {
		tb.front, tb.spare = tb.spare, tb.front
		tb.ready = false
	}
	return tb.front
}
