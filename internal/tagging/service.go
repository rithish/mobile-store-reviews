package tagging

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
)

// tagStore is the persistence surface the tagging service needs.
type tagStore interface {
	ReviewIDsNeedingTags(ctx context.Context, limit int) ([]int64, error)
	ReviewBodyByID(ctx context.Context, reviewID int64) (string, error)
	ReplaceAutoTags(ctx context.Context, reviewID int64, tags []Tag) error
	GetLLMCache(ctx context.Context, textHash string) (LLMCacheEntryView, bool, error)
	PutLLMCache(ctx context.Context, e LLMCacheEntryView) error
	AllReviewIDs(ctx context.Context) ([]int64, error)
}

// LLMCacheEntryView mirrors store.LLMCacheEntry to avoid an import cycle.
type LLMCacheEntryView struct {
	TextHash   string
	Model      string
	Type       string
	Themes     []string
	Confidence float64
}

type Service struct {
	store      tagStore
	rules      *RulesEngine
	classifier Classifier
	batchSize  int
}

func NewService(st tagStore, rules *RulesEngine, classifier Classifier, batchSize int) *Service {
	if batchSize <= 0 {
		batchSize = 100
	}
	return &Service{store: st, rules: rules, classifier: classifier, batchSize: batchSize}
}

// TagPending tags all reviews that currently have no tags. Returns count tagged.
func (s *Service) TagPending(ctx context.Context) (int, error) {
	total := 0
	for {
		ids, err := s.store.ReviewIDsNeedingTags(ctx, s.batchSize)
		if err != nil {
			return total, err
		}
		if len(ids) == 0 {
			break
		}
		for _, id := range ids {
			if err := s.tagOne(ctx, id); err != nil {
				return total, err
			}
			total++
		}
	}
	return total, nil
}

func (s *Service) tagOne(ctx context.Context, reviewID int64) error {
	text, err := s.store.ReviewBodyByID(ctx, reviewID)
	if err != nil {
		return err
	}

	c := s.rules.Classify(text)
	source := SourceRule

	// LLM only when configured and rules didn't resolve a type.
	if !c.Resolved && s.classifier != nil {
		llmClass, err := s.classifyWithLLM(ctx, text)
		if err != nil {
			// Keep rules result so one bad Gemini reply does not abort the run.
			log.Printf("tagging: llm failed for review %d, using rules only: %v", reviewID, err)
		} else {
			// Merge: LLM type, union themes (rules themes kept).
			llmClass.Themes = unionThemes(c.Themes, llmClass.Themes)
			c = llmClass
			source = SourceLLM
		}
	}

	tags := classificationToTags(reviewID, c, source, s.detailFor(source))
	return s.store.ReplaceAutoTags(ctx, reviewID, tags)
}

func (s *Service) detailFor(src Source) string {
	if src == SourceLLM && s.classifier != nil {
		return s.classifier.Model()
	}
	return ""
}

func (s *Service) classifyWithLLM(ctx context.Context, text string) (Classification, error) {
	hash := hashText(text)
	if entry, ok, err := s.store.GetLLMCache(ctx, hash); err != nil {
		return Classification{}, err
	} else if ok {
		c := Classification{Type: entry.Type, Themes: entry.Themes, Confidence: entry.Confidence}
		c.Resolved = ValidType(entry.Type) && entry.Type != DefaultType
		return c, nil
	}

	c, err := s.classifier.Classify(ctx, text)
	if err != nil {
		return Classification{}, err
	}
	if err := s.store.PutLLMCache(ctx, LLMCacheEntryView{
		TextHash: hash, Model: s.classifier.Model(),
		Type: c.Type, Themes: c.Themes, Confidence: c.Confidence,
	}); err != nil {
		return Classification{}, err
	}
	return c, nil
}

// Retag clears all auto tags and re-runs tagging over every review.
func (s *Service) Retag(ctx context.Context) (int, error) {
	ids, err := s.store.AllReviewIDs(ctx)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if err := s.store.ReplaceAutoTags(ctx, id, nil); err != nil {
			return 0, err
		}
	}
	return s.TagPending(ctx)
}

func classificationToTags(reviewID int64, c Classification, source Source, detail string) []Tag {
	tags := []Tag{{
		ReviewID: reviewID, Dimension: DimensionType, Label: c.Type,
		Source: source, Confidence: c.Confidence, Detail: detail,
	}}
	for _, th := range c.Themes {
		tags = append(tags, Tag{
			ReviewID: reviewID, Dimension: DimensionTheme, Label: th,
			Source: source, Confidence: c.Confidence, Detail: detail,
		})
	}
	return tags
}

func unionThemes(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, list := range [][]string{a, b} {
		for _, v := range list {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	return out
}

func hashText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
