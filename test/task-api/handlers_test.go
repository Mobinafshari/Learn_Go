
package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestConcurrentTaskCreation(t *testing.T) {
	const totalTasks = 100

	store := &TaskStore{
		tasks:  make([]Task, 0, totalTasks),
		NextID: 1,
	}

	var wg sync.WaitGroup
	wg.Add(totalTasks)

	for i := 0; i < totalTasks; i++ {
		go createTaskHttpRequest(t, &wg, store)
	}

	wg.Wait()

	if len(store.tasks) != totalTasks {
		t.Fatalf(
			"expected %d tasks, got %d",
			totalTasks,
			len(store.tasks),
		)
	}

	seenIDs := make(map[int]bool)

	for _, task := range store.tasks {
		if seenIDs[task.ID] {
			t.Errorf(
				"duplicate task ID found: %d",
				task.ID,
			)
		}

		seenIDs[task.ID] = true
	}

	for id := 1; id <= totalTasks; id++ {
		if !seenIDs[id] {
			t.Errorf("missing task ID: %d", id)
		}
	}
}

func createTaskHttpRequest(
	t *testing.T,
	wg *sync.WaitGroup,
	s *TaskStore,
) {
	defer wg.Done()

	body := bytes.NewBufferString(
		`{"title":"buy milk","description":"buy milk bro!"}`,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		body,
	)

	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	s.createTask(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusCreated,
			rr.Code,
		)
	}
}
