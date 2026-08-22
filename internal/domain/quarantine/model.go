package quarantine

import (
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	Open        Status = "open"
	UnderReview Status = "under_review"
	Approved    Status = "approved"
	Rejected    Status = "rejected"
	Reprocessed Status = "reprocessed"
)

type Suggestion struct {
	Action      string `json:"action"`
	Description string `json:"description"`
	Safe        bool   `json:"safe"`
}

type Item struct {
	ID            string       `json:"id"`
	TenantID      string       `json:"tenant_id"`
	ObservationID string       `json:"observation_id"`
	ReasonCodes   []string     `json:"reason_codes"`
	Status        Status       `json:"status"`
	Suggestions   []Suggestion `json:"suggestions"`
	ReviewerID    string       `json:"reviewer_id,omitempty"`
	ReviewReason  string       `json:"review_reason,omitempty"`
	ResultVersion int          `json:"result_version"`
	ReprocessedID string       `json:"reprocessed_id,omitempty"`
	Version       int64        `json:"version"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

func New(id, tenantID, observationID string, reasons []string, suggestions []Suggestion, now time.Time) (Item, error) {
	if id == "" || tenantID == "" || observationID == "" || len(reasons) == 0 {
		return Item{}, errors.New("quarantine identity and reason are required")
	}
	for _, suggestion := range suggestions {
		if suggestion.Action == "" || suggestion.Description == "" {
			return Item{}, errors.New("repair suggestion is incomplete")
		}
	}
	return Item{
		ID: id, TenantID: tenantID, ObservationID: observationID,
		ReasonCodes: append([]string(nil), reasons...), Suggestions: append([]Suggestion(nil), suggestions...),
		Status: Open, ResultVersion: 1, Version: 1, CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}, nil
}

func (i *Item) StartReview(reviewer string, expectedVersion int64, now time.Time) error {
	if i.Version != expectedVersion {
		return errors.New("quarantine version conflict")
	}
	if i.Status != Open || reviewer == "" {
		return errors.New("only an open item may enter review")
	}
	i.Status = UnderReview
	i.ReviewerID = reviewer
	i.Version++
	i.UpdatedAt = now.UTC()
	return nil
}

func (i *Item) Resolve(approve bool, reason string, expectedVersion int64, now time.Time) error {
	if i.Version != expectedVersion {
		return errors.New("quarantine version conflict")
	}
	if i.Status != UnderReview || i.ReviewerID == "" {
		return errors.New("item is not under an assigned review")
	}
	if reason == "" {
		return errors.New("review reason is required")
	}
	if approve {
		i.Status = Approved
	} else {
		i.Status = Rejected
	}
	i.ReviewReason = reason
	i.Version++
	i.UpdatedAt = now.UTC()
	return nil
}

func (i *Item) MarkReprocessed(resultID string, resultVersion int, expectedVersion int64, now time.Time) error {
	if i.Version != expectedVersion {
		return errors.New("quarantine version conflict")
	}
	if i.Status != Approved {
		return fmt.Errorf("cannot reprocess quarantine item in %s state", i.Status)
	}
	if resultID == "" || resultVersion <= i.ResultVersion {
		return errors.New("reprocessing must create a newer result version")
	}
	i.Status = Reprocessed
	i.ReprocessedID = resultID
	i.ResultVersion = resultVersion
	i.Version++
	i.UpdatedAt = now.UTC()
	return nil
}
