package api

import (
	"net/http"
	"seanpe-api/internal/db"
	"strconv"

	"github.com/gin-gonic/gin"
)

func SpoonRouter(router *gin.RouterGroup, queries *db.Queries) {
	router.GET("", func(c *gin.Context) { listSpoonEntries(c, queries) })
	router.GET("/:id", func(c *gin.Context) { getSpoonEntry(c, queries) })
	router.POST("", func(c *gin.Context) { createSpoonEntry(c, queries) })
	router.PUT("/:id", func(c *gin.Context) { updateSpoonEntry(c, queries) })
	router.DELETE("/:id", func(c *gin.Context) { deleteSpoonEntry(c, queries) })
}

// listSpoonEntries godoc
//
//	@Summary		List all spoon entries
//	@Description	Get all spoon entries ordered by most recent first
//	@Tags			spoons
//	@Produce		json
//	@Success		200	{array}		db.SpaSpoonsEntry
//	@Failure		500	{object}	ErrorResponse
//	@Router			/spoons [get]
func listSpoonEntries(c *gin.Context, queries *db.Queries) {
	entries, err := queries.ListSpoonEntries(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, entries)
}

// getSpoonEntry godoc
//
//	@Summary		Get a spoon entry by ID
//	@Description	Get a single spoon entry by its ID
//	@Tags			spoons
//	@Produce		json
//	@Param			id	path		int	true	"Spoon Entry ID"
//	@Success		200	{object}	db.SpaSpoonsEntry
//	@Failure		400	{object}	ErrorResponse	"Invalid ID"
//	@Failure		404	{object}	ErrorResponse	"Entry not found"
//	@Router			/spoons/{id} [get]
func getSpoonEntry(c *gin.Context, queries *db.Queries) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	entry, err := queries.GetSpoonEntry(c.Request.Context(), int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "entry not found"})
		return
	}
	c.JSON(http.StatusOK, entry)
}

// createSpoonEntry godoc
//
//	@Summary		Create a spoon entry
//	@Description	Log a new spoon entry with value, task, and time
//	@Tags			spoons
//	@Accept			json
//	@Produce		json
//	@Param			entry	body		db.CreateSpoonEntryParams	true	"Spoon entry data"
//	@Success		201		{object}	db.SpaSpoonsEntry
//	@Failure		400		{object}	ErrorResponse	"Invalid request body"
//	@Failure		500		{object}	ErrorResponse	"Server error"
//	@Security	ApiKeyAuth
//	@Router			/spoons [post]
func createSpoonEntry(c *gin.Context, queries *db.Queries) {
	var input db.CreateSpoonEntryParams
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entry, err := queries.CreateSpoonEntry(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, entry)
}

// updateSpoonEntry godoc
//
//	@Summary		Update a spoon entry
//	@Description	Update an existing spoon entry by ID
//	@Tags			spoons
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"Spoon Entry ID"
//	@Param			entry	body		db.CreateSpoonEntryParams	true	"Updated entry data"
//	@Success		200		{object}	db.SpaSpoonsEntry
//	@Failure		400		{object}	ErrorResponse	"Invalid ID or request body"
//	@Failure		404		{object}	ErrorResponse	"Entry not found"
//	@Security	ApiKeyAuth
//	@Router			/spoons/{id} [put]
func updateSpoonEntry(c *gin.Context, queries *db.Queries) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input db.UpdateSpoonEntryParams
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = int32(id)

	entry, err := queries.UpdateSpoonEntry(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "entry not found"})
		return
	}
	c.JSON(http.StatusOK, entry)
}

// deleteSpoonEntry godoc
//
//	@Summary		Delete a spoon entry
//	@Description	Delete a spoon entry by ID
//	@Tags			spoons
//	@Param			id	path	int	true	"Spoon Entry ID"
//	@Success		204	"No content"
//	@Failure		400	{object}	ErrorResponse	"Invalid ID"
//	@Failure		404	{object}	ErrorResponse	"Entry not found"
//	@Security	ApiKeyAuth
//	@Router			/spoons/{id} [delete]
func deleteSpoonEntry(c *gin.Context, queries *db.Queries) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = queries.DeleteSpoonEntry(c.Request.Context(), int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "entry not found"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
