package service

import (
	"app/src/model"
	"app/src/utils"
	"app/src/validation"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type NoteService interface {
	GetNotes(c *fiber.Ctx, params *validation.QueryNote, userID uuid.UUID) ([]model.Note, int64, error)
	GetNoteByID(c *fiber.Ctx, id string, userID uuid.UUID) (*model.Note, error)
	CreateNote(c *fiber.Ctx, req *validation.CreateNote, userID uuid.UUID) (*model.Note, error)
	UpdateNote(c *fiber.Ctx, req *validation.UpdateNote, id string, userID uuid.UUID) (*model.Note, error)
	DeleteNote(c *fiber.Ctx, id string, userID uuid.UUID) error
	UploadNoteImage(c *fiber.Ctx, id string, userID uuid.UUID, file *multipart.FileHeader) (*model.Note, error)
}

type noteService struct {
	Log      *logrus.Logger
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewNoteService(db *gorm.DB, validate *validator.Validate) NoteService {
	return &noteService{
		Log:      utils.Log,
		DB:       db,
		Validate: validate,
	}
}

func (s *noteService) GetNotes(c *fiber.Ctx, params *validation.QueryNote, userID uuid.UUID) ([]model.Note, int64, error) {
	var notes []model.Note
	var totalResults int64

	if err := s.Validate.Struct(params); err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	query := s.DB.WithContext(c.Context()).Where("owner_id = ?", userID).Order("created_at desc")

	// Apply search filter if provided
	if params.Q != nil && *params.Q != "" {
		searchTerm := "%" + strings.ToLower(*params.Q) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(body) LIKE ?", searchTerm, searchTerm)
	}

	// Count total results
	if err := query.Model(&model.Note{}).Count(&totalResults).Error; err != nil {
		s.Log.Errorf("Error counting notes: %v", err)
		return nil, 0, err
	}

	// Get paginated results
	if err := query.Offset(offset).Limit(params.Limit).Find(&notes).Error; err != nil {
		s.Log.Errorf("Error fetching notes: %v", err)
		return nil, 0, err
	}

	return notes, totalResults, nil
}

func (s *noteService) GetNoteByID(c *fiber.Ctx, id string, userID uuid.UUID) (*model.Note, error) {
	noteID, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid note ID format")
	}

	var note model.Note
	if err := s.DB.WithContext(c.Context()).Where("id = ? AND owner_id = ?", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("note not found")
		}
		s.Log.Errorf("Error fetching note: %v", err)
		return nil, err
	}

	return &note, nil
}

func (s *noteService) CreateNote(c *fiber.Ctx, req *validation.CreateNote, userID uuid.UUID) (*model.Note, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, err
	}

	note := model.Note{
		Title:   req.Title,
		Body:    req.Body,
		OwnerID: userID,
	}

	if err := s.DB.WithContext(c.Context()).Create(&note).Error; err != nil {
		s.Log.Errorf("Error creating note: %v", err)
		return nil, err
	}

	return &note, nil
}

func (s *noteService) UpdateNote(c *fiber.Ctx, req *validation.UpdateNote, id string, userID uuid.UUID) (*model.Note, error) {
	if err := s.Validate.Struct(req); err != nil {
		return nil, err
	}

	noteID, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid note ID format")
	}

	// First, check if the note exists and belongs to the user
	var note model.Note
	if err := s.DB.WithContext(c.Context()).Where("id = ? AND owner_id = ?", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("note not found")
		}
		s.Log.Errorf("Error fetching note: %v", err)
		return nil, err
	}

	// Update only provided fields
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Body != nil {
		updates["body"] = *req.Body
	}
	if req.ImageURL != nil {
		updates["image_url"] = req.ImageURL
	}

	if len(updates) > 0 {
		if err := s.DB.WithContext(c.Context()).Model(&note).Updates(updates).Error; err != nil {
			s.Log.Errorf("Error updating note: %v", err)
			return nil, err
		}
	}

	// Fetch updated note
	if err := s.DB.WithContext(c.Context()).Where("id = ?", noteID).First(&note).Error; err != nil {
		s.Log.Errorf("Error fetching updated note: %v", err)
		return nil, err
	}

	return &note, nil
}

