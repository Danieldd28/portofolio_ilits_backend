package book

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	validator "github.com/go-playground/validator/v10"

	appErr "github.com/roxasz/ilits/internal/common/errors"
	"github.com/roxasz/ilits/internal/common/response"
)


type HTTPHandler struct {
	service Service
}


func NewHTTPHandler(service Service) *HTTPHandler {
	return &HTTPHandler{service: service}
}


func (h *HTTPHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/books", h.CreateBook)
	rg.GET("/books", h.ListBooks)
	rg.GET("/books/:id", h.GetBook)
	rg.PUT("/books/:id", h.UpdateBook)
	rg.DELETE("/books/:id", h.DeleteBook)
}


func (h *HTTPHandler) CreateBook(c *gin.Context) {
	var payload CreateBookInput
	if err := c.ShouldBind(&payload); err != nil {
		response.Error(c, http.StatusBadRequest, "payload tidak valid", parseBindingErrors(err))
		return
	}

	book, err := h.service.CreateBook(c.Request.Context(), payload)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Created(c, book)
}


func (h *HTTPHandler) GetBook(c *gin.Context) {
	id := c.Param("id")
	book, err := h.service.GetBook(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, book)
}


func (h *HTTPHandler) ListBooks(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := ListBooksFilter{
		Search: c.Query("search"),
		Limit:  limit,
		Offset: offset,
	}

	books, err := h.service.ListBooks(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, books)
}


func (h *HTTPHandler) UpdateBook(c *gin.Context) {
	id := c.Param("id")

	var payload UpdateBookInput
	if err := c.ShouldBind(&payload); err != nil {
		response.Error(c, http.StatusBadRequest, "payload tidak valid", parseBindingErrors(err))
		return
	}

	book, err := h.service.UpdateBook(c.Request.Context(), id, payload)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, book)
}


func (h *HTTPHandler) DeleteBook(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteBook(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	response.JSON(c, http.StatusOK, fmt.Sprintf("berhasil delete buku %s", id), nil, nil)
}

func (h *HTTPHandler) handleError(c *gin.Context, err error) {
	switch {
	case appErr.IsValidation(err):
		fields, _ := appErr.ValidationDetails(err)
		response.Error(c, http.StatusBadRequest, "validasi gagal", fields)
	case err == appErr.ErrNotFound:
		response.Error(c, http.StatusNotFound, "data tidak ditemukan", nil)
	case err == appErr.ErrConflict:
		response.Error(c, http.StatusConflict, "terjadi konflik data", nil)
	default:
		response.Error(c, http.StatusInternalServerError, "terjadi kesalahan pada server", nil)
	}
}

func parseBindingErrors(err error) map[string]string {
	if err == nil {
		return nil
	}

	details := map[string]string{}

	var validationErr validator.ValidationErrors
	if errors.As(err, &validationErr) {
		for _, fieldErr := range validationErr {
			field := mapField(fieldErr.Field())
			details[field] = validationMessage(fieldErr.Tag())
		}
		return details
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		details[typeErr.Field] = "tipe data tidak valid"
		return details
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		details["body"] = "format JSON tidak valid"
		return details
	}

	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return requiredFieldErrors()
	}

	if ginErr, ok := err.(*gin.Error); ok {
		details["error"] = ginErr.Error()
		return details
	}

	details["error"] = err.Error()
	return details
}

func validationMessage(tag string) string {
	switch tag {
	case "required":
		return "wajib diisi"
	case "min":
		return "terlalu pendek"
	case "max":
		return "terlalu panjang"
	case "gte":
		return "nilai terlalu kecil"
	case "lte":
		return "nilai terlalu besar"
	default:
		return "tidak valid"
	}
}

func mapField(field string) string {
	field = strings.ToLower(field)
	switch field {
	case "title":
		return "judul"
	case "author":
		return "penulis"
	case "publisher":
		return "penerbit"
	case "publishedyear":
		return "tahun_terbit"
	case "stock":
		return "jumlah_stok"
	default:
		return field
	}
}

func requiredFieldErrors() map[string]string {
	return map[string]string{
		"judul":        "wajib diisi",
		"penulis":      "wajib diisi",
		"penerbit":     "wajib diisi",
		"tahun_terbit": "wajib diisi",
		"jumlah_stok":  "wajib diisi",
	}
}
