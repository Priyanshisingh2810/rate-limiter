package service

import (
	"context"
	"rate-limiter/models"
	"testing"
	"time"

	"github.com/go-playground/assert/v2"
)

func Test_RateLimitCheck(t *testing.T) {
	tests := []struct {
		name string
		req  models.RateLimiterReq
		want models.RateLimiterResp
	}{
		{"Test 1",
			models.RateLimiterReq{
				UserId:     "1",
				ReqTime:    time.Now(),
				WindowType: "second",
			},
			models.RateLimiterResp{
				UserId: "1",
				Allow:  true,
			},
		},
		{"Test 2",
			models.RateLimiterReq{
				UserId:     "2",
				ReqTime:    time.Now(),
				WindowType: "minute",
			},
			models.RateLimiterResp{
				UserId: "2",
				Allow:  true,
			},
		},
		{"Test 3",
			models.RateLimiterReq{
				UserId:     "2",
				ReqTime:    time.Now(),
				WindowType: "minute",
			},
			models.RateLimiterResp{
				UserId: "2",
				Allow:  false,
			},
		},
	}

	service := NewRateLimiterService(10)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := service.RateLimitCheck(context.TODO(), tt.req)
			assert.Equal(t, got, tt.want)
		})
	}

}
