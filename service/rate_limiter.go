package service

import (
	"context"
	"log/slog"
	"rate-limiter/models"
	"time"
)

type WindowConfig struct {
	userId     string
	windowType models.Window
}

type UserTokenInfo struct {
	capacity   int
	tokenLeft  int
	lastFilled time.Time
}

var userConfig = map[WindowConfig]*UserTokenInfo{
	{
		userId:     "1",
		windowType: "second",
	}: {capacity: 2, tokenLeft: 2, lastFilled: time.Now()},
	{
		userId:     "2",
		windowType: "minute",
	}: {capacity: 1, tokenLeft: 1, lastFilled: time.Now()},
	{
		userId:     "2",
		windowType: "hour",
	}: {capacity: 1, tokenLeft: 1, lastFilled: time.Now()},
}

type RateLimiterService struct {
	rate float64
}

func NewRateLimiterService(rate float64) *RateLimiterService {
	return &RateLimiterService{
		rate: rate,
	}
}

func (r *RateLimiterService) RateLimitCheck(ctx context.Context, req models.RateLimiterReq) (*models.RateLimiterResp, error) {
	uti := userConfig[WindowConfig{
		userId:     req.UserId,
		windowType: req.WindowType,
	}]
	slog.Info("This is UTI", "uti", uti)
	allowed, err := r.allow(ctx, uti, req.WindowType)

	if err != nil {
		return &models.RateLimiterResp{}, err
	}

	resp := &models.RateLimiterResp{
		UserId: req.UserId,
		Allow:  allowed,
	}
	return resp, nil

}

func (r *RateLimiterService) allow(ctx context.Context, uti *UserTokenInfo, window models.Window) (bool, error) {

	r.refill(uti, window)
	tokenLeft := uti.tokenLeft
	slog.Info("Tokenleft value", "tokenLeft", tokenLeft)
	if tokenLeft > 0 {
		uti.tokenLeft--
		return true, nil
	}
	return false, nil
}

func (r *RateLimiterService) refill(uti *UserTokenInfo, window models.Window) {
	var reNewTime float64
	switch window {
	case models.Second:
		reNewTime = time.Since(uti.lastFilled).Seconds()
	case models.Hour:
		reNewTime = time.Since(uti.lastFilled).Hours()
	case models.Minute:
		reNewTime = time.Since(uti.lastFilled).Minutes()
	}
	slog.Info("Renew time", "reNewTime", reNewTime)

	tokens := int(reNewTime) * int(r.rate)
	slog.Info("token", "token", tokens)

	if tokens > uti.capacity {
		uti.tokenLeft = uti.capacity
	} else {
		uti.tokenLeft += int(tokens)
	}
	uti.lastFilled = time.Now()

}
