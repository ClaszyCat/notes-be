package controller

import (
	"app/src/model"
	"app/src/response"
	"app/src/service"
	"app/src/validation"
	"math"

	"github.com/gofiber/fiber/v2"
)

type NoteController struct {
	NoteService service.NoteService
}

func NewNoteController(noteService service.NoteService) *NoteController {
	return &NoteController{
		NoteService: noteService,
	}
}

// @Tags         Notes
// @Summary      Get all notes for the authenticated user
// @Description  Get paginated list of notes with optional search
// @Security     BearerAuth
// @Produce      json
// @Param        page      query     int     false   "Page number"  default(1)
// @Param        pageSize  query     int     false   "Number of items per page"    default(20)
// @Param        q         query     string  false   "Search in title and body"
// @Router       /notes [get]
// @Success      200  {object}  response.SuccessWithPaginate[model.Note]
// @Failure      401  {object}  response.Error  "Unauthorized"
func (n *NoteController) GetNotes(c *fiber.Ctx) error {
	// Get user from middleware
	user, ok := c.Locals("user").(*model.User)
	if !ok || user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid user session")
	}
	userID := user.ID

	// Parse query parameters
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("pageSize", 20)
	search := c.Query("q", "")

	query := &validation.QueryNote{
		Page:  page,
		Limit: pageSize,
	}

	if search != "" {
		query.Q = &search
	}

	notes, totalResults, err := n.NoteService.GetNotes(c, query, userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	totalPages := int64(math.Ceil(float64(totalResults) / float64(pageSize)))
	hasNext := page < int(totalPages)

	return c.Status(fiber.StatusOK).JSON(response.SuccessWithPaginate[model.Note]{
		Code:         fiber.StatusOK,
		Status:       "success",
		Message:      "Notes retrieved successfully",
		Results:      notes,
		Page:         page,
		Limit:        pageSize,
		TotalPages:   totalPages,
		TotalResults: totalResults,
		HasNext:      hasNext,
	})
}

// @Tags         Notes
// @Summary      Create a new note
// @Description  Create a new note for the authenticated user
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        note  body  validation.CreateNote  true  "Note data"
// @Router       /notes [post]
// @Success      201  {object}  response.Success[model.Note]
// @Failure      400  {object}  response.Error  "Bad Request"
// @Failure      401  {object}  response.Error  "Unauthorized"
func (n *NoteController) CreateNote(c *fiber.Ctx) error {
	// Get user from middleware
	user, ok := c.Locals("user").(*model.User)
	if !ok || user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid user session")
	}
	userID := user.ID

	var req validation.CreateNote
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	note, err := n.NoteService.CreateNote(c, &req, userID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Set Location header
	c.Set("Location", "/v1/notes/"+note.ID.String())

	return c.Status(fiber.StatusCreated).JSON(response.Success[model.Note]{
		Code:    fiber.StatusCreated,
		Status:  "success",
		Message: "Note created successfully",
		Results: *note,
	})
}

// @Tags         Notes
// @Summary      Get a note by ID
// @Description  Get a specific note owned by the authenticated user
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  string  true  "Note ID (UUID)"
// @Router       /notes/{id} [get]
// @Success      200  {object}  response.Success[model.Note]
// @Failure      401  {object}  response.Error  "Unauthorized"
// @Failure      404  {object}  response.Error  "Not Found"
func (n *NoteController) GetNoteByID(c *fiber.Ctx) error {
	// Get user from middleware
	user, ok := c.Locals("user").(*model.User)
	if !ok || user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid user session")
	}
	userID := user.ID

	noteID := c.Params("id")
	if noteID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Note ID is required")
	}

	note, err := n.NoteService.GetNoteByID(c, noteID, userID)
	if err != nil {
		if err.Error() == "note not found" {
			return fiber.NewError(fiber.StatusNotFound, "Note not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(response.Success[model.Note]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Note retrieved successfully",
		Results: *note,
	})
}

// @Tags         Notes
// @Summary      Update a note
// @Description  Update a note owned by the authenticated user (partial update)
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path  string                true   "Note ID (UUID)"
// @Param        note  body  validation.UpdateNote  true  "Updated note data"
// @Router       /notes/{id} [patch]
// @Success      200  {object}  response.Success[model.Note]
// @Failure      400  {object}  response.Error  "Bad Request"
// @Failure      401  {object}  response.Error  "Unauthorized"
// @Failure      404  {object}  response.Error  "Not Found"
func (n *NoteController) UpdateNote(c *fiber.Ctx) error {
	// Get user from middleware
	user, ok := c.Locals("user").(*model.User)
	if !ok || user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid user session")
	}
	userID := user.ID

	noteID := c.Params("id")
	if noteID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Note ID is required")
	}

	var req validation.UpdateNote
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	note, err := n.NoteService.UpdateNote(c, &req, noteID, userID)
	if err != nil {
		if err.Error() == "note not found" {
			return fiber.NewError(fiber.StatusNotFound, "Note not found")
		}
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(response.Success[model.Note]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Note updated successfully",
		Results: *note,
	})
}

// @Tags         Notes
// @Summary      Delete a note
// @Description  Delete a note owned by the authenticated user
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  string  true  "Note ID (UUID)"
// @Router       /notes/{id} [delete]
// @Success      204  "No Content"
// @Failure      401  {object}  response.Error  "Unauthorized"
// @Failure      404  {object}  response.Error  "Not Found"
func (n *NoteController) DeleteNote(c *fiber.Ctx) error {
	// Get user from middleware
	user, ok := c.Locals("user").(*model.User)
	if !ok || user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid user session")
	}
	userID := user.ID

	noteID := c.Params("id")
	if noteID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Note ID is required")
	}

	err := n.NoteService.DeleteNote(c, noteID, userID)
	if err != nil {
		if err.Error() == "note not found" {
			return fiber.NewError(fiber.StatusNotFound, "Note not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// @Tags         Notes
// @Summary      Upload image for a note
// @Description  Upload an image file for a specific note owned by the authenticated user
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        id     path  string  true   "Note ID (UUID)"
// @Param        image  formData  file    true  "Image file (JPEG, PNG, WebP, max 5MB)"
// @Router       /notes/{id}/images [post]
// @Success      200  {object}  response.Success[model.Note]
// @Failure      400  {object}  response.Error  "Bad Request"
// @Failure      401  {object}  response.Error  "Unauthorized"
// @Failure      404  {object}  response.Error  "Not Found"
// @Failure      413  {object}  response.Error  "File too large"
func (n *NoteController) UploadNoteImage(c *fiber.Ctx) error {
	// Get user from middleware
	user, ok := c.Locals("user").(*model.User)
	if !ok || user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid user session")
	}
	userID := user.ID

	noteID := c.Params("id")
	if noteID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Note ID is required")
	}

	// Get the file from form data
	file, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "No image file provided")
	}

	// Upload the image and update the note
	note, err := n.NoteService.UploadNoteImage(c, noteID, userID, file)
	if err != nil {
		if err.Error() == "note not found" {
			return fiber.NewError(fiber.StatusNotFound, "Note not found")
		}
		if err.Error() == "file too large" {
			return fiber.NewError(fiber.StatusRequestEntityTooLarge, "File too large (max 5MB)")
		}
		if err.Error() == "invalid file type" {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid file type (only JPEG, PNG, WebP allowed)")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(response.Success[model.Note]{
		Code:    fiber.StatusOK,
		Status:  "success",
		Message: "Image uploaded successfully",
		Results: *note,
	})
}
