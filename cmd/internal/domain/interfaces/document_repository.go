package interfaces

import "google-doc/cmd/internal/domain/models"

type DocumentRepository interface {
	Create(doc models.Document) *models.Document
	Update(id int, doc models.Document) error
	Delete(id int) error
	GetByID(id int) *models.Document
}
