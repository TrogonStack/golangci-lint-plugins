package ctxflow

import (
	"slices"

	"golang.org/x/tools/go/analysis"
)

// Settings controls independent checks. An omitted switch inherits its default.
type Settings struct {
	SiblingCalls    *bool    `json:"sibling-calls"`
	SavedCalls      *bool    `json:"saved-calls"`
	SiblingPackages []string `json:"sibling-packages"`
	NilContext      *bool    `json:"nil-context"`
	ZeroContext     *bool    `json:"zero-context"`
	Background      *bool    `json:"background"`
	TODO            *bool    `json:"todo"`
	ContextSources  *bool    `json:"context-sources"`
	DiscardedSpan   bool     `json:"discarded-span"`
}

type rules struct {
	siblingCalls, savedCalls, nilContext, zeroContext bool
	background, todo, contextSources, discardedSpan   bool
	siblingPackages                                   []string
}

func enabled(setting *bool) bool {
	return setting == nil || *setting
}

// New returns an analyzer with its own copy of the rule settings.
func New(settings Settings) *analysis.Analyzer {
	checks := rules{
		siblingCalls:    enabled(settings.SiblingCalls),
		savedCalls:      enabled(settings.SavedCalls),
		siblingPackages: slices.Clone(settings.SiblingPackages),
		nilContext:      enabled(settings.NilContext),
		zeroContext:     enabled(settings.ZeroContext),
		background:      enabled(settings.Background),
		todo:            enabled(settings.TODO),
		contextSources:  enabled(settings.ContextSources),
		discardedSpan:   settings.DiscardedSpan,
	}
	return &analysis.Analyzer{Name: "ctxflow", Doc: Doc, Run: checks.run}
}
