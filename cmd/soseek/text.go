package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/passage"
)

// The text view is what a person or an agent reads. Everything that only a
// program needs stays in --json: a field name repeated for each result costs as
// much context as the text it labels.
const (
	// These count a Chinese or Japanese character twice: it says more than a letter
	// and takes up several times the context.
	aboutChars    = 2400 // one page, read for a question
	pageChars     = 6000 // one page, read without a question
	researchChars = 600  // each source of a research run
	searchChars   = 500  // each of the first results of a search
	excerptsShown = 3    // the results after these show title and address
	shownResults  = 5
)

func (a *app) textResult(result core.Result, o *options) {
	question := o.about
	if question == "" && len(result.Queries) > 0 {
		question = result.Queries[0].Query
	}
	shown := ""
	switch {
	case result.Operation == "answer" && result.Answer != "":
		fmt.Fprintln(a.out, a.clean(strings.TrimSpace(result.Answer)))
		fmt.Fprintln(a.out)
		for _, source := range result.Results {
			if strings.Contains(result.Answer, "["+source.ID+"]") {
				a.sourceLine(source, true)
			}
		}
	case result.Operation == "read":
		for _, source := range result.Results {
			a.sourceLine(source, false)
			a.page(result.RunID, source, o.about)
		}
	default:
		if result.Operation == "search" && result.Answer != "" {
			fmt.Fprintf(a.out, "%s\n\n", a.clean(strings.TrimSpace(result.Answer)))
		}
		sources := result.Results
		search := result.Operation == "search"
		if search && o.limit == 0 && len(sources) > shownResults {
			sources = sources[:shownResults]
		}
		for i, source := range sources {
			text := source.Content
			if text == "" {
				text = source.Snippet
			}
			switch {
			case search && i < excerptsShown:
				text = excerpt(text, question, searchChars)
			case search:
				text = ""
			default:
				text = excerpt(text, question, researchChars)
			}
			a.sourceLine(source, text == "")
			if text != "" {
				fmt.Fprintf(a.out, "%s\n\n", a.clean(text))
			}
		}
		if len(sources) < len(result.Results) {
			shown = fmt.Sprintf("%d of %d results · ", len(sources), len(result.Results))
		}
	}
	for _, gap := range result.Gaps {
		fmt.Fprintln(a.err, "Not covered:", a.clean(gap))
	}
	if len(result.Forgotten) > 0 {
		for _, warning := range result.Warnings {
			if strings.HasPrefix(warning, "Results from ") {
				fmt.Fprintln(a.err, a.clean(warning))
			}
		}
	}
	if len(result.OtherServices) > 0 {
		notes := []string{}
		for _, other := range result.OtherServices {
			notes = append(notes, other.Provider+" ("+other.About+")")
		}
		use := "Use --provider NAME to search one of them."
		if len(notes) == 1 {
			use = "Use --provider " + result.OtherServices[0].Provider + " to search it."
		}
		fmt.Fprintln(a.err, a.clean("Also available: "+strings.Join(notes, ", ")+". "+use))
	}
	services := answeredBy(result)
	if result.Status == "succeeded" && len(services) > 0 {
		for _, attempt := range result.Attempts {
			if attempt.Error != nil && attempt.Operation == result.Operation {
				fmt.Fprintln(a.err, a.clean(fmt.Sprintf("%s failed (%s); %s answered instead", attempt.Provider, attempt.Error.Code, strings.Join(services, ", "))))
			}
		}
	}
	if result.Status != "succeeded" {
		reported := false
		for _, attempt := range result.Attempts {
			if attempt.Error != nil {
				reported = true
				fmt.Fprintln(a.err, a.clean(fmt.Sprintf("%s %s failed: %s", attempt.Provider, attempt.Operation, attempt.Error.Error())))
			}
		}
		if !reported {
			for _, warning := range result.Warnings {
				fmt.Fprintln(a.err, a.clean(warning))
			}
		}
	}
	if result.Operation == "search" && len(services) > 0 {
		if shown == "" {
			shown = fmt.Sprintf("%d results · ", len(result.Results))
		}
		from := " from " + strings.Join(services, ", ")
		if shown = strings.Replace(shown, " results", " results"+from, 1); len(result.Results) == 1 {
			shown = "1 result" + from + " · "
		}
	}
	if result.Operation == "answer" {
		shown = searchedWith(result)
	}
	if result.Operation == "search" && result.Status == "succeeded" {
		// A search saves no page to come back to, so its ID is left to --json.
		fmt.Fprintf(a.err, "%s%s\n", shown, spent(result))
		return
	}
	fmt.Fprintf(a.err, "%s%s · %s · %s\n", shown, a.clean(result.RunID), result.Status, spent(result))
}

