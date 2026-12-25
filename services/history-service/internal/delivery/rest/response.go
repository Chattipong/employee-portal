package rest

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Every JSON answer has the same envelope:
//
//	{ "code": "S200", "message": "...", "data": ..., "pagination": {...} }
//
// code is "S" + HTTP status on success and "E" + HTTP status on error; data is
// null on error; pagination is present on paged lists only.
type envelope struct {
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	Data       any         `json:"data"`
	Pagination *pagination `json:"pagination,omitempty"`
}

type pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalPage  int `json:"totalPage"`
	TotalCount int `json:"totalCount"`
}

func newPagination(page, pageSize, total int) *pagination {
	pages := 0
	if pageSize > 0 {
		pages = (total + pageSize - 1) / pageSize
	}
	return &pagination{Page: page, PageSize: pageSize, TotalPage: pages, TotalCount: total}
}

func successMessage(status int) string {
	if status == http.StatusCreated {
		return "Created successfully."
	}
	return "Success."
}

// respond writes a successful answer.
func respond(c *gin.Context, status int, data any) {
	c.JSON(status, envelope{Code: "S" + strconv.Itoa(status), Message: successMessage(status), Data: data})
}

// respondPage writes a successful paged list; data must be a (non-nil) slice.
func respondPage(c *gin.Context, data any, page, pageSize, total int) {
	c.JSON(http.StatusOK, envelope{Code: "S200", Message: successMessage(http.StatusOK), Data: data, Pagination: newPagination(page, pageSize, total)})
}

func errorEnvelope(status int, message string) envelope {
	return envelope{Code: "E" + strconv.Itoa(status), Message: message}
}

// respondError writes a failed answer; message is safe to show to users.
func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, errorEnvelope(status, message))
}

// abortError is respondError for middleware: it also stops the handler chain.
func abortError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, errorEnvelope(status, message))
}
