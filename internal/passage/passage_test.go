package passage

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func filler(topic string, n int) string {
	return strings.Repeat("This paragraph talks about "+topic+" in general words and goes on for a while. ", n)
}

func TestSelectCoversEveryPartOfTheQuestion(t *testing.T) {
	page := "# Settings\n\n" + filler("history", 12) + "\n\n## Workers\n\nautovacuum_max_workers limits processes. The default is 3.\n\n" +
		filler("logging", 20) + "\n\n## Timing\n\nautovacuum_naptime is the delay between runs. The default is one minute.\n\n" + filler("autovacuum", 20) +
		"\n\n## Connections\n\nmax_connections sets the limit. The default is typically 100.\n"
	got := Select(page, "What are the defaults of autovacuum_naptime, autovacuum_max_workers and max_connections?", 900)
	joined, total := "", 0
	last := -1
	for _, p := range got {
		joined += p.Heading + ": " + p.Text + "\n"
		total += p.End - p.Start
		if p.Start < last {
			t.Fatal("passages are not in page order")
		}
		last = p.End
		if !strings.Contains(string([]rune(page)[p.Start:p.End]), p.Text) {
			t.Fatal("offsets do not lead back to the text")
		}
	}
	for _, want := range []string{"default is 3", "one minute", "typically 100", "Timing:"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %s", want, joined)
		}
	}
	if total > 900 {
		t.Fatalf("%d characters exceed the limit", total)
	}
}

func TestSelectWorksWithoutSpacesBetweenWords(t *testing.T) {
	page := strings.Repeat("这一段介绍项目的历史和背景，与配置没有关系。\n\n", 40) + "预写日志的检查点默认在达到一千页时自动触发。\n\n" + strings.Repeat("这一段讨论界面颜色。\n\n", 40)
	got := Select(page, "检查点默认多少页触发？", 200)
	if len(got) == 0 || !strings.Contains(got[0].Text+got[len(got)-1].Text, "一千页") {
		t.Fatalf("%+v", got)
	}
	for _, p := range got {
		if !utf8.ValidString(p.Text) {
			t.Fatal("cut inside a character")
		}
	}
}

func TestSelectIsHonestAboutNoMatch(t *testing.T) {
	page := filler("gardening", 60)
	if got := Select(page, "kubernetes", 500); got != nil {
		t.Fatalf("invented relevance: %+v", got)
	}
	if got := Select("short page", "anything", 500); len(got) != 1 || got[0].Text != "short page" {
		t.Fatalf("a short page is shown whole: %+v", got)
	}
	if Select(page, "", 500) != nil || Select("", "x", 500) != nil {
		t.Fatal("empty input")
	}
}

func TestSectionsNameWhatWasNotShown(t *testing.T) {
	page := "# Notes\n\ntext\n\n## New uuid package\n\nx\n\n## Removed\n\ny\n\n## New json packages\n\nz\n"
	got := Sections(page, "which new packages", []Passage{{Heading: "New uuid package"}}, 100)
	if strings.Join(got, "|") != "New json packages" {
		t.Fatal(got)
	}
}

func TestOutline(t *testing.T) {
	page := "# One\n\ntext\n\n## Two\n\nmore\n\n#hashtag is not a heading\n\n## Three\n"
	if got := strings.Join(Outline(page, 5, 100), "|"); got != "Two|Three" {
		t.Fatal(got)
	}
	if got := Outline(page, 0, 4); len(got) != 1 {
		t.Fatalf("limit ignored: %v", got)
	}
}

func TestRelevance(t *testing.T) {
	got := Relevance([]string{"the release date of version two", "the version", "nothing"}, "release date of the version")
	if got[0] != 1 || got[1] <= 0 || got[1] >= 0.5 || got[2] != 0 {
		t.Fatal(got)
	}
	if got := Relevance([]string{"a page"}, ""); got[0] != 0 {
		t.Fatal(got)
	}
}

func TestLongTextIsNotCutInsideAWord(t *testing.T) {
	page := strings.Repeat("keyword alternatives without any sentence ending ", 60)
	for _, p := range Select(page, "keyword", 400) {
		if words := strings.Fields(p.Text); !strings.Contains(page, " "+words[len(words)-1]+" ") {
			t.Fatalf("%q", p.Text)
		}
	}
}

func TestCommentsAreNotHeadings(t *testing.T) {
	conf := strings.Repeat("# Settings for snapshots and for how the server writes them.\n# They are explained at length.\n#\n# save 3600 1\n\n", 40) +
		"# The default of 5 produces good enough results. 10 is closer to the real order\n# but costs more CPU.\n#\n# maxmemory-samples 5\n\n" +
		strings.Repeat("# Settings for replicas and their timeouts.\n# repl-timeout 60\n\n", 40)
	got := Select(conf, "default of maxmemory-samples", 400)
	if len(got) == 0 || !strings.Contains(got[0].Text, "# maxmemory-samples 5") || !strings.Contains(got[0].Text, "default of 5") {
		t.Fatalf("%+v", got)
	}
	if titles := Outline(conf, 0, 1000); len(titles) != 0 {
		t.Fatal(titles)
	}
	page := "# Guide\n\n" + filler("history", 20) + "\n\n## Install\n\n```sh\n# Add the package source first\ncurl example.org/source\n# Then install\napt install thing\n```\n\n## Remove\n\nUse apt remove.\n"
	if titles := strings.Join(Outline(page, 0, 1000), "|"); titles != "Guide|Install|Remove" {
		t.Fatal(titles)
	}
	got = Select(page, "how to add the package source", 300)
	if len(got) == 0 || got[0].Heading != "Install" || !strings.Contains(got[0].Text, "# Add the package source first\ncurl") {
		t.Fatalf("%+v", got)
	}
}