// searchedWith names the services behind an answer when several were asked at
// the same time, and the ones that did not take part.
func searchedWith(result core.Result) string {
	for _, query := range result.Queries {
		if len(query.Providers) < 2 {
			continue
		}
		var took, missing []string
		for _, name := range query.Providers {
			answered := false
			for _, attempt := range result.Attempts {
				answered = answered || (attempt.Provider == name && attempt.Operation == "search" && attempt.Status == "succeeded")
			}
			if answered {
				took = append(took, name)
			} else {
				missing = append(missing, name)
			}
		}
		if len(took) == 0 {
			return ""
		}
		line := "searched with " + strings.Join(took, ", ")
		if len(missing) > 0 {
			line += " (no answer from " + strings.Join(missing, ", ") + ")"
		}
		return line + " · "
	}
	return ""
}

// answeredBy lists the services that returned something, in the order asked.
func answeredBy(result core.Result) []string {
	var names []string
	for _, attempt := range result.Attempts {
		if attempt.Operation == result.Operation && attempt.Status == "succeeded" && !containsString(names, attempt.Provider) {
			names = append(names, attempt.Provider)
		}
	}
	return names
}

func (a *app) sourceLine(source core.Source, inline bool) {
	title := strings.Join(strings.Fields(source.Title), " ")
	if runes := []rune(title); len(runes) > 120 {
		title = string(runes[:120]) + "…"
	}
	if day, _, ok := strings.Cut(source.PublishedAt, "T"); ok || len(day) == 10 {
		title += " (" + day + ")"
	}
	if len(source.FoundBy) > 1 {
		title += " · found by " + strings.Join(source.FoundBy, ", ")
	}
	separator := "\n"
	if inline || title == "" {
		separator = " "
	}
	if title == "" {
		separator = ""
	}
	fmt.Fprintf(a.out, "[%s] %s%s%s\n", a.clean(source.ID), a.clean(title), separator, a.clean(readableURL(source.URL)))
}

// page prints what answers the question, or the beginning of the page with the
// titles of what follows. Both say how to get the rest from storage.
func (a *app) page(runID string, source core.Source, about string) {
	content := source.Content
	if content == "" {
		content = source.Snippet
	}
	runes := []rune(content)
	if source.Truncated {
		defer fmt.Fprintln(a.err, "This page is longer than soseek keeps, so its end was not searched or shown.")
	}
	if about != "" {
		if found := passage.Select(content, about, fit(content, aboutChars)); found != nil {
			heading := ""
			for i, p := range found {
				if p.Heading != heading && p.Heading != "" {
					fmt.Fprintf(a.out, "\n## %s\n", a.clean(p.Heading))
				} else if i == 0 || !strings.HasSuffix(found[i-1].Text, "|") || !strings.HasPrefix(p.Text, "|") { // rows of a table stay together
					fmt.Fprintln(a.out)
				}
				heading = p.Heading
				fmt.Fprintln(a.out, a.clean(p.Text))
			}
			if more := passage.Sections(content, about, found, 300); len(more) > 0 {
				fmt.Fprintf(a.out, "\nRelated sections: %s\n", a.clean(strings.Join(more, "; ")))
			}
			return
		}
		fmt.Fprintln(a.err, "Nothing on this page matches the question; showing its beginning.")
	}
	end := min(len(runes), fit(content, pageChars))
	fmt.Fprintf(a.out, "\n%s\n", a.clean(strings.TrimSpace(string(runes[:end]))))
	if end < len(runes) {
		if titles := passage.Outline(content, end, 400); len(titles) > 0 {
			fmt.Fprintf(a.out, "\nSections that follow: %s\n", a.clean(strings.Join(titles, "; ")))
		}
		fmt.Fprintf(a.err, "%d of %d characters. For the rest: soseek runs source %s %s --about \"QUESTION\"\n", end, len(runes), a.clean(runID), a.clean(source.ID))
	}
}

