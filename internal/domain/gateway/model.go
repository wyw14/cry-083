package gateway

import (
	"errors"
	"time"

	"github.com/wyw14/cry-083/internal/domain/quality"
)

type Consumer struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Name         string    `json:"name"`
	MinimumScore int       `json:"minimum_score"`
	AllowMarked  bool      `json:"allow_marked"`
	Enabled      bool      `json:"enabled"`
	Version      int64     `json:"version"`
	CreatedAt    time.Time `json:"created_at"`
}

type AccessRecord struct {
	ID          string               `json:"id"`
	TenantID    string               `json:"tenant_id"`
	ConsumerID  string               `json:"consumer_id"`
	SensorID    string               `json:"sensor_id"`
	Decision    quality.GateDecision `json:"decision"`
	RequestedAt time.Time            `json:"requested_at"`
	RequestID   string               `json:"request_id"`
}

type LineageNode struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Version   string    `json:"version"`
	Digest    string    `json:"digest"`
	CreatedAt time.Time `json:"created_at"`
}

type LineageEdge struct {
	FromID string `json:"from_id"`
	ToID   string `json:"to_id"`
	Role   string `json:"role"`
}

type Lineage struct {
	Nodes []LineageNode `json:"nodes"`
	Edges []LineageEdge `json:"edges"`
}

func NewConsumer(id, tenantID, name string, minimum int, allowMarked bool, now time.Time) (Consumer, error) {
	if id == "" || tenantID == "" || name == "" {
		return Consumer{}, errors.New("consumer identity and name are required")
	}
	if minimum < 0 || minimum > 100 {
		return Consumer{}, errors.New("minimum score must be between zero and one hundred")
	}
	return Consumer{
		ID: id, TenantID: tenantID, Name: name, MinimumScore: minimum,
		AllowMarked: allowMarked, Enabled: true, Version: 1, CreatedAt: now.UTC(),
	}, nil
}

func ValidateLineage(lineage Lineage) error {
	known := make(map[string]struct{}, len(lineage.Nodes))
	for _, node := range lineage.Nodes {
		if node.ID == "" || node.Kind == "" || node.Digest == "" {
			return errors.New("lineage node is incomplete")
		}
		if _, duplicate := known[node.ID]; duplicate {
			return errors.New("lineage contains a duplicate node")
		}
		known[node.ID] = struct{}{}
	}
	for _, edge := range lineage.Edges {
		if _, ok := known[edge.FromID]; !ok {
			return errors.New("lineage edge has an unknown source")
		}
		if _, ok := known[edge.ToID]; !ok {
			return errors.New("lineage edge has an unknown target")
		}
		if edge.FromID == edge.ToID || edge.Role == "" {
			return errors.New("lineage edge is invalid")
		}
	}
	return nil
}
