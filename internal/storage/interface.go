package storage

type Storage interface {
	Add(Entry) (Entry, error)     //Добавляет новую запись
	Get(id string) (Entry, error) // Возвращает запись по id
	List() []Entry                // Возвращает список всех записей
	Delete(id string) error       // Удаляет по id
	Update(entry Entry) error     // Обновляет существующую запись по id
}
