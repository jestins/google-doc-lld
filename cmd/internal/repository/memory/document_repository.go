package memory

import (
	"errors"
	"google-doc/cmd/internal/domain/models"
	"sync"
	"time"
)

type documentRepository struct {
	documents map[int]*models.Document
	nextId    int
	mutex     *sync.RWMutex
}

func newDocumentRepository() *documentRepository {
	return &documentRepository{
		documents: make(map[int]*models.Document),
		nextId:    1,
	}
}

func (repo *documentRepository) Create(document *models.Document) *models.Document {
	repo.mutex.Lock()
	defer repo.mutex.Unlock()
	document.ID = repo.nextId
	repo.nextId++
	document.CreatedAt = time.Now()
	document.UpdatedAt = time.Now()
	document.Version = 1
	repo.documents[document.ID] = document
	return doc
}

func (repo *documentRepository) Get(id int) *models.Document {
	repo.mutex.RLock()
	defer repo.mutex.RUnlock()
	return repo.documents[id]
}

func (repo *documentRepository) Update(doc *models.Document) error {
	repo.mutex.Lock()
	defer repo.mutex.Unlock()
	if _, exists = repo.documents[doc.ID]; !exists {
		return errors.New("document not found")
	}
	doc.UpdatedAt = time.Now()
	doc.Version++
	repo.documents[doc.ID] = doc
	return nil
}

func (repo *documentRepository) Delete(id int) error {
	repo.mutex.Lock()
	defer repo.mutex.Unlock()
	if _, exists = repo.documents[doc.ID]; !exists {
		return errors.New("document not found")
	}
	delet()
}
