package fitness

import (
	"net/http"
	"time"

	"github.com/nocturnal-workspace/challange-day-100/backend/internal/modules/ibadah"
	"github.com/nocturnal-workspace/challange-day-100/backend/pkg/response"
)

type Handler struct {
	service *Service
	ibadah  *ibadah.Flags
}

func NewHandler(service *Service, flags *ibadah.Flags) *Handler {
	return &Handler{service: service, ibadah: flags}
}

func (h *Handler) DailyLog(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = "demo"
	}
	log := h.service.DailyLog(userID, time.Now(), h.ibadah.Enabled(userID))
	response.JSON(w, http.StatusOK, log)
}
