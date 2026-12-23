package passage

import (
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
