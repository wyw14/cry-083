package rules

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/wyw14/cry-083/internal/domain/audit"
	domain "github.com/wyw14/cry-083/internal/domain/rules"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	SaveRule(context.Context, domain.Version) error
	GetRule(context.Context, string, string) (domain.Version, error)
	ListPublishedRules(context.Context, string) ([]domain.Version, error)
}

type AuditWriter interface {
	AppendAudit(context.Context, audit.Entry) error
}
type IDGenerator interface{ New(string) string }

type Evaluator interface {
	EvaluateReplay(context.Context, domain.Version, domain.ReplayCase) (bool, error)
}

type Service struct {
	rules  Repository
	audits AuditWriter
	clock  clock.TimeSource
	ids    IDGenerator
	eval   Evaluator
}

func NewService(rules Repository, audits AuditWriter, clk clock.TimeSource, ids IDGenerator, eval Evaluator) *Service {
	return &Service{rules: rules, audits: audits, clock: clk, ids: ids, eval: eval}
}

func (s *Service) CreateDraft(ctx context.Context, version domain.Version) (domain.Version, error) {
	version.Scope = domain.NormalizeScope(version.Scope)
	version.Status = domain.Draft
	version.CreatedAt = s.clock.UTCNow()
	if version.ID == "" {
		version.ID = s.ids.New("rulev")
	}
	if err := domain.Validate(version); err != nil {
		return domain.Version{}, err
	}
	if err := s.rules.SaveRule(ctx, version); err != nil {
		return domain.Version{}, err
	}
	return version, nil
}

func (s *Service) ReplayAndValidate(ctx context.Context, tenantID, versionID string, cases []domain.ReplayCase, actorID, requestID string) (domain.Version, []domain.ReplayResult, error) {
	version, err := s.rules.GetRule(ctx, tenantID, versionID)
	if err != nil {
		return domain.Version{}, nil, err
	}
	results := make([]domain.ReplayResult, 0, len(cases))
	matchedExpectations := 0
	mismatchedCases := make([]string, 0)
	for _, replayCase := range cases {
		if err := ctx.Err(); err != nil {
			return domain.Version{}, nil, err
		}
		matched, evalErr := s.eval.EvaluateReplay(ctx, version, replayCase)
		if evalErr != nil {
			return domain.Version{}, nil, fmt.Errorf("evaluate replay %s: %w", replayCase.Name, evalErr)
		}
		results = append(results, domain.ReplayResult{CaseName: replayCase.Name, Matched: matched, Expected: replayCase.Expected})
		if matched == replayCase.Expected {
			matchedExpectations++
		} else {
			mismatchedCases = append(mismatchedCases, replayCase.Name)
		}
	}
	if matchedExpectations == 0 {
		return domain.Version{}, results, errors.New("fixed replay did not produce any expected result")
	}
	if len(mismatchedCases) > 0 {
		return domain.Version{}, results, fmt.Errorf("fixed replay mismatched %d case(s): %s", len(mismatchedCases), strings.Join(mismatchedCases, ", "))
	}
	payload, err := json.Marshal(struct {
		Version    string
		Results    []domain.ReplayResult
		Mismatched []string
	}{version.ID, results, mismatchedCases})
	if err != nil {
		return domain.Version{}, nil, err
	}
	digest := sha256.Sum256(payload)
	before := version
	if err := version.MarkValidated(hex.EncodeToString(digest[:])); err != nil {
		return domain.Version{}, nil, err
	}
	if err := s.rules.SaveRule(ctx, version); err != nil {
		return domain.Version{}, nil, err
	}
	entry, err := audit.NewEntry(
		s.ids.New("audit"), tenantID, actorID, "api", "rule.replay_validated", "rule_version",
		version.ID, "replay request completed", requestID, before, version, s.clock.UTCNow(), "",
	)
	if err != nil {
		return domain.Version{}, nil, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Version{}, nil, err
	}
	return version, results, nil
}

func (s *Service) Publish(ctx context.Context, tenantID, versionID, actorID, requestID string) (domain.Version, error) {
	version, err := s.rules.GetRule(ctx, tenantID, versionID)
	if err != nil {
		return domain.Version{}, err
	}
	before := version
	if err := version.Publish(s.clock.UTCNow()); err != nil {
		return domain.Version{}, err
	}
	if err := s.rules.SaveRule(ctx, version); err != nil {
		return domain.Version{}, err
	}
	entry, err := audit.NewEntry(s.ids.New("audit"), tenantID, actorID, "api", "rule.published", "rule_version", version.ID, "publish validated rule", requestID, before, version, s.clock.UTCNow(), "")
	if err != nil {
		return domain.Version{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Version{}, err
	}
	return version, nil
}
