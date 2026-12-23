// Package passage picks the parts of a page that relate to a question. It uses
// term statistics from the page itself, so it needs no model, no network and no
// knowledge about particular sites, topics or languages.
package passage

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Passage is an unmodified span. Offsets count Unicode code points.
type Passage struct {
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Heading string `json:"heading,omitempty"`
	Text    string `json:"text"`
}

const leadChars = 60

type block struct {
	start, end int
	heading    string
	isHeading  bool
	terms      map[string]float64
	lead       map[string]float64 // terms at the very start, where a block names its subject
	length     float64
}

// Select returns the passages most related to the question, in page order, with
// at most limit characters in total. It returns nil when nothing relates, which
// is different from the page being irrelevant to read in full.
func Select(text, question string, limit int) []Passage {
	runes := []rune(text)
	wanted := terms(question)
	if limit <= 0 || len(wanted) == 0 || len(runes) == 0 {
		return nil
	}
	if len(runes) <= limit {
		return []Passage{{Start: 0, End: len(runes), Text: text}}
	}
	// Small enough that several blocks fit, large enough to stay readable.
	blocks := split(runes, max(120, min(700, limit/3)))
	frequency := map[string]int{}
	total := 0.0
	for i := range blocks {
		b := &blocks[i]
		b.terms = map[string]float64{}
		for term, n := range count(string(runes[b.start:b.end])) {
			if _, ok := wanted[term]; ok {
				b.terms[term] = n
				frequency[term]++
			}
			b.length += n
		}
		b.lead = terms(string(runes[b.start:min(b.end, b.start+leadChars)]))
		// A section title describes the text below it.
		for term := range terms(b.heading) {
			if _, ok := wanted[term]; ok && b.terms[term] == 0 && !b.isHeading {
				b.terms[term] = 0.5
			}
		}
		total += b.length
	}
	average := math.Max(1, total/float64(len(blocks)))
	covered := map[string]float64{}
	// Repeating a term already shown is worth less than showing a new one, so a
	// question with several parts gets a passage for each part.
	gain := func(b block) float64 {
		sum := 0.0
		for term, n := range b.terms {
			df := float64(frequency[term])
			idf := math.Log(1 + (float64(len(blocks))-df+0.5)/(df+0.5))
			tf := n * 2.2 / (n + 1.2*(0.25+0.75*b.length/average))
			if b.lead[term] > 0 {
				tf *= 1.6
			}
			sum += idf * tf / (1 + 2*covered[term])
		}
		return sum
	}
	chosen := map[int]bool{}
	used := 0
	best := 0.0
	for len(chosen) < len(blocks) {
		pick, score := -1, 0.0
		for i, b := range blocks {
			if chosen[i] || b.isHeading || used+b.end-b.start > limit {
				continue
			}
			if g := gain(b); g > score {
				pick, score = i, g
			}
		}
		// Weakly related text is left out, unless it introduces a distinctive
		// part of the question that nothing so far has explained.
		if pick < 0 || score < best*0.1 || (score < best*0.35 && !introduces(blocks[pick], covered, frequency, len(blocks))) {
			break
		}
		best = math.Max(best, score)
		chosen[pick] = true
		used += blocks[pick].end - blocks[pick].start
		for term := range blocks[pick].terms {
			if blocks[pick].lead[term] > 0 {
				covered[term]++
			} else {
				covered[term] += 0.3 // mentioned, not explained
			}
		}
	}
	if len(chosen) == 0 {
		return nil
	}
	order := []int{}
	for i := range chosen {
		order = append(order, i)
	}
	sort.Ints(order)
	out := []Passage{}
	for _, i := range order {
		b := blocks[i]
		if n := len(out); n > 0 && out[n-1].End == b.start && out[n-1].Heading == b.heading {
			out[n-1].End = b.end
			out[n-1].Text = string(runes[out[n-1].Start:b.end])
			continue
		}
		out = append(out, Passage{Start: b.start, End: b.end, Heading: b.heading, Text: string(runes[b.start:b.end])})
	}
	for i := range out {
		out[i].Text = strings.TrimSpace(out[i].Text)
	}
	return out
}

// Outline lists section titles after an offset, so a reader of the beginning of
// a page can see what else it holds.
func Outline(text string, after, limit int) []string {
	out := []string{}
	used := 0
	for _, b := range split([]rune(text), 700) {
		if !b.isHeading || b.start < after {
			continue
		}
		if used += len([]rune(b.heading)); used > limit {
			break
		}
		out = append(out, b.heading)
	}
	return out
}

