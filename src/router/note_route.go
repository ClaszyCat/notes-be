package router

import (
	"app/src/controller"
	m "app/src/middleware"
	"app/src/service"

	"github.com/gofiber/fiber/v2"
)

func NoteRoutes(v1 fiber.Router, noteService service.NoteService, userService service.UserService) {
	noteController := controller.NewNoteController(noteService)

	notes := v1.Group("/notes")

	// All note routes require authentication
	notes.Get("/", m.Auth(userService, "getNotes"), noteController.GetNotes)
	notes.Post("/", m.Auth(userService, "createNotes"), noteController.CreateNote)
	notes.Get("/:id", m.Auth(userService, "getNotes"), noteController.GetNoteByID)
	notes.Patch("/:id", m.Auth(userService, "updateNotes"), noteController.UpdateNote)
	notes.Delete("/:id", m.Auth(userService, "deleteNotes"), noteController.DeleteNote)
	
	// Image upload for notes
	notes.Post("/:id/images", m.Auth(userService, "updateNotes"), noteController.UploadNoteImage)
}