func TestTableRows(t *testing.T) {
	rows := "| Planet | Day (hours) | Year (days) |\n| --- | --- | --- |\n"
	for _, name := range strings.Fields("Mercury Venus Earth Mars Jupiter Saturn Uranus Neptune Pluto Ceres Eris Haumea") {
		rows += "| " + name + " | " + strings.Repeat("7", len(name)) + " | 365 |\n"
	}
	page := "# Planets\n\n" + filler("orbits", 20) + "\n\n## Facts\n\n" + rows + "\n## Notes\n\n" + filler("sources", 20)
	got := Select(page, "how long is the day on Neptune and on Mars", 600)
	text := ""
	for _, p := range got {
		text += p.Text + "\n"
	}
	for _, want := range []string{"| Planet | Day (hours)", "| Neptune | 7777777 |", "| Mars | 7777 |"} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %q in %q", want, text)
		}
	}
	if strings.Contains(text, "Pluto") || strings.Contains(text, "sources") {
		t.Fatal(text)
	}
}

func TestWholeNamesCountMoreThanTheirParts(t *testing.T) {
	page := filler("gc auto settings and what auto does in gc", 30) + "\n\ngc.auto\n: The default value is 6700.\n\n" + filler("gc prune", 30)
	got := Select(page, "default of gc.auto", 300)
	if len(got) == 0 || !strings.Contains(got[0].Text, "6700") {
		t.Fatalf("%+v", got)
	}
}

func TestNoRelatedSectionsWhenAllIsShown(t *testing.T) {
	page := "# Limits\n\nTen.\n\n## Limits of plans\n\nTwenty."
	if got := Sections(page, "limits", Select(page, "limits", 500), 300); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestMissingFenceKeepsHeadings(t *testing.T) {
	page := "# One\n\n```sh\n# not a title\nls\n```\n\n## Two\n\n```\nopen end\n\n## Three\n\ntext\n"
	if got := strings.Join(Outline(page, 0, 1000), "|"); !strings.HasSuffix(got, "Two|Three") {
		t.Fatal(got)
	}
}

func FuzzSelect(f *testing.F) {
	f.Add("--delay\n\nWaits this long before it tries again. See --max-time.\n\n| a | b |\n| --- | --- |\n| delay | 5 |\n\nSee also\n\n--max-time\n\nThe time limit.", "what --delay does", 150)
	f.Add("# a\n# b\n#\n# c d\n\n```\n# e\n```\n|x|\n\n京沪高铁 全长1318公里。", "京沪 全长 %h", 40)
	f.Fuzz(func(t *testing.T, text, question string, limit int) {
		text = strings.ToValidUTF8(text, "?")
		runes := []rune(text)
		last := 0
		for _, p := range Select(text, question, limit%3000) {
			if p.Start < last || p.End < p.Start || p.End > len(runes) || strings.TrimSpace(string(runes[p.Start:p.End])) != strings.TrimSpace(p.Text) {
				t.Fatalf("%+v of %q", p, text)
			}
			last = p.End
		}
		Sections(text, question, nil, 300)
	})
}

// Documentation often gives each setting a small table of its type, default, and range.
func TestTableOfOneSetting(t *testing.T) {
	table := "| Type | Integer |\n| --- | --- |\n| Default Value | `%d` |\n| Minimum Value | `1` |\n\n"
	for name, setting := range map[string]string{
		"title in a list":         "- #### pool.size.%d\n\nHow large the pool is.\n\n" + table,
		"name below a paragraph":  "See the manual for the limits of this kind of pool.\n- `pool.size.%d`\n\n" + table,
		"name in its own line":    "`pool.size.%d`\n\n" + table,
		"name without empty line": "**pool.size.%d**\n" + table,
	} {
		var page strings.Builder
		for i := range 40 {
			fmt.Fprintf(&page, setting, i, 1000+i)
			page.WriteString("Pools are created when the server starts and are kept until it stops. A larger pool needs more memory.\n\n")
		}
		shown := ""
		for _, p := range Select(page.String(), "default value of pool.size.7 and pool.size.23", 600) {
			shown += p.Heading + "\n" + p.Text + "\n"
		}
		for _, want := range []string{"pool.size.7", "`1007`", "pool.size.23", "`1023`"} {
			if !strings.Contains(shown, want) {
				t.Errorf("%s: %s is missing in\n%s", name, want, shown)
			}
		}
	}
}

func TestColumnNamesCountForEveryRow(t *testing.T) {
	var page strings.Builder
	page.WriteString("# Limits\n\n`upload_size` stops a file that is too large. " + filler("files", 4) + "\n\n`memory_size` and its default depend on the memory_size of the machine.\n\n| Name | Default | Changeable |\n| --- | --- | --- |\n")
	for i := range 60 {
		fmt.Fprintf(&page, "| option_%d | %d | yes |\n", i, 500+i)
	}
	page.WriteString("| upload_size | 2M | yes |\n\n" + filler("modules", 40))
	for range 12 {
		page.WriteString("\n\n" + filler("requests", 2) + "A larger file than upload_size allows is not kept.")
	}
	shown := ""
	for _, p := range Select(page.String(), "default of upload_size and memory_size", 1200) {
		shown += p.Text + "\n"
	}
	if !strings.Contains(shown, "| upload_size | 2M |") || !strings.Contains(shown, "| Name | Default |") {
		t.Errorf("the row or its column names are missing in\n%s", shown)
	}
}