// fit turns a limit into the number of characters of this text.
func fit(text string, limit int) int {
	all, wide := 0, 0
	for _, r := range text {
		all++
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			wide++
		}
	}
	return limit * all / max(1, all+wide)
}

var encoded = regexp.MustCompile(`(?:%[89A-Fa-f][0-9A-Fa-f])+`)

// readableURL writes characters such as 京 as they are. Encoded, each of them takes
// nine. The address still works everywhere.
func readableURL(address string) string {
	return encoded.ReplaceAllStringFunc(address, func(s string) string {
		text, err := url.PathUnescape(s)
		if err != nil || !utf8.ValidString(text) || strings.ContainsFunc(text, func(r rune) bool { return !unicode.IsGraphic(r) || unicode.IsSpace(r) }) {
			return s
		}
		return text
	})
}

// Services join highlights with dots in several ways.
var joints = regexp.MustCompile(`(?:\s*(?:\.\.\.|…)\s*)+`)

func excerpt(text, question string, limit int) string {
	text = strings.Trim(joints.ReplaceAllString(text, "\n\n"), " \n")
	limit = fit(text, limit)
	if runes := []rune(text); len(runes) > limit {
		found := passage.Select(text, question, limit)
		if found == nil {
			return compactLines(string(runes[:limit])) + "…"
		}
		parts := []string{}
		for _, p := range found {
			parts = append(parts, p.Text)
		}
		text = strings.Join(parts, " … ")
	}
	return compactLines(text)
}

// compactLines removes blank lines. The words stay as they were.
func compactLines(text string) string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// sourceAbout searches a saved page. It makes no paid request.
func (a *app) sourceAbout(ctx context.Context, c *client.Client, runID, sourceID, about string) (int, error) {
	result, err := c.Result(ctx, runID)
	if err != nil {
		return errorCode(err), runError(err, runID)
	}
	for _, source := range result.Results {
		if source.ID != sourceID {
			continue
		}
		if a.json {
			content := source.Content
			if content == "" {
				content = source.Snippet
			}
			found := passage.Select(content, about, aboutChars)
			return 0, a.emit(map[string]any{"run_id": runID, "source_id": sourceID, "url": source.URL, "passages": found, "related_sections": passage.Sections(content, about, found, 500), "total_chars": len([]rune(content))})
		}
		a.sourceLine(source, false)
		a.page(runID, source, about)
		return 0, nil
	}
	return 4, runError(core.E("not_found", "source is not present in this run"), runID)
}

// aboutView replaces page text in the JSON view with the related passages.
func aboutView(view map[string]any, result core.Result, about string) map[string]any {
	contents := map[string]string{}
	for _, source := range result.Results {
		contents[source.ID] = source.Content
	}
	sources, _ := view["results"].([]any)
	for _, item := range sources {
		entry, _ := item.(map[string]any)
		id, _ := entry["source_id"].(string)
		content := contents[id]
		if entry == nil || content == "" {
			continue
		}
		if found := passage.Select(content, about, aboutChars); found != nil {
			delete(entry, "content")
			delete(entry, "content_truncated")
			entry["evidence_type"] = "passages"
			entry["passages"] = found
			entry["total_chars"] = len([]rune(content))
			if more := passage.Sections(content, about, found, 500); len(more) > 0 {
				entry["related_sections"] = more
			}
		}
	}
	return view
}
