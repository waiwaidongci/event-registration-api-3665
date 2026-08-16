package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/event-registration-api/internal/middleware"
	"github.com/example/event-registration-api/internal/pkg/response"
	"github.com/example/event-registration-api/internal/service"
)

type RegistrationHandler struct {
	registrationService *service.RegistrationService
	csvService          *service.CSVService
}

func NewRegistrationHandler(registrationService *service.RegistrationService, csvService *service.CSVService) *RegistrationHandler {
	return &RegistrationHandler{registrationService: registrationService, csvService: csvService}
}

type registrationRequest struct {
	Answers map[string]any `json:"answers"`
}

func (h *RegistrationHandler) Register(c *gin.Context) {
	eventID, ok := parseID(c.Param("id"))
	if !ok {
		response.BadRequest(c, "invalid event id")
		return
	}

	user := middleware.CurrentUser(c)
	var request registrationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		request.Answers = map[string]any{}
	}

	registration, err := h.registrationService.Register(c.Request.Context(), eventID, user.ID, request.Answers)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, registration)
}

func (h *RegistrationHandler) ListMine(c *gin.Context) {
	user := middleware.CurrentUser(c)
	registrations, err := h.registrationService.ListByUser(c.Request.Context(), user.ID)
	if err != nil {
		response.Internal(c, "failed to list registrations")
		return
	}
	response.JSON(c, http.StatusOK, listResponse{Items: registrations, Page: 1, Size: len(registrations)})
}

func (h *RegistrationHandler) Cancel(c *gin.Context) {
	registrationID, ok := parseID(c.Param("id"))
	if !ok {
		response.BadRequest(c, "invalid registration id")
		return
	}
	user := middleware.CurrentUser(c)

	registration, err := h.registrationService.Cancel(c.Request.Context(), registrationID, user.ID, user.Role)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, registration)
}

func (h *RegistrationHandler) ListByEvent(c *gin.Context) {
	eventID, ok := parseID(c.Param("id"))
	if !ok {
		response.BadRequest(c, "invalid event id")
		return
	}
	registrations, err := h.registrationService.ListByEvent(c.Request.Context(), eventID)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, listResponse{Items: registrations, Page: 1, Size: len(registrations)})
}

func (h *RegistrationHandler) ExportCSV(c *gin.Context) {
	eventID, ok := parseID(c.Param("id"))
	if !ok {
		response.BadRequest(c, "invalid event id")
		return
	}

	data, err := h.csvService.EventRegistrations(c.Request.Context(), eventID)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=registrations-%d.csv", eventID))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}
