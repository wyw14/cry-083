package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

type Entry struct {
	ID           string          `json:"id"`
	TenantID     string          `json:"tenant_id"`
	ActorID      string          `json:"actor_id"`
	Source       string          `json:"source"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resource_type"`
	ResourceID   string          `json:"resource_id"`
	Before       json.RawMessage `json:"before,omitempty"`
	After        json.RawMessage `json:"after,omitempty"`
	Reason       string          `json:"reason"`
	RequestID    string          `json:"request_id"`
	OccurredAt   time.Time       `json:"occurred_at"`
	PreviousHash string          `json:"previous_hash,omitempty"`
	Hash         string          `json:"hash"`
}

func NewEntry(id, tenantID, actorID, source, action, resourceType, resourceID, reason, requestID string, before, after any, now time.Time, previousHash string) (Entry, error) {
	if id == "" || tenantID == "" || actorID == "" || source == "" || action == "" || resourceType == "" || resourceID == "" {
		return Entry{}, errors.New("audit identity and attribution fields are required")
	}
	if reason == "" || requestID == "" {
		return Entry{}, errors.New("audit reason and request id are required")
	}
	beforeJSON, err := json.Marshal(before)
	if err != nil {
		return Entry{}, err
	}
	afterJSON, err := json.Marshal(after)
	if err != nil {
		return Entry{}, err
	}
	entry := Entry{
		ID: id, TenantID: tenantID, ActorID: actorID, Source: source, Action: action,
		ResourceType: resourceType, ResourceID: resourceID, Before: beforeJSON, After: afterJSON,
		Reason: reason, RequestID: requestID, OccurredAt: now.UTC(), PreviousHash: previousHash,
	}
	entry.Hash = entry.calculateHash()
	return entry, nil
}

func (e Entry) Valid(previousHash string) bool {
	return e.PreviousHash == previousHash && e.Hash == e.calculateHash()
}

func (e Entry) calculateHash() string {
	payload, _ := json.Marshal(struct {
		ID, TenantID, ActorID, Source, Action, ResourceType, ResourceID string
		Before, After                                                   json.RawMessage
		Reason, RequestID, OccurredAt, PreviousHash                     string
	}{
		e.ID, e.TenantID, e.ActorID, e.Source, e.Action, e.ResourceType, e.ResourceID,
		e.Before, e.After, e.Reason, e.RequestID, e.OccurredAt.UTC().Format(time.RFC3339Nano), e.PreviousHash,
	})
	hash := sha256.Sum256(payload)
	return hex.EncodeToString(hash[:])
}
