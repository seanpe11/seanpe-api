package api

import (
	"net/http"
	"seanpe-api/internal/db"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ErrorResponse represents an error response
// This type is used for Swagger documentation
type ErrorResponse struct {
	Error string `json:"error" example:"something went wrong"`
}

// QuotesRouter sets up all quotes routes
// Think of this like an Express router: router.get('/quotes', handler)
func QuotesRouter(router *gin.RouterGroup, queries *db.Queries) {
	router.GET("", func(c *gin.Context) { listQuotes(c, queries) })
	router.GET("/random", func(c *gin.Context) { getRandomQuote(c, queries) }) // Must be before /:id
	router.GET("/:id", func(c *gin.Context) { getQuote(c, queries) })
	router.POST("", func(c *gin.Context) { createQuote(c, queries) })
	router.PUT("/:id", func(c *gin.Context) { updateQuote(c, queries) })
	router.DELETE("/:id", func(c *gin.Context) { deleteQuote(c, queries) })
}

// getRandomQuote godoc
//
//	@Summary		Get a random quote
//	@Description	Get a randomly selected quote from the database
//	@Tags			quotes
//	@Produce		json
//	@Success		200	{object}	db.SpaPkmsQuote
//	@Failure		404	{object}	ErrorResponse	"No quotes found"
//	@Router			/quotes/random [get]
func getRandomQuote(c *gin.Context, queries *db.Queries) {
	quote, err := queries.GetRandomQuote(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no quotes found"})
		return
	}
	c.JSON(http.StatusOK, quote)
}

// listQuotes godoc
//
//	@Summary		List all quotes
//	@Description	Get all quotes ordered by newest first
//	@Tags			quotes
//	@Produce		json
//	@Success		200	{array}		db.SpaPkmsQuote
//	@Failure		500	{object}	ErrorResponse
//	@Router			/quotes [get]
func listQuotes(c *gin.Context, queries *db.Queries) {
	// c.Request.Context() is like req.context in Node
	quotes, err := queries.ListQuotes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, quotes)
}

// getQuote godoc
//
//	@Summary		Get a quote by ID
//	@Description	Get a single quote by its ID
//	@Tags			quotes
//	@Produce		json
//	@Param			id	path		int	true	"Quote ID"
//	@Success		200	{object}	db.SpaPkmsQuote
//	@Failure		400	{object}	ErrorResponse	"Invalid ID"
//	@Failure		404	{object}	ErrorResponse	"Quote not found"
//	@Router			/quotes/{id} [get]
func getQuote(c *gin.Context, queries *db.Queries) {
	// c.Param("id") is like req.params.id in Express
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	quote, err := queries.GetQuote(c.Request.Context(), int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "quote not found"})
		return
	}
	c.JSON(http.StatusOK, quote)
}

// createQuote godoc
//
//	@Summary		Create a new quote
//	@Description	Create a new quote with the provided data
//	@Tags			quotes
//	@Accept			json
//	@Produce		json
//	@Param			quote	body		db.CreateQuoteParams	true	"Quote data"
//	@Success		201		{object}	db.SpaPkmsQuote
//	@Failure		400		{object}	ErrorResponse	"Invalid request body"
//	@Failure		500		{object}	ErrorResponse	"Server error"
//	@Security	ApiKeyAuth
//	@Router			/quotes [post]
func createQuote(c *gin.Context, queries *db.Queries) {
	// c.ShouldBindJSON is like req.body in Express (with validation)
	var input db.CreateQuoteParams
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quote, err := queries.CreateQuote(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, quote)
}

// updateQuote godoc
//
//	@Summary		Update a quote
//	@Description	Update an existing quote by ID
//	@Tags			quotes
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Quote ID"
//	@Param			quote	body		db.CreateQuoteParams	true	"Updated quote data"
//	@Success		200		{object}	db.SpaPkmsQuote
//	@Failure		400		{object}	ErrorResponse	"Invalid ID or request body"
//	@Failure		404		{object}	ErrorResponse	"Quote not found"
//	@Security	ApiKeyAuth
//	@Router			/quotes/{id} [put]
func updateQuote(c *gin.Context, queries *db.Queries) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input db.UpdateQuoteParams
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = int32(id) // Set ID from URL param

	quote, err := queries.UpdateQuote(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "quote not found"})
		return
	}
	c.JSON(http.StatusOK, quote)
}

// deleteQuote godoc
//
//	@Summary		Delete a quote
//	@Description	Delete a quote by ID
//	@Tags			quotes
//	@Param			id	path	int	true	"Quote ID"
//	@Success		204	"No content"
//	@Failure		400	{object}	ErrorResponse	"Invalid ID"
//	@Failure		404	{object}	ErrorResponse	"Quote not found"
//	@Security	ApiKeyAuth
//	@Router			/quotes/{id} [delete]
func deleteQuote(c *gin.Context, queries *db.Queries) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = queries.DeleteQuote(c.Request.Context(), int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "quote not found"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
