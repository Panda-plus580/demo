package main

import "sync"

// Todo 对应 TS 版的 Todo 接口，字段顺序保持一致。
type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// todoStore 是进程内待办仓库，等价于 TS 版的模块级数组。
// HTTP handler 会并发执行，因此所有访问都由 RWMutex 保护。
type todoStore struct {
	mu     sync.RWMutex
	todos  []Todo
	nextID int
}

func newTodoStore() *todoStore {
	return &todoStore{nextID: 1}
}

func (s *todoStore) add(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo := Todo{ID: s.nextID, Title: title}
	s.nextID++
	s.todos = append(s.todos, todo)
	return todo
}

// list 返回快照，避免调用方在序列化时与写入竞争。
func (s *todoStore) list() []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todos := make([]Todo, len(s.todos))
	copy(todos, s.todos)
	return todos
}

func (s *todoStore) complete(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.todos {
		if s.todos[i].ID == id {
			s.todos[i].Done = true
			return s.todos[i], true
		}
	}
	return Todo{}, false
}
