package models

import "time"

type Window string

const (
	Second Window = "second"
	Minute Window = "minute"
	Hour   Window = "hour"
)

type RateLimiterReq struct {
	UserId     string    `json:"user_id"`
	ReqTime    time.Time `json:"req_time,omitempty"`
	WindowType Window    `json:"window_type"`
}

type RateLimiterResp struct {
	UserId string `json:"user-id"`
	Allow  bool   `json:"allow"`
}
