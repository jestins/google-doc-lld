package interfaces

import "google-doc/cmd/internal/domain/models"

type PermissionRepository interface {
	Grant(perm *models.Permission) error
	Revoke(perm *models.Permission) error
	GetDocumentPermissions(documentID int) []models.Permission
	GetUserPermissions(documentID, userID int) *models.Permission
}
