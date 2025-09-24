package storage

import (
	"testing"
)

// ===== TestAdd =====
func TestAdd(t *testing.T) {
	store := NewMemoryStorage()

	tests := []struct {
		name     string
		title    string
		password string
		wantErr  bool
	}{
		{"valid input", "Gmail", "qwerty123", false},
		{"empty title", "", "123", true},
		{"empty password", "VK", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := store.Add(Entry{
				Title:    tt.title,
				Password: tt.password,
			})
			if (err != nil) != tt.wantErr {
				t.Errorf("Expected error: want %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// ===== TestGet =====
func TestGet(t *testing.T) {
	store := NewMemoryStorage()

	entry, _ := store.Add(Entry{Title: "Telegram", Password: "123456"})

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"existing ID", entry.ID, false},
		{"non-existing ID", "fake-id", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := store.Get(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("Expected error: want %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// ===== TestDelete =====
func TestDelete(t *testing.T) {
	store := NewMemoryStorage()

	entry, _ := store.Add(Entry{Title: "Instagram", Password: "instapass"})

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"valid delete", entry.ID, false},
		{"delete non-existent", "nope-id", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.Delete(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("Expected error: want %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// ===== TestUpdate =====
func TestUpdate(t *testing.T) {
	store := NewMemoryStorage()

	entry, _ := store.Add(Entry{Title: "OldTitle", Password: "oldpass"})

	tests := []struct {
		name    string
		entry   Entry
		wantErr bool
	}{
		{
			name:    "valid update",
			entry:   Entry{ID: entry.ID, Title: "NewTitle", Password: "newpass"},
			wantErr: false,
		},
		{
			name:    "non-existent ID",
			entry:   Entry{ID: "bad-id", Title: "Test", Password: "Test"},
			wantErr: true,
		},
		{
			name:    "empty title",
			entry:   Entry{ID: entry.ID, Title: "", Password: "pass"},
			wantErr: true,
		},
		{
			name:    "empty password",
			entry:   Entry{ID: entry.ID, Title: "Title", Password: ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.Update(tt.entry)
			if (err != nil) != tt.wantErr {
				t.Errorf("Expected error: want %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// ===== TestList =====
func TestList(t *testing.T) {
	store := NewMemoryStorage()

	_, _ = store.Add(Entry{Title: "Google", Password: "123"})
	_, _ = store.Add(Entry{Title: "Facebook", Password: "456"})

	entries := store.List()

	if len(entries) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(entries))
	}
}
