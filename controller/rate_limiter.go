package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"rate-limiter/models"
	"rate-limiter/service"
	"time"
)

type CheckController struct {
	RLService *service.RateLimiterService
}

func NewCheckController(service *service.RateLimiterService) *CheckController {
	return &CheckController{
		RLService: service,
	}
}

func (c *CheckController) Check(w http.ResponseWriter, r *http.Request) {
	slog.Info(r.Method)
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var req models.RateLimiterReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Failed to decode the req", http.StatusBadRequest)
		return
	}
	req.ReqTime = time.Now()
	slog.Info("starting check for req", "req", req)

	resp, err := c.RLService.RateLimitCheck(r.Context(), req)
	if err != nil {
		http.Error(w, "Failed to check the limit of req", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		http.Error(w, "Failed to encode the req", http.StatusInternalServerError)
		return
	}

}
