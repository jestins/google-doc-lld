package memory

import (
	"google-doc/cmd/internal/domain/models"
	"sync"
)

type PermissionRepository struct {
	permissions []models.Permission
	mutex       sync.RWMutex
}

func NewPermissionRepository() *PermissionRepository {
	return &PermissionRepository{
		permissions: make([]models.Permission, 0),
	}
}

func (repo *PermissionRepository) GetPermissionRepository(perm models.Permission) error {
	repo.mutex.Lock()
	defer repo.mutex.Unlock()
	for _, permission := range repo.permissions {
		if perm.DocumentID == permission.DocumentID {
			repo.permissions = append(repo.permissions, permission)
			return nil
		}
	}
	repo.permissions = append(repo.permissions, perm)
	return nil
}

func (repo *PermissionRepository) Revoke(documentID, UserId int) error {
	repo.mutex.Lock()
	defer repo.mutex.Unlock()
	for _, permission := range repo.permissions {
		if perm.DocumentID == permission.DocumentID {
			repo.permissions = delete(repo.permissions, permission)
			return nil
		}
	}
	repo.permissions = append(repo.permissions, perm)
	return nil
}

func (repo *PermissionRepository) GetDocumentPermissions(documentID int) []models.Permission {
	repo.mutex.RLock()
	defer repo.mutex.RUnlock()
	var permissions []models.Permission
	for _, perm := range repo.permissions {
		if perm.DocumentID == documentID {
			permissions = append(permissions, perm)
		}
	}
	return permissions
}

func (repo *PermissionRepository) GetUserPermissions(documentID, userId int) *models.Permission {
	repo.mutex.RLock()
	defer repo.mutex.RUnlock()
	for _, perm := range repo.permissions {
		if perm.DocumentID == documentID && perm.UserID == userId {
			return &perm
		}
	}
	return nil
}
