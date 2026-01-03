package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Morgrace/notepad-backend-with-golang/internal/database"
	"github.com/Morgrace/notepad-backend-with-golang/internal/middleware"
	"github.com/Morgrace/notepad-backend-with-golang/internal/models"
	"github.com/Morgrace/notepad-backend-with-golang/internal/utils"
	"github.com/go-chi/chi/v5"
)

type CreateNoteRequest struct {
	Title   string `json:"title" validate:"required,min=1,max=200"`
	Content string `json:"content" validate:"required,min=1"`
}

type UpdateNoteRequest struct {
	Title   string `json:"title" validate:"omitempty,min=1,max=200"`
	Content string `json:"content" validate:"omitempty,min=1"`
}

type NoteResponse struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateNote handles POST /api/v1/notes
func CreateNote(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		utils.Error(w, http.StatusUnauthorized, "User not authenticated")
		return
	}
	var req CreateNoteRequest

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invlaid request body")
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Create note
	note := models.Note{
		UserID:  user.UserID,
		Title:   req.Title,
		Content: req.Content,
	}

	if err := database.DB.Create(&note).Error; err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to create note")
		return
	}

	// Send response
	utils.Success(w, http.StatusCreated, "Note created successfully ", NoteResponse{
		ID:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: note.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// GetNotes handles GET /api/v1//notes (with pagination)
func GetNotes(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user := middleware.GetUserFromContext(r)
	if user == nil {
		utils.Error(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get pagination parameters (defaults: page=1, limit=10)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Get notes for user
	var notes []models.Note
	var total int64

	// Count total notes
	database.DB.Model(&models.Note{}).Where("user_id = ?", user.UserID).Count(&total)

	// Get paginated notes (ordered by most recent first)
	if err := database.DB.
		Where("user_id = ?", user.UserID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notes).Error; err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to fetch notes")
		return
	}

	// Convert to response format
	noteResponses := make([]NoteResponse, len(notes))
	for i, note := range notes {
		noteResponses[i] = NoteResponse{
			ID:        note.ID,
			Title:     note.Title,
			Content:   note.Content,
			CreatedAt: note.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: note.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	// Send response with pagination metadata
	utils.Success(w, http.StatusOK, "Notes retrieved successfully", map[string]interface{}{
		"notes": noteResponses,
		"pagination": map[string]interface{}{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// GetNote handles GET /api/notes/:id
func GetNote(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user := middleware.GetUserFromContext(r)
	if user == nil {
		utils.Error(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get note ID from URL
	noteID := chi.URLParam(r, "id")
	if noteID == "" {
		utils.Error(w, http.StatusBadRequest, "Note ID is required")
		return
	}

	// Find note
	var note models.Note
	if err := database.DB.
		Where("id = ? AND user_id = ?", noteID, user.UserID).
		First(&note).Error; err != nil {
		utils.Error(w, http.StatusNotFound, "Note not found")
		return
	}

	// Send response
	utils.Success(w, http.StatusOK, "Note retrieved successfully", NoteResponse{
		ID:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: note.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// UpdateNote handles PUT /api/notes/:id
func UpdateNote(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user := middleware.GetUserFromContext(r)
	if user == nil {
		utils.Error(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get note ID
	noteID := chi.URLParam(r, "id")
	if noteID == "" {
		utils.Error(w, http.StatusBadRequest, "Note ID is required")
		return
	}

	var req UpdateNoteRequest

	// Parse request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Find note (with ownership check)
	var note models.Note
	if err := database.DB.
		Where("id = ? AND user_id = ?", noteID, user.UserID).
		First(&note).Error; err != nil {
		utils.Error(w, http.StatusNotFound, "Note not found")
		return
	}

	// Update fields (only if provided)
	if req.Title != "" {
		note.Title = req.Title
	}
	if req.Content != "" {
		note.Content = req.Content
	}

	// Save changes
	if err := database.DB.Save(&note).Error; err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to update note")
		return
	}

	// Send response
	utils.Success(w, http.StatusOK, "Note updated successfully", NoteResponse{
		ID:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: note.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// DeleteNote handles DELETE /api/notes/:id
func DeleteNote(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user := middleware.GetUserFromContext(r)
	if user == nil {
		utils.Error(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get note ID
	noteID := chi.URLParam(r, "id")
	if noteID == "" {
		utils.Error(w, http.StatusBadRequest, "Note ID is required")
		return
	}

	// Find note (with ownership check)
	var note models.Note
	if err := database.DB.
		Where("id = ? AND user_id = ?", noteID, user.UserID).
		First(&note).Error; err != nil {
		utils.Error(w, http.StatusNotFound, "Note not found")
		return
	}

	// Delete note (soft delete by default with GORM)
	if err := database.DB.Delete(&note).Error; err != nil {
		utils.Error(w, http.StatusInternalServerError, "Failed to delete note")
		return
	}

	// Send response
	utils.Success(w, http.StatusOK, "Note deleted successfully", nil)
}
