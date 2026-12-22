package project

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	localProvider = "local"
	// minimumSuggestionScore hides tests that share little with a criterion.
	minimumSuggestionScore = 12
	// bodyWeight is the value of a word found only in the source of a test,
	// compared with one in its name.
	bodyWeight = 0.4
	// titleWeight is the value of a requirement title word, compared with one of the criterion.
	titleWeight = 0.5
)

// SuggestedTest is one ranked candidate for a criterion without tests.
type SuggestedTest struct {
	Provider  string   `json:"provider"`
	Selector  string   `json:"selector"`
	Source    string   `json:"source"`
	Profiles  []string `json:"profiles,omitempty"`
	Score     int      `json:"score"`
	Rationale string   `json:"rationale"`
	// Criterion fingerprints the text that was matched, so a dismissal ends
	// when the criterion changes.
	Criterion string `json:"criterion_hash"`
}

// CriterionSuggestions are the candidates of one uncovered criterion.
type CriterionSuggestions struct {
	Requirement string          `json:"requirement"`
	Criterion   string          `json:"criterion"`
	Title       string          `json:"title"`
	Dismissed   int             `json:"dismissed"`
	Suggestions []SuggestedTest `json:"suggestions"`
}

// SuggestionFilter bounds a listing.
type SuggestionFilter struct {
	Requirement, Criterion string
	Limit                  int
}

// SuggestTests ranks local tests for every criterion without tests. It is
// deterministic, runs no test and sends nothing outside the machine.
func SuggestTests(ctx context.Context, root string, filter SuggestionFilter) ([]CriterionSuggestions, error) {
	root, cfg, err := suggestionConfiguration(root)
	if err != nil {
		return nil, err
	}
	details, err := readActiveRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return nil, err
	}
	mappings, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return nil, err
	}
	found := filter.Requirement == ""
	for i := range details {
		if err := attachTestLinks(mappings, &details[i]); err != nil {
			return nil, err
		}
		if details[i].ID == filter.Requirement {
			found = filter.Criterion == "" || slices.ContainsFunc(details[i].Criteria, func(item CriterionDetails) bool { return item.ID == filter.Criterion })
		}
	}
	if !found {
		return nil, fmt.Errorf("unknown requirement or criterion %q %q", filter.Requirement, filter.Criterion)
	}
	inventory, err := testInventory(ctx, root, cfg)
	if err != nil {
		return nil, err
	}
	dismissed, err := dismissedSuggestions(ctx, root, cfg)
	if err != nil {
		return nil, err
	}
	index := indexTests(inventory)
	result := []CriterionSuggestions{}
	for _, item := range details {
		if filter.Requirement != "" && item.ID != filter.Requirement {
			continue
		}
		for _, criterion := range item.Criteria {
			if filter.Criterion != "" && criterion.ID != filter.Criterion || len(criterion.Tests) != 0 || len(criterion.ManualSources) != 0 {
				continue
			}
			entry := CriterionSuggestions{Requirement: item.ID, Criterion: criterion.ID, Title: criterion.Title, Suggestions: []SuggestedTest{}}
			for _, suggestion := range index.rank(item, criterion) {
				if dismissed[dismissal{item.ID, criterion.ID, suggestion.Selector, suggestion.Criterion}] {
					entry.Dismissed++
				} else if len(entry.Suggestions) < filter.Limit {
					entry.Suggestions = append(entry.Suggestions, suggestion)
				}
			}
			result = append(result, entry)
		}
	}
	return result, nil
}

func suggestionConfiguration(root string) (string, configuration, error) {
	root, cfg, err := verificationConfiguration(root)
	if err == nil && cmp.Or(cfg.Suggestions.Provider, localProvider) != localProvider {
		err = fmt.Errorf("BLOCKED: unknown suggestions.provider %q; only %q exists and no project data leaves this machine", cfg.Suggestions.Provider, localProvider)
	}
	return root, cfg, err
}

type indexedTest struct {
	localTest
	name, body map[string]string
}

type testIndex struct {
	tests  []indexedTest
	weight func(word string) float64
}

func indexTests(inventory []localTest) testIndex {
	index := testIndex{tests: make([]indexedTest, 0, len(inventory))}
	frequency := map[string]int{}
	for _, test := range inventory {
		item := indexedTest{test, words(test.label), words(test.body)}
		for word := range item.name {
			frequency[word]++
		}
		for word := range item.body {
			if item.name[word] == "" {
				frequency[word]++
			}
		}
		index.tests = append(index.tests, item)
	}
	total := float64(len(inventory))
	index.weight = func(word string) float64 {
		// A word of most tests, such as the package name, tells none apart.
		if len(inventory) >= 10 && 2*frequency[word] > len(inventory) {
			return 0
		}
		return math.Log(1 + total/float64(max(1, frequency[word])))
	}
	return index
}