func (s *noteService) DeleteNote(c *fiber.Ctx, id string, userID uuid.UUID) error {
	noteID, err := uuid.Parse(id)
	if err != nil {
		return errors.New("invalid note ID format")
	}

	// Check if note exists and belongs to user before deleting
	var note model.Note
	if err := s.DB.WithContext(c.Context()).Where("id = ? AND owner_id = ?", noteID, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("note not found")
		}
		s.Log.Errorf("Error fetching note for deletion: %v", err)
		return err
	}

	// Delete associated image file if exists
	if note.ImageURL != nil && *note.ImageURL != "" {
		filename := filepath.Base(*note.ImageURL)
		filePath := filepath.Join("uploads", filename)
		s.deleteImageFileWithRetry(filePath)
	}

	// Soft delete the note
	if err := s.DB.WithContext(c.Context()).Delete(&note).Error; err != nil {
		s.Log.Errorf("Error deleting note: %v", err)
		return err
	}

	return nil
}

func (s *noteService) UploadNoteImage(c *fiber.Ctx, id string, userID uuid.UUID, file *multipart.FileHeader) (*model.Note, error) {
	// Validate file size (5MB max)
	const maxSize = 5 * 1024 * 1024 // 5MB
	if file.Size > maxSize {
		return nil, errors.New("file too large")
	}

	// Validate file type
	contentType := file.Header.Get("Content-Type")
	allowedTypes := []string{"image/jpeg", "image/png", "image/webp"}
	isValidType := false
	for _, allowedType := range allowedTypes {
		if contentType == allowedType {
			isValidType = true
			break
		}
	}
	if !isValidType {
		return nil, errors.New("invalid file type")
	}

	// Check if note exists and belongs to user
	var note model.Note
	if err := s.DB.WithContext(c.Context()).Where("id = ? AND owner_id = ?", id, userID).First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("note not found")
		}
		s.Log.Errorf("Error fetching note: %v", err)
		return nil, err
	}

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		// Determine extension from content type
		switch contentType {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/webp":
			ext = ".webp"
		default:
			ext = ".jpg"
		}
	}
	
	filename := fmt.Sprintf("%s_%s%s", note.ID.String(), uuid.New().String(), ext)
	filePath := filepath.Join("uploads", filename)

	// Create uploads directory if it doesn't exist
	if err := os.MkdirAll("uploads", 0755); err != nil {
		s.Log.Errorf("Error creating uploads directory: %v", err)
		return nil, errors.New("failed to create upload directory")
	}

	// Save the file
	if err := c.SaveFile(file, filePath); err != nil {
		s.Log.Errorf("Error saving file: %v", err)
		return nil, errors.New("failed to save file")
	}

	// Remove old image if exists
	if note.ImageURL != nil && *note.ImageURL != "" {
		oldFilename := filepath.Base(*note.ImageURL)
		oldFilePath := filepath.Join("uploads", oldFilename)
		s.deleteImageFileWithRetry(oldFilePath)
	}

	// Update note with new image URL
	imageURL := fmt.Sprintf("/uploads/%s", filename)
	note.ImageURL = &imageURL
	
	if err := s.DB.WithContext(c.Context()).Save(&note).Error; err != nil {
		s.Log.Errorf("Error updating note with image URL: %v", err)
		// Clean up uploaded file on database error
		s.deleteImageFileWithRetry(filePath)
		return nil, errors.New("failed to update note")
	}

	return &note, nil
}

// deleteImageFileWithRetry attempts to delete an image file with retry logic
// to handle Windows file locking issues
func (s *noteService) deleteImageFileWithRetry(filePath string) {
	maxRetries := 3
	retryDelay := 100 * time.Millisecond

	for i := 0; i < maxRetries; i++ {
		err := os.Remove(filePath)
		if err == nil {
			s.Log.Infof("Successfully deleted image file: %s", filePath)
			return
		}

		// Check if file doesn't exist (already deleted or never existed)
		if os.IsNotExist(err) {
			s.Log.Debugf("Image file already deleted or doesn't exist: %s", filePath)
			return
		}

		// Log the attempt and retry if not the last attempt
		if i < maxRetries-1 {
			s.Log.Warnf("Attempt %d failed to delete image file %s: %v. Retrying in %v...", 
				i+1, filePath, err, retryDelay)
			time.Sleep(retryDelay)
			retryDelay *= 2 // Exponential backoff
		} else {
			// Final attempt failed, log error but don't fail the entire operation
			s.Log.Errorf("Failed to delete image file %s after %d attempts: %v. File may need manual cleanup.", 
				filePath, maxRetries, err)
		}
	}
}
