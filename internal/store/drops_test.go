package store

import (
	"context"
	"reflect"
	"testing"

	"github.com/jstar0/soseek/internal/core"
)

func source(id, url, excerpt string) core.Source {
	return core.Source{ID: id, URL: url, Snippet: excerpt}
}

func TestDropsOfAnAnswerFollowItsCitations(t *testing.T) {
	results := []core.Source{source("S1", "https://www.go.dev/a", "x"), source("S2", "https://go.dev/b", "x"), source("S3", "https://github.com/c", "x"), source("S4", "https://unused.example/d", "x")}
	got := drops("question", "First [S3]. Second [S1][S2]. Third [S1], [S3]. Unknown [S9].", results)
	want := []Drop{{Site: "go.dev", Weight: 2, Sources: []string{"S1", "S2"}, With: []int{1}}, {Site: "github.com", Weight: 2, Sources: []string{"S3"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestDropsOfASearchFollowOrderAndWording(t *testing.T) {
	same := "The checkpoint runs when the journal reaches one thousand pages by default"
	got := drops("sqlite checkpoint", "", []core.Source{
		source("S1", "https://sqlite.org/wal.html", same),
		source("S2", "https://news.example/other", "Completely different sentence about gardening tomatoes during winter"),
		source("S3", "https://blog.example/wal", same+" again"),
		source("S4", "not an address", same),
	})
	if len(got) != 3 || got[0].Site != "sqlite.org" || got[0].Weight != 1 || !reflect.DeepEqual(got[0].With, []int{2}) || got[1].With != nil {
		t.Fatalf("got %+v", got)
	}
	// Repeating the question is not agreement, and Chinese text has no spaces.
	if got := drops("自建服务清单", "", []core.Source{source("", "https://a.cn", "自建服务清单"), source("", "https://b.cn", "自建服务清单")}); got[0].With != nil {
		t.Fatalf("the question alone joined two websites: %+v", got)
	}
	if got := drops("", "", []core.Source{source("", "https://a.cn", "管理接口只监听回环地址"), source("", "https://b.cn", "接口只监听回环地址即可")}); !reflect.DeepEqual(got[0].With, []int{1}) {
		t.Fatalf("Chinese excerpts were not compared: %+v", got)
	}
	many := []core.Source{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
		many = append(many, source("", "https://"+name+".example", ""))
	}
	if got := drops("", "", many); len(got) != maxDrops {
		t.Fatalf("%d drops", len(got))
	}
}

func TestDropsAreListedAndVisibleWhileATaskRuns(t *testing.T) {
	s, p, _ := adminFixture(t)
	admin, ctx := p.ID, context.Background()
	submit(t, s, p, "drops", 1000)
	run := claim(t, s).ID
	if got, err := s.RunDrops(ctx, run); err != nil || len(got) != 0 || got == nil {
		t.Fatalf("before the first result: %+v %v", got, err)
	}
	found := core.Result{Results: []core.Source{source("S1", "https://go.dev/a", "x")}}
	if err := s.Checkpoint(ctx, run, found); err != nil {
		t.Fatal(err)
	}
	if got, err := s.RunDrops(ctx, run); err != nil || len(got) != 1 || got[0].Site != "go.dev" {
		t.Fatalf("while running: %+v %v", got, err)
	}
	page, err := s.ListAdminRuns(ctx, admin, 10, "", RunFilter{})
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Drops) != 1 {
		t.Fatalf("in the list: %+v %v", page, err)
	}
	if _, err = s.db.Exec(`UPDATE runs SET expired=1 WHERE id=?`, run); err != nil {
		t.Fatal(err)
	}
	if got, err := s.RunDrops(ctx, run); err != nil || len(got) != 0 {
		t.Fatalf("after its content expired: %+v %v", got, err)
	}
}
