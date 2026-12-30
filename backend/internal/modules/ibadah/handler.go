package ibadah

import (
	"encoding/json"
	"net/http"

	"github.com/nocturnal-workspace/challange-day-100/backend/pkg/response"
)

type Handler struct {
	flags *Flags
}

func NewHandler(flags *Flags) *Handler {
	return &Handler{flags: flags}
}

func (h *Handler) SetUserFlag(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "userID is required")
		return
	}
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Enabled == nil {
		response.Error(w, http.StatusBadRequest, "body must contain a boolean enabled field")
		return
	}
	h.flags.Set(userID, *body.Enabled)
	response.JSON(w, http.StatusOK, map[string]any{
		"user_id": userID,
		"is_ibadah_module_enabled": *body.Enabled,
	})
}
