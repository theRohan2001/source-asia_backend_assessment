package handlers

import (
	"net/http"

	"github.com/theRohan2001/source-asia_backend_assessment/internal/limiter"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/ratelimit/models"
	"github.com/theRohan2001/source-asia_backend_assessment/internal/shared"
)

// RequestHandler handles POST /request.
//
// The rate-limiter middleware has already validated the body, enforced the
// limit, and stored the RequestBody in the context. This handler's only job
// is to confirm acceptance with 200 OK.
//
// Status 200 OK (not 201): no resource is created and no Location URI is
// minted, so 201 would be incorrect. See README for full rationale.
func RequestHandler(w http.ResponseWriter, r *http.Request) {
	body, ok := limiter.RequestBodyFromContext(r.Context())
	if !ok {
		shared.WriteError(w, http.StatusInternalServerError, "request body missing from context")
		return
	}

	shared.WriteJSON(w, http.StatusOK, models.AcceptedResponse{
		Status:  "accepted",
		UserID:  body.UserID,
		Payload: body.Payload,
	})
}