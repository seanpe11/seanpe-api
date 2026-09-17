package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NotesResponse represents the response for the notes endpoint
type NotesResponse struct {
	Message string   `json:"message" example:"Hello from Sean Pe Api!"`
	Notes   []string `json:"notes" example:"note1,note2"`
}

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

func PKMSRouter(router *gin.RouterGroup) {
	router.GET("/notes", getNotes)
}

// getNotes godoc
//
//	@Summary		Get notes (placeholder)
//	@Description	Placeholder endpoint that returns sample notes
//	@Tags			pkms
//	@Produce		json
//	@Success		200	{object}	NotesResponse
//	@Router			/pkms/notes [get]
func getNotes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello from Sean Pe Api!",
		"notes":   []string{"note1", "note2"},
	})
}

// updateNote has no route yet, so it carries no swagger annotations: documenting
// POST /pkms/notes while nothing serves it would be a lie, and its old @Success
// referenced a type (NoteResponse) that does not exist, which broke `swag init`.
func updateNote(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{
		"message": "Updated Note id ",
		"note":    Note{ID: 1, Text: "hello"},
	})
}
