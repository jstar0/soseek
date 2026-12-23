package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jstar0/soseek/internal/client"
	"github.com/jstar0/soseek/internal/core"
	"github.com/jstar0/soseek/internal/passage"
)

// The text view is what a person or an agent reads. Everything that only a
// program needs stays in --json: a field name repeated for each result costs as
// much context as the text it labels.
const (
	aboutChars     = 2400 // one page, read for a question
	pageChars      = 6000 // one page, read without a question
	researchChars  = 700  // each source of a research run
	topExcerpt     = 420  // the first results of a search
	lowerExcerpt   = 200  // the others
	topExcerptRank = 3
	shownResults   = 5
)

func (a *app) textResult(result core.Result, o *options) {
	question := o.about
	if question == "" && len(result.Queries) > 0 {
		question = result.Queries[0].Query
	}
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
		for i, source := range result.Results {
			if result.Operation == "search" && o.limit == 0 && i == shownResults {
				fmt.Fprintf(a.err, "%d lower-ranked results not shown; use --limit %d to see them.\n", len(result.Results)-i, len(result.Results))
				break
			}
			limit := lowerExcerpt
			if i < topExcerptRank {
				limit = topExcerpt
			}
			text := source.Snippet
			if result.Operation != "search" {
				limit = researchChars
				if source.Content != "" {
					text = source.Content
				}
			} else if text == "" {
				text = source.Content
			}
			a.sourceLine(source, false)
			if text = excerpt(text, question, limit); text != "" {
				fmt.Fprintln(a.out, a.clean(text))
			}
			fmt.Fprintln(a.out)
		}
	}
	for _, gap := range result.Gaps {
		fmt.Fprintln(a.err, "Not covered:", a.clean(gap))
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
	fmt.Fprintf(a.err, "%s · %s · %s\n", a.clean(result.RunID), result.Status, cost(result.Usage))
}

func cost(u core.Usage) string {
	text := "$" + dollars(u.ReportedMicros+u.EstimatedMicros)
	if u.EstimatedMicros > 0 {
		text = "about " + text
	}
	if u.UnsettledAttempts > 0 {
		text += fmt.Sprintf(", up to $%s more not confirmed", dollars(u.ReservedMicros))
	}
	return text
}

func (a *app) sourceLine(source core.Source, inline bool) {
	title := strings.Join(strings.Fields(source.Title), " ")
	if runes := []rune(title); len(runes) > 120 {
		title = string(runes[:120]) + "…"
	}
	if day, _, ok := strings.Cut(source.PublishedAt, "T"); ok || len(day) == 10 {
		title += " (" + day + ")"
	}
	separator := "\n"
	if inline {
		separator = " "
	}
	fmt.Fprintf(a.out, "[%s] %s%s%s\n", a.clean(source.ID), a.clean(title), separator, a.clean(source.URL))
}

// page prints what answers the question, or the beginning of the page with the
// titles of what follows. Both say how to get the rest from storage.
func (a *app) page(runID string, source core.Source, about string) {
	content := source.Content
	if content == "" {
		content = source.Snippet
	}
	runes := []rune(content)
	if about != "" {
		if found := passage.Select(content, about, aboutChars); found != nil {
			heading := ""
			for _, p := range found {
				if p.Heading != heading && p.Heading != "" {
					fmt.Fprintf(a.out, "\n## %s\n", a.clean(p.Heading))
				} else {
					fmt.Fprintln(a.out)
				}
				heading = p.Heading
				fmt.Fprintln(a.out, a.clean(p.Text))
			}
			if more := passage.Sections(content, about, found, 500); len(more) > 0 {
				fmt.Fprintf(a.out, "\nRelated sections: %s\n", a.clean(strings.Join(more, "; ")))
			}
			return
		}
		fmt.Fprintln(a.err, "Nothing on this page matches the question; showing its beginning.")
	}
	end := min(len(runes), pageChars)
	fmt.Fprintf(a.out, "\n%s\n", a.clean(strings.TrimSpace(string(runes[:end]))))
	if end < len(runes) {
		if titles := passage.Outline(content, end, 400); len(titles) > 0 {
			fmt.Fprintf(a.out, "\nSections that follow: %s\n", a.clean(strings.Join(titles, "; ")))
		}
		fmt.Fprintf(a.err, "%d of %d characters. For the rest: soseek runs source %s %s --about \"QUESTION\"\n", end, len(runes), a.clean(runID), a.clean(source.ID))
	}
	if source.Truncated {
		fmt.Fprintln(a.err, "The page was longer than soseek stores, so its end is missing.")
	}
}

// Services join highlights with dots in several ways.
var joints = regexp.MustCompile(`(?:\s*(?:\.\.\.|…)\s*)+`)

func excerpt(text, question string, limit int) string {
	text = strings.Trim(joints.ReplaceAllString(text, "\n\n"), " \n")
	if len([]rune(text)) <= limit {
		return compactLines(text)
	}
	if found := passage.Select(text, question, limit); found != nil {
		parts := []string{}
		for _, p := range found {
			parts = append(parts, p.Text)
		}
		return compactLines(strings.Join(parts, " … "))
	}
	return compactLines(string([]rune(text)[:limit])) + "…"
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
