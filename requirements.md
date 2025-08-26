Functional Requirements

1) Creating a document
2) Updating a document
3) Commenting in a document
4) Sharing with collaborators
5) Grant access to document
6) User management

Extra Featuress
Collaborative editing of docs


Non Functional Requirements


Basic Modules needed

User Management
Document Management
Permission System
Real time Colloboration

-------

API endpoints

POSt /api/users
GET /api/users/{id}
DELETE /api/users/{id}
POST /api/documents
GET /api/documents/{id}
PATCH /api/documents/{id}
POST /api/documents/{id}/share
POST /api/documents/{id}/comment
PATCH /api/documents/{id}/comment/{id}
GET /api/documents/{id}/comment
DELETE /api/documents/{id}/comment

WebSocket /api/documents/{id}/coloborate