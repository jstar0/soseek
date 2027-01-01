// Package passage picks the parts of a page that relate to a question. It uses
// term statistics from the page itself, so it needs no model, no network and no
// knowledge about particular sites, topics or languages.
package passage

import (
	"math"
	"slices"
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

const (
	leadChars = 60
	fullChars = 300    // a shorter text, such as a row of a table, explains less
	joiners   = "_-./" // what holds the parts of a name together
)

type block struct {
	start, end int
	heading    string
	isHeading  bool
	first      bool   // directly below its heading
	table      int    // index of the row that names the columns, plus one
	caption    string // the name above the table
	terms      map[string]float64
	lead       map[string]float64 // terms at the very start, where a block names its subject
	length     float64
}

// Select returns the passages most related to the question, in page order, with
// at most limit characters in total. It returns nil when nothing relates, which
// is different from the page being irrelevant to read in full.
func Select(text, question string, limit int) []Passage {
	runes := []rune(text)
	wanted := subject(question)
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
		if b.first {
			for term := range terms(b.heading) {
				b.lead[term]++
			}
		}
		// A section title describes the text below it, and so does the name above a table.
		for term := range terms(b.heading + "\n" + b.caption) {
			if _, ok := wanted[term]; ok && b.terms[term] == 0 && !b.isHeading {
				b.terms[term] = 0.5
			}
		}
		total += b.length
	}
	// Where the page has a whole name, such as gc.auto, its parts say little.
	part := map[string]bool{}
	for name := range wanted {
		if frequency[name] > 0 && strings.ContainsAny(name, joiners) {
			for term := range terms(strings.Map(func(r rune) rune {
				if strings.ContainsRune(joiners, r) {
					return ' '
				}
				return r
			}, name)) {
				part[term] = true
			}
		}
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
			if part[term] {
				idf *= 0.2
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
		if n := blocks[pick].table - 1; n >= 0 && !chosen[n] && used+blocks[n].end-blocks[n].start <= limit {
			chosen[n] = true // a row means little without the names of its columns
			used += blocks[n].end - blocks[n].start
		}
		for term := range blocks[pick].terms {
			explained := math.Min(1, float64(blocks[pick].end-blocks[pick].start)/fullChars)
			if blocks[pick].lead[term] == 0 {
				explained *= 0.3 // only mentioned
			}
			covered[term] += explained
		}
	}
	out := []Passage{}
	for i, b := range blocks { // in page order
		if !chosen[i] {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Heading == b.heading && strings.Trim(string(runes[out[n-1].End:b.start]), "|-: \n") == "" {
			out[n-1].End = b.end
			continue
		}
		out = append(out, Passage{Start: b.start, End: b.end, Heading: b.heading})
	}
	for i := range out {
		out[i].Text = strings.TrimSpace(string(runes[out[i].Start:out[i].End]))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Relevance says how much of the question each text covers, from 0 to 1. A word
// that few of the texts have counts more than one that all of them have.
func Relevance(texts []string, question string) []float64 {
	out := make([]float64, len(texts))
	words := make([]map[string]float64, len(texts))
	for i, text := range texts {
		words[i] = terms(text)
	}
	all := 0.0
	for term := range terms(question) {
		having := 0.0
		for i := range texts {
			if words[i][term] > 0 {
				having++
			}
		}
		if having == 0 {
			continue
		}
		weight := math.Log(1 + (float64(len(texts))+0.5)/(having+0.5))
		all += weight
		for i := range texts {
			if words[i][term] > 0 {
				out[i] += weight
			}
		}
	}
	for i := range out {
		if all > 0 {
			out[i] /= all
		}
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
	if len(shown) == 1 && shown[0].Text == text {
		return nil // all of the page is shown
	}
	wanted := subject(question)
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

// level counts the # signs that a line starts with. A heading has text after them.
func level(line string) (int, bool) {
	rest := strings.TrimLeft(line, "#")
	return len(line) - len(rest), len(rest) < len(line) && strings.HasPrefix(rest, " ")
}

// hashComments reports a file, such as a configuration or a script, in which # starts
// a comment and not a heading: most of these lines directly follow each other.
func hashComments(text string) bool {
	all, adjacent, previous := 0, 0, 0
	for _, line := range strings.Split(text, "\n") {
		n, _ := level(strings.TrimSpace(line))
		if n > 0 {
			all++
			if n == previous {
				adjacent++
			}
		}
		previous = n
	}
	return all >= 4 && adjacent*2 > all
}

// names reports a short line that is not a sentence, such as an option of a command
// in a manual. It belongs to the text below it.
func names(text []rune) bool {
	last := text[len(text)-1]
	return len(text) <= leadChars && last != '|' && !slices.Contains(text, '\n') && !strings.ContainsRune(".!?;,。！？；，", last) &&
		slices.ContainsFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

// split cuts at blank lines and headings, joins short neighbours and divides long
// paragraphs at sentence or line ends.
func split(runes []rune, size int) []block {
	blocks := []block{}
	heading, caption, first, table := "", "", false, 0
	name := -1 // where the last paragraph starts, if it can name the next one
	add := func(start, end int) {
		for start < end && unicode.IsSpace(runes[start]) {
			start++
		}
		for end > start && unicode.IsSpace(runes[end-1]) {
			end--
		}
		if start == end {
			return
		}
		join := true
		if names(runes[start:end]) {
			if table == 0 {
				name = start
			}
		} else {
			if n := len(blocks) - 1; name >= 0 { // move the name from the text above to this text
				if blocks[n].start == name {
					first = blocks[n].first
					blocks = blocks[:n]
				} else {
					blocks[n].end = name
					for unicode.IsSpace(runes[blocks[n].end-1]) {
						blocks[n].end--
					}
				}
				start, join = name, false
			}
			name = -1
		}
		for start < end {
			stop := end
			if end-start > size {
				stop = start + size
				space := 0
				for i := stop; i > start+size/2; i-- {
					if runes[i-1] == '\n' || strings.ContainsRune("。！？", runes[i-1]) || (strings.ContainsRune(".!?;", runes[i-1]) && unicode.IsSpace(runes[i])) {
						stop, space = i, 0
						break
					}
					if space == 0 && unicode.IsSpace(runes[i-1]) {
						space = i
					}
				}
				if space > 0 {
					stop = space // no sentence ends here; at least keep words whole
				}
			}
			if n := len(blocks); join && n > 0 && !blocks[n-1].isHeading && blocks[n-1].heading == heading && blocks[n-1].table == 0 && table == 0 && stop-blocks[n-1].start <= size/2 {
				blocks[n-1].end = stop
			} else {
				blocks = append(blocks, block{start: start, end: stop, heading: heading, first: first, table: table, caption: caption})
				first = false
			}
			start = stop
		}
	}
	start, listed := 0, false
	comments, code := hashComments(string(runes)), false
	fenced := strings.Count("\n"+string(runes), "\n```")%2 == 0 // otherwise one is missing, and the rest of the page is not code
	for i := 0; i < len(runes); {
		end := i
		for end < len(runes) && runes[end] != '\n' {
			end++
		}
		line := strings.TrimSpace(string(runes[i:end]))
		next := min(end+1, len(runes))
		if fenced && runes[i] == '`' && strings.HasPrefix(line, "```") {
			code = !code // a # inside a code block starts a comment
		}
		title := strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* ") // some pages list their sections
		_, titled := level(title)
		row := len(line) > 2 && line[0] == '|' && line[len(line)-1] == '|'
		if !row {
			table, caption = 0, ""
		}
		item := strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ")
		if item && !listed && start < i && names([]rune(line)) { // a name right below a paragraph
			add(start, i)
			start = i
		}
		listed = item
		switch {
		case line == "":
			add(start, i)
			start = next
		case titled && !code && !comments:
			add(start, i)
			name = -1
			heading = strings.TrimSpace(strings.TrimLeft(title, "#"))
			blocks = append(blocks, block{start: i, end: end, heading: heading, isHeading: true})
			first = true
			start = next
		case row: // every row of a table stands for itself
			add(start, i)
			if strings.Trim(line, "|-: ") != "" {
				above := ""
				if name >= 0 {
					above = string(runes[name:i])
				}
				add(i, end) // the first row takes the name above it along
				if table == 0 {
					table, caption = len(blocks), above+line
				}
			}
			name = -1
			start = next
		}
		i = next
	}
	add(start, len(runes))
	return blocks
}

func terms(text string) map[string]float64 { return count(text) }

// fillers only hold a question together. In a page made of tables they are rare,
// which would make them look distinctive.
var fillers = strings.Fields("a an and are as at be between by can did do does for from how in is it its of on or that the their this to was were what when where which who why will with")

// subject returns the words of a question that say what it is about.
func subject(question string) map[string]float64 {
	all := terms(question)
	out := map[string]float64{}
	for term, n := range all {
		if !slices.Contains(fillers, term) {
			out[term] = n
		}
	}
	if len(out) == 0 {
		return all
	}
	return out
}

// count splits words at anything that is not a letter or digit, and also keeps
// identifiers such as max_connections or crypto/mldsa whole, because an exact
// identifier says more than its parts. One or two letters count together with the
// sign before them, as in -v or %h. Scripts written without spaces are counted in
// overlapping pairs.
func count(text string) map[string]float64 {
	out := map[string]float64{}
	var word, whole []rune
	var previous, sign rune
	flushWord := func() {
		if sign != 0 && len(word) > 0 && len(word) < 3 && len(whole) == len(word) {
			out[string(sign)+string(word)]++
		}
		sign = 0
		if len(word) > 1 || (len(word) == 1 && unicode.IsDigit(word[0])) {
			out[stem(string(word))]++
		}
		word = word[:0]
	}
	flushWhole := func() {
		flushWord()
		name := strings.Trim(string(whole), joiners)
		if strings.ContainsAny(name, joiners) {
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
		before := previous
		previous = r
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if len(whole) == 0 && strings.ContainsRune("-%$@", before) {
				sign = before
			}
			word = append(word, r)
			whole = append(whole, r)
		case strings.ContainsRune(joiners, r) && len(whole) > 0:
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
