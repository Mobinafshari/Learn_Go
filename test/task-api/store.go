package main

import "sync"

type TaskStore struct {
	mu     sync.RWMutex
	tasks  []Task
	NextID int
}
