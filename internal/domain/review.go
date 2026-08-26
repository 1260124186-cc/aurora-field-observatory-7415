package domain

import (
	"errors"
	"strings"
	"time"
)

type ReviewState string

const (
	ReviewQueued   ReviewState = "queued"
	ReviewClaimed  ReviewState = "claimed"
	ReviewResolved ReviewState = "resolved"
)

type ReviewDecision string

const (
	DecisionKeep   ReviewDecision = "keep"
	DecisionIgnore ReviewDecision = "ignore"
)

type ReviewCase struct {
	ID        string         `json:"id"`
	CaptureID string         `json:"capture_id"`
	SignalID  string         `json:"signal_id"`
	State     ReviewState    `json:"state"`
	Assignee  string         `json:"assignee,omitempty"`
	Decision  ReviewDecision `json:"decision,omitempty"`
	Reason    string         `json:"reason,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func NewReviewCase(captureID string, signal Signal, now time.Time) ReviewCase {
	return ReviewCase{ID: "review-" + captureID + "-" + signal.ID, CaptureID: captureID, SignalID: signal.ID, State: ReviewQueued, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
}
func (r ReviewCase) Claim(analyst string, now time.Time) (ReviewCase, error) {
	analyst = strings.TrimSpace(analyst)
	if analyst == "" {
		return ReviewCase{}, errors.New("analyst is required")
	}
	if r.State != ReviewQueued {
		return ReviewCase{}, errors.New("review is not available for claim")
	}
	r.State = ReviewClaimed
	r.Assignee = analyst
	r.UpdatedAt = now.UTC()
	return r, nil
}
func (r ReviewCase) Resolve(decision ReviewDecision, reason string, now time.Time) (ReviewCase, error) {
	reason = strings.TrimSpace(reason)
	if r.State != ReviewClaimed {
		return ReviewCase{}, errors.New("review must be claimed before resolve")
	}
	if decision != DecisionKeep && decision != DecisionIgnore {
		return ReviewCase{}, errors.New("invalid review decision")
	}
	if reason == "" {
		return ReviewCase{}, errors.New("review reason is required")
	}
	r.State = ReviewResolved
	r.Decision = decision
	r.Reason = reason
	r.UpdatedAt = now.UTC()
	return r, nil
}
func (r ReviewCase) IsOpen() bool { return r.State == ReviewQueued || r.State == ReviewClaimed }