// rank scores every test against the words of a criterion, best first. Rare
// words count more, and words in the test name count more than in its source.
// A test that names the criterion ID gets the highest score.
func (index testIndex) rank(item RequirementDetails, criterion CriterionDetails) []SuggestedTest {
	specific := words(criterion.Title + " " + criterion.Body)
	general := words(item.Title)
	wanted := map[string]float64{}
	total := 0.0
	for word := range general {
		wanted[word] = titleWeight * index.weight(word)
	}
	for word := range specific {
		wanted[word] = index.weight(word)
	}
	maps.DeleteFunc(wanted, func(_ string, weight float64) bool { return weight == 0 })
	written := func(word string) string { return cmp.Or(specific[word], general[word]) }
	// Sum in a fixed order, so equal inputs always give equal scores.
	ordered := make([]string, 0, len(wanted))
	for word := range wanted {
		ordered = append(ordered, word)
	}
	slices.SortFunc(ordered, func(a, b string) int { return cmp.Or(cmp.Compare(wanted[b], wanted[a]), cmp.Compare(a, b)) })
	for _, word := range ordered {
		total += wanted[word]
	}
	content := fingerprint([]string{item.Title, criterion.Title, criterion.Body})
	suggestions := []SuggestedTest{}
	for _, test := range index.tests {
		suggestion := SuggestedTest{Provider: localProvider, Selector: test.Selector, Source: test.Source, Profiles: test.Profiles, Criterion: content}
		if mentions(test.label, criterion.ID) || mentions(test.localTest.body, criterion.ID) {
			suggestion.Score, suggestion.Rationale = 100, "the test names "+criterion.ID
			suggestions = append(suggestions, suggestion)
			continue
		}
		score := 0.0
		var inName, inBody []string
		for _, word := range ordered {
			switch {
			case test.name[word] != "":
				score += wanted[word]
				inName = append(inName, written(word))
			case test.body[word] != "":
				score += wanted[word] * bodyWeight
				inBody = append(inBody, written(word))
			}
		}
		if total == 0 || len(inName) == 0 || len(inName)+len(inBody) < min(2, len(ordered)) {
			continue
		}
		suggestion.Score = min(99, int(100*score/total))
		if suggestion.Score < minimumSuggestionScore {
			continue
		}
		suggestion.Rationale = "name shares " + listWords(inName)
		if len(inBody) != 0 {
			suggestion.Rationale += "; source shares " + listWords(inBody)
		}
		suggestions = append(suggestions, suggestion)
	}
	slices.SortStableFunc(suggestions, func(a, b SuggestedTest) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Selector, b.Selector))
	})
	return suggestions
}

func listWords(list []string) string {
	const shown = 6
	if len(list) > shown {
		return fmt.Sprintf("%s and %d more", strings.Join(list[:shown], ", "), len(list)-shown)
	}
	return strings.Join(list, ", ")
}

// mentions reports whether text holds the ID on its own, not inside a longer one.
func mentions(text, id string) bool {
	if len(id) < 4 || !strings.ContainsFunc(id, unicode.IsDigit) {
		return false
	}
	for {
		before, after, ok := strings.Cut(text, id)
		if !ok {
			return false
		}
		previous, _ := utf8.DecodeLastRuneInString(before)
		next, _ := utf8.DecodeRuneInString(strings.TrimPrefix(after, "-"))
		joined := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
		if !joined(previous) && previous != '-' && !joined(next) {
			return true
		}
		text = after
	}
}

var commonWords = func() map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(`a an and any are as at be been but by can does for from given has have if in into is it its no not of on only
		or shall should so than that the their then there they this to was were when where which while will with without must may
		test testing func def return err error nil none true false assert self expect import
		el la los las un una unos unas y o de del que en con por para se su sus al es son como cuando dado entonces debe sin no lo
		requirement scenario criterion user system`) {
		set[stem(word)] = true
	}
	return set
}()

// words splits prose, snake_case and camelCase, and maps each normalized word
// to the first form in which it appears.
func words(text string) map[string]string {
	set := map[string]string{}
	runes := []rune(text)
	start := 0
	flush := func(end int) {
		if end-start > 1 {
			form := strings.ToLower(string(runes[start:end]))
			if word := stem(form); !commonWords[word] && set[word] == "" {
				set[word] = form
			}
		}
	}
	for i, r := range runes {
		switch {
		case !unicode.IsLetter(r):
			flush(i)
			start = i + 1
		case i > start && unicode.IsUpper(r) && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])):
			flush(i)
			start = i
		}
	}
	flush(len(runes))
	return set
}

