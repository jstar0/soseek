package store

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/jstar0/soseek/internal/core"
)

// Drop is one website in the picture of a result: how much of the result rests
// on it, and which other websites back the same thing.
type Drop struct {
	Site    string   `json:"site"`
	Weight  float64  `json:"weight"`
	Sources []string `json:"sources,omitempty"`
	With    []int    `json:"with,omitempty"`
}

const (
	maxDrops   = 8
	alike      = 0.25 // share of common words from which two excerpts say something similar
	compareLen = 2000
)

var citedTogether = regexp.MustCompile(`\[S\d+\](?:[\s,;，、；]*\[S\d+\])*`)
var citedOne = regexp.MustCompile(`S\d+`)

// drops describes a result by its websites. In a written answer a website counts
// once for each statement it backs, and websites cited for the same statement
// belong together. Without an answer the order of the results decides, and
// websites belong together when their excerpts use the same words.
func drops(query, answer string, results []core.Source) []Drop {
	out, at := []Drop{}, map[string]int{}
	owner := map[string]int{} // source ID to its website
	words := []map[string]bool{}
	asked := wordsOf(query) // every result repeats these, so they show nothing
	for i, source := range results {
		site := siteOf(source.URL)
		if site == "" {
			continue
		}
		n, seen := at[site]
		if !seen {
			n = len(out)
			at[site], out, words = n, append(out, Drop{Site: site}), append(words, map[string]bool{})
		}
		out[n].Weight += 1 / math.Pow(float64(i+1), 0.7)
		if source.ID != "" {
			owner[source.ID] = n
			out[n].Sources = append(out[n].Sources, source.ID)
		}
		for word := range wordsOf(source.Title + " " + source.Snippet + " " + clip(source.Content, compareLen)) {
			if !asked[word] {
				words[n][word] = true
			}
		}
	}
	cited := make([]float64, len(out))
	together := map[[2]int]bool{}
	written := false // the answer cites something
	for _, group := range citedTogether.FindAllString(answer, -1) {
		sites := map[int]bool{}
		for _, id := range citedOne.FindAllString(group, -1) {
			if n, ok := owner[id]; ok {
				sites[n] = true
			}
		}
		for a := range sites {
			cited[a]++
			written = true
			for b := range sites {
				if a < b {
					together[[2]int{a, b}] = true
				}
			}
		}
	}
	if written {
		for i := range out {
			out[i].Weight = cited[i]
		}
	} else {
		for a := range out {
			best, share := -1, alike
			for b := range out {
				if a != b {
					if v := common(words[a], words[b]); v >= share {
						best, share = b, v
					}
				}
			}
			if best >= 0 {
				together[[2]int{min(a, best), max(a, best)}] = true
			}
		}
	}
	return largest(out, together)
}

// largest keeps the websites that matter most and renumbers their links.
func largest(all []Drop, together map[[2]int]bool) []Drop {
	order := []int{}
	for i, d := range all {
		if d.Weight > 0 {
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return all[order[a]].Weight > all[order[b]].Weight })
	order = order[:min(len(order), maxDrops)]
	place, out := map[int]int{}, []Drop{}
	for i, old := range order {
		place[old] = i
		d := all[old]
		d.Weight = math.Round(d.Weight*100) / 100
		out = append(out, d)
	}
	for pair := range together {
		a, okA := place[pair[0]]
		b, okB := place[pair[1]]
		if okA && okB {
			out[min(a, b)].With = append(out[min(a, b)].With, max(a, b))
		}
	}
	for i := range out {
		sort.Ints(out[i].With)
	}
	return out
}

func siteOf(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func clip(text string, n int) string {
	if len(text) > n {
		return strings.ToValidUTF8(text[:n], "")
	}
	return text
}

// wordsOf returns the longer words of a text, and pairs of characters where
// words are not separated by spaces.
func wordsOf(text string) map[string]bool {
	out := map[string]bool{}
	var word []rune
	var last rune
	flush := func() {
		if len(word) >= 4 {
			out[string(word)] = true
		}
		word = word[:0]
	}
	for _, r := range strings.ToLower(text) {
		wide := unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
		if wide {
			flush()
			if last != 0 {
				out[string([]rune{last, r})] = true
			}
			last = r
			continue
		}
		last = 0
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word = append(word, r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func common(a, b map[string]bool) float64 {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(a) < 4 {
		return 0
	}
	n := 0
	for word := range a {
		if b[word] {
			n++
		}
	}
	return float64(n) / float64(len(a))
}

// RunDrops describes one task, also while it is still looking.
func (s *Store) RunDrops(ctx context.Context, id string) ([]Drop, error) {
	list, err := s.dropsOf(ctx, []any{id})
	if out := list[id]; out != nil {
		return out, err
	}
	return []Drop{}, err
}

func (s *Store) dropsOf(ctx context.Context, ids []any) (map[string][]Drop, error) {
	out := map[string][]Drop{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.read.QueryContext(ctx, `SELECT id,COALESCE(json_extract(request,'$.query'),''),COALESCE(result,checkpoint,'') FROM runs WHERE expired=0 AND id IN (?`+strings.Repeat(",?", len(ids)-1)+`)`, ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, query, data string
		if err = rows.Scan(&id, &query, &data); err != nil {
			return nil, err
		}
		var found struct {
			Answer  string        `json:"answer"`
			Results []core.Source `json:"results"`
		}
		if data == "" || json.Unmarshal([]byte(data), &found) != nil {
			continue
		}
		out[id] = drops(query, found.Answer, found.Results)
	}
	return out, rows.Err()
}