func introduces(b block, covered map[string]float64, frequency map[string]int, blocks int) bool {
	for term := range b.lead {
		if n := frequency[term]; n > 0 && n*8 <= blocks && covered[term] < 1 {
			return true
		}
	}
	return false
}

// Sections lists titles that share a word with the question and are not already
// shown. A question that asks for a list is often answered by the titles alone.
func Sections(text, question string, shown []Passage, limit int) []string {
	wanted := terms(question)
	seen := map[string]bool{}
	for _, p := range shown {
		seen[p.Heading] = true
	}
	out := []string{}
	used := 0
	for _, title := range Outline(text, 0, math.MaxInt) {
		if seen[title] {
			continue
		}
		for term := range terms(title) {
			if _, ok := wanted[term]; ok {
				if used += len([]rune(title)); used > limit {
					return out
				}
				out = append(out, title)
				seen[title] = true
				break
			}
		}
	}
	return out
}

// split cuts at blank lines and headings, joins short neighbours and divides long
// paragraphs at sentence or line ends.
func split(runes []rune, size int) []block {
	blocks := []block{}
	heading := ""
	add := func(start, end int) {
		for start < end && unicode.IsSpace(runes[start]) {
			start++
		}
		for end > start && unicode.IsSpace(runes[end-1]) {
			end--
		}
		for start < end {
			stop := end
			if end-start > size {
				stop = start + size
				for i := stop; i > start+size/2; i-- {
					if runes[i-1] == '\n' || strings.ContainsRune("。！？", runes[i-1]) || (strings.ContainsRune(".!?;", runes[i-1]) && unicode.IsSpace(runes[i])) {
						stop = i
						break
					}
				}
			}
			if n := len(blocks); n > 0 && !blocks[n-1].isHeading && blocks[n-1].heading == heading && stop-blocks[n-1].start <= size/2 {
				blocks[n-1].end = stop
			} else {
				blocks = append(blocks, block{start: start, end: stop, heading: heading})
			}
			start = stop
		}
	}
	start := 0
	for i := 0; i < len(runes); {
		end := i
		for end < len(runes) && runes[end] != '\n' {
			end++
		}
		line := strings.TrimSpace(string(runes[i:end]))
		next := min(end+1, len(runes))
		switch {
		case line == "":
			add(start, i)
			start = next
		case strings.HasPrefix(line, "#") && strings.HasPrefix(strings.TrimLeft(line, "#"), " "):
			add(start, i)
			heading = strings.TrimSpace(strings.TrimLeft(line, "#"))
			blocks = append(blocks, block{start: i, end: end, heading: heading, isHeading: true})
			start = next
		}
		i = next
	}
	add(start, len(runes))
	return blocks
}

func terms(text string) map[string]float64 { return count(text) }

// count splits words at anything that is not a letter or digit, and also keeps
// identifiers such as max_connections or crypto/mldsa whole, because an exact
// identifier says more than its parts. Scripts written without spaces are
// counted in overlapping pairs.
func count(text string) map[string]float64 {
	out := map[string]float64{}
	var word, whole []rune
	var previous rune
	flushWord := func() {
		if len(word) > 1 || (len(word) == 1 && unicode.IsDigit(word[0])) {
			out[stem(string(word))]++
		}
		word = word[:0]
	}
	flushWhole := func() {
		flushWord()
		name := strings.Trim(string(whole), "_-./")
		if strings.ContainsAny(name, "_-./") {
			out[name]++
		}
		whole = whole[:0]
	}
	for _, r := range text {
		r = unicode.ToLower(r)
		if unspaced(r) {
			flushWhole()
			if unspaced(previous) {
				out[string([]rune{previous, r})]++
			}
			previous = r
			continue
		}
		previous = r
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			word = append(word, r)
			whole = append(whole, r)
		case strings.ContainsRune("_-./", r) && len(whole) > 0:
			flushWord()
			whole = append(whole, r)
		default:
			flushWhole()
		}
	}
	flushWhole()
	return out
}

func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
}

// stem folds a plural into its singular; anything stronger is language specific.
func stem(word string) string {
	if len(word) > 3 && strings.HasSuffix(word, "s") && !strings.HasSuffix(word, "ss") {
		return word[:len(word)-1]
	}
	return word
}