// stem removes common English endings, so that "expired" matches "expires".
func stem(word string) string {
	for _, suffix := range []string{"ations", "ation", "ings", "ing", "ied", "ies", "ed", "es", "s", "e", "y"} {
		if base, ok := strings.CutSuffix(word, suffix); ok && len([]rune(base)) >= 3 && !strings.HasSuffix(word, "ss") {
			if len(base) > 3 && base[len(base)-1] == base[len(base)-2] && (suffix == "ed" || suffix == "ing") && base[len(base)-1] != 's' && base[len(base)-1] != 'l' {
				base = base[:len(base)-1]
			}
			return base
		}
	}
	return word
}

type dismissal struct{ requirement, criterion, selector, content string }

func dismissedSuggestions(ctx context.Context, root string, cfg configuration) (map[dismissal]bool, error) {
	db, err := openReadOnlyDatabase(root, cfg.Storage.Database)
	if err != nil {
		return nil, fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	set := map[dismissal]bool{}
	return set, databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil || version < 12 {
			return err
		}
		requests, err := readRequests(ctx, conn, "WHERE kind = ? AND state = ?", RequestKindSuggestion, RequestRejected)
		for _, item := range requests {
			if item.Suggestion != nil {
				set[dismissal{item.Requirement, item.Criterion, item.Suggestion.Selector, item.Suggestion.Criterion}] = true
			}
		}
		return err
	})
}

// SuggestionPlan is one suggestion with the mapping change that accepts it.
type SuggestionPlan struct {
	Suggestion SuggestedTest
	request    RequestPlan
}

// PrepareSuggestion resolves a listed suggestion for review. A selector that
// the provider does not suggest for the criterion is rejected.
func PrepareSuggestion(ctx context.Context, root, requirement, criterion, selector string) (SuggestionPlan, error) {
	listed, err := SuggestTests(ctx, root, SuggestionFilter{requirement, criterion, math.MaxInt})
	if err != nil {
		return SuggestionPlan{}, err
	}
	if len(listed) != 1 {
		return SuggestionPlan{}, fmt.Errorf("criterion %q already has tests or is configured for manual review", criterion)
	}
	position := slices.IndexFunc(listed[0].Suggestions, func(item SuggestedTest) bool { return item.Selector == selector })
	if position < 0 {
		return SuggestionPlan{}, fmt.Errorf("%q is not a current suggestion for criterion %q", selector, criterion)
	}
	suggestion := listed[0].Suggestions[position]
	root, _, err = suggestionConfiguration(root)
	if err != nil {
		return SuggestionPlan{}, err
	}
	revision, err := headRevision(ctx, root)
	if err != nil {
		return SuggestionPlan{}, err
	}
	request := AgentRequest{Kind: RequestKindSuggestion, State: RequestPending, Revision: revision, Requirement: requirement, Criterion: criterion,
		Reason: suggestion.Rationale, Client: "vt suggest", RequestPayload: RequestPayload{Mapping: &ProposedMapping{Tests: []string{selector}}, Suggestion: &suggestion}}
	plan, err := prepareMapping(ctx, root, request)
	return SuggestionPlan{suggestion, plan}, err
}

// Diff shows the exact change that accepting the suggestion makes.
func (plan SuggestionPlan) Diff() string { return plan.request.MappingDiff() }

// Approval binds a decision to the commit, criterion, selector and mapping change.
func (plan SuggestionPlan) Approval() string {
	request := plan.request.Request
	return fingerprint([]string{"suggestion", plan.request.root, request.Revision, request.Requirement, request.Criterion,
		plan.Suggestion.Selector, plan.Suggestion.Criterion, plan.request.Approval()})
}

// Accept records the decision and links the test. It supplies no evidence:
// only a later approved verification does.
func (plan *SuggestionPlan) Accept(ctx context.Context, approval string) (AgentRequest, error) {
	if approval == "" || approval != plan.Approval() {
		return AgentRequest{}, errors.New("BLOCKED: approval does not match the suggestion; review it again without --approve")
	}
	if err := plan.record(ctx); err != nil {
		return AgentRequest{}, err
	}
	return plan.request.ApplyMapping(ctx, plan.request.Approval())
}

// Dismiss records that the test does not verify the criterion. It is not
// suggested again until the text of the criterion changes.
func (plan *SuggestionPlan) Dismiss(ctx context.Context) (AgentRequest, error) {
	if err := plan.record(ctx); err != nil {
		return AgentRequest{}, err
	}
	if err := RejectRequest(ctx, plan.request.root, plan.request.Request.ID); err != nil {
		return AgentRequest{}, err
	}
	return ReadAgentRequest(ctx, plan.request.root, plan.request.Request.ID)
}

func (plan *SuggestionPlan) record(ctx context.Context) error {
	return recordRequest(ctx, plan.request.root, plan.request.cfg, &plan.request.Request)
}
