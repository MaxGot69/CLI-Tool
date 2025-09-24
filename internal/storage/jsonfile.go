//  Package storage provides an interface and implementations for data storage. сохранение в json файл

package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"mycli/internal/crypto"
	"os"

	"github.com/google/uuid"
)

type JSONFile struct {
	path    string //путь до файла
	entries []Entry
	key     []byte // ключ шифрования
}

func NewJSONFile(path string, key []byte) (*JSONFile, error) {
	js := &JSONFile{
		path:    path,
		key:     key,
		entries: []Entry{},
	}
	//Пробуем загрузить файл
	if err := js.load(); err != nil {
		//если файла нет
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return js, nil
}

/*
Add(Entry) (Entry, error)
	Get(id string) (Entry, error)
	List() []Entry
	Delete(id string) error
	Update(entry Entry) error
Теперь реализовать все методы интерфейса
*/

/*
Генерирует id если нет
Доб в слайс
Сохраняет файл
*/

func (js *JSONFile) Add(entry Entry) (Entry, error) {
	// Подгружаем текущие записи перед добавлением
	if err := js.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Entry{}, fmt.Errorf("failed to load before add: %w", err)
	}

	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	// шифруем перед сохранением
	encryptedPassword, err := crypto.Encrypt(entry.Password, js.key)
	if err != nil {
		return Entry{}, fmt.Errorf("enctryption failed: %w", err)
	}
	entry.Password = encryptedPassword

	// Сохр
	js.entries = append(js.entries, entry)
	if err := js.save(); err != nil {
		return Entry{}, fmt.Errorf("failed to save after add: %w", err)
	}
	return entry, nil
}

/*
Get
Проходит по js.entries ищет совпадения
Возвращает запись если находит
если нет то error
*/
func (js *JSONFile) Get(id string) (Entry, error) {
	for _, entry := range js.entries {
		if entry.ID == id {

			// расшифровываем перед возвратом
			decryptedPassword, err := crypto.Decrypt(entry.Password, js.key)
			if err != nil {
				return Entry{}, fmt.Errorf("decryption error: %w", err)
			}
			entry.Password = decryptedPassword

			return entry, nil
		}
	}
	return Entry{}, fmt.Errorf("entry with id %s not found", id)
}

// List returns all  просто возвращает
func (js *JSONFile) List() []Entry {
	var decrypted []Entry
	for _, e := range js.entries {
		decryptedPassword, err := crypto.Decrypt(e.Password, js.key)
		if err != nil {
			// Если не удалось расшифровать, просто пропускаем эту запись
			continue
		}
		e.Password = decryptedPassword
		decrypted = append(decrypted, e)
	}
	return decrypted
}

/*
	Delete ищет по айди

удаляет по js.entries
сохран файл
*/
func (js *JSONFile) Delete(id string) error {
	for i, e := range js.entries {
		if e.ID == id {
			js.entries = append(js.entries[:i], js.entries[i+1:]...)
			return js.save()
		}
	}
	return fmt.Errorf("entry with id %s not found", id)
}

/*
Update Ищет по айди
Заменяет на новый
сохраняет
*/
func (js *JSONFile) Update(entry Entry) error {
	for i, e := range js.entries {
		if e.ID == entry.ID {

			// шифруем перед сохранением
			encryptedPassword, err := crypto.Encrypt(entry.Password, js.key)
			if err != nil {
				return fmt.Errorf("encryption error: %w", err)
			}
			entry.Password = encryptedPassword

			js.entries[i] = entry
			return js.save()
		}
	}
	return fmt.Errorf("entry with id %s not found", entry.ID)
}

/*
save и load
*/

func (js *JSONFile) load() error {
	file, err := os.Open(js.path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "close error: %v\n", cerr)
		}
	}()
	return json.NewDecoder(file).Decode(&js.entries)
}

func (js *JSONFile) save() error {
	file, err := os.Create(js.path)
	if err != nil {
		return err
	}

	defer func() {
		if cerr := file.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "close error: %v\n", cerr)
		}
	}()

	return json.NewEncoder(file).Encode(js.entries)
}
