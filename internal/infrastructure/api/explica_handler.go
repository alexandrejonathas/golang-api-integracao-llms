package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type ExplicaHandler struct{}

func NewExplicaHandler() *ExplicaHandler{
	return &ExplicaHandler{}
}

func (es *ExplicaHandler) Register(server *echo.Echo) {
	server.POST("/upload", es.Upload)
	server.GET("/summaries", es.ListSummaries)
	server.GET("/summaries/:id", es.FindSummary)
	server.DELETE("/summaries/:id", es.DeleteSummary)
}

func (es *ExplicaHandler) Upload(c *echo.Context) error {
	ctx := c.Request().Context()
	_, err := es.getFileFromRequest(ctx, c)
	if err != nil {
		return echo.ErrBadRequest
	}

	// TODO: init flow
	return c.JSON(http.StatusCreated, nil)
}

func (es *ExplicaHandler) ListSummaries(c *echo.Context) error {
	// TODO: init flow
	return c.JSON(http.StatusOK, nil)
}

func (es *ExplicaHandler) FindSummary(c *echo.Context) error {
	id := c.Param("id")
	parsedId, err := uuid.Parse(id)
	if err != nil {
		return echo.ErrBadRequest
	}
	// TODO: init flow
	fmt.Println("ID:", parsedId)
	
	return c.JSON(http.StatusOK, map[string]string{"id": parsedId.String()})
}

func (es *ExplicaHandler) DeleteSummary(c *echo.Context) error {
	id := c.Param("id")
	parsedId, err := uuid.Parse(id)
	if err != nil {
		return echo.ErrBadRequest
	}
	// TODO: init flow
	fmt.Println("ID:", parsedId)
	
	return c.JSON(http.StatusOK, nil)
}

func (s *ExplicaHandler) getFileFromRequest(ctx context.Context, c *echo.Context) ([]byte, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, errors.New("missing file")
	}

	allowedExtensions := map[string]bool{
		".mp3": true,
		".mp4": true,
		".mpeg": true,
		".mpga": true,
	}

	fileExtension := strings.ToLower(filepath.Ext(file.Filename))

	if !allowedExtensions[fileExtension] {
		return nil, errors.New("invalid file")
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}

	defer src.Close()

	var buf bytes.Buffer

	if _, err := io.Copy(&buf, src); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
