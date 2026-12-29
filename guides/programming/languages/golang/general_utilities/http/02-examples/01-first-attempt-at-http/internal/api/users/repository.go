package users

// repository files is for data manipulation (usually database)

import (
	"context"
	"errors"
	"sync"
)

var ErrNotFound = errors.New("user not found")

// every request runs in its own goroutine, so the map MUST be guarded
type Repository struct {
	mu     sync.RWMutex
	users  map[int]User
	nextID int
}

func NewRepository() *Repository {
	return &Repository{
		users: make(map[int]User),
	}
}

// Create assigns the ID: like a database, the repository owns it
func (r *Repository) Create(_ context.Context, user User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	user.ID = r.nextID
	r.users[user.ID] = user

	return user, nil
}

func (r *Repository) Get(_ context.Context, id int) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return User{}, ErrNotFound
	}

	return user, nil
}
