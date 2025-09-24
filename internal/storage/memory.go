package storage

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	ID        string
	Title     string
	Password  string
	CreatedAt time.Time
}

type MemoryStorage struct {
	store map[string]Entry // ключ String(id) и значение структура с Title, Password, CreatedAt
	mu    sync.RWMutex
}

/* Проверяем, есть ли уже такой ID
Если есть — возвращаем ошибку
Если нет — добавляешь entry в store
*/

func (m *MemoryStorage) Add(entry Entry) (Entry, error) {
	if m.store == nil {
		m.store = make(map[string]Entry)
	}

	//Генерируем уникальный id если не задан
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}

	//Валидация
	if entry.Title == "" {
		return Entry{}, fmt.Errorf("title cannot be empty")
	}
	if entry.Password == "" {
		return Entry{}, fmt.Errorf("password cannot be empty")
	}

	//Проверка существует или нет
	if _, exists := m.store[entry.ID]; exists {
		return Entry{}, fmt.Errorf("entry with id %s already exists", entry.ID)
	}
	m.store[entry.ID] = entry
	return entry, nil
}

/*Достаём по ключу: entry, ok := m.store[id]
Возвращаем entry и ok
*/

func (s *MemoryStorage) Get(id string) (Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.store[id]
	if !ok {
		return Entry{}, fmt.Errorf("entry not found")
	}

	return entry, nil
}

/*
Создаём слайс
Проходим for _, entry := range m.store — добавляем в слайс
Возвращаем слайс
*/

func (m *MemoryStorage) List() []Entry {
	entries := make([]Entry, 0, len(m.store))
	for _, v := range m.store {
		entries = append(entries, v)
	}
	return entries
}

/*
Delete Удаление
*/
func (m *MemoryStorage) Delete(deleteID string) error {
	if _, exists := m.store[deleteID]; !exists {
		return fmt.Errorf("entry with id %s does not exists", deleteID)
	}
	delete(m.store, deleteID)
	return nil
}

// Update Обновление
func (m *MemoryStorage) Update(entry Entry) error {
	//Валидация
	if entry.Title == "" {
		return fmt.Errorf("title cannot be empty")
	}
	if entry.Password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	if _, exists := m.store[entry.ID]; !exists {
		return fmt.Errorf("entry with id %s does not exists", entry.ID)
	}
	m.store[entry.ID] = entry // Добавляем запись
	return nil
}

func NewMemoryStorage() Storage {
	return &MemoryStorage{
		store: make(map[string]Entry),
	}
}
