package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/example/event-registration-api/internal/middleware"
	"github.com/example/event-registration-api/internal/pkg/response"
	"github.com/example/event-registration-api/internal/service"
)

type EventHandler struct {
	eventService *service.EventService
}

type listResponse struct {
	Items any `json:"items"`
	Page  int `json:"page"`
	Size  int `json:"page_size"`
}

func NewEventHandler(eventService *service.EventService) *EventHandler {
	return &EventHandler{eventService: eventService}
}

func (h *EventHandler) Create(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var input service.CreateEventInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid event payload: "+err.Error())
		return
	}

	event, err := h.eventService.Create(c.Request.Context(), user.ID, input)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, event)
}

func (h *EventHandler) Get(c *gin.Context) {
	eventID, ok := parseID(c.Param("id"))
	if !ok {
		response.BadRequest(c, "invalid event id")
		return
	}
	event, err := h.eventService.Get(c.Request.Context(), eventID)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, event)
}

func (h *EventHandler) ListOpen(c *gin.Context) {
	page, size := parsePagination(c)
	events, err := h.eventService.ListOpen(c.Request.Context(), page, size)
	if err != nil {
		response.Internal(c, "failed to list events")
		return
	}
	response.JSON(c, http.StatusOK, listResponse{Items: events, Page: page, Size: size})
}

func (h *EventHandler) ListAdmin(c *gin.Context) {
	user := middleware.CurrentUser(c)
	page, size := parsePagination(c)
	events, err := h.eventService.ListAdmin(c.Request.Context(), user.ID, page, size)
	if err != nil {
		response.Internal(c, "failed to list events")
		return
	}
	response.JSON(c, http.StatusOK, listResponse{Items: events, Page: page, Size: size})
}

func parseID(value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return page, size
}
