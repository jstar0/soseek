package store

import (
	"context"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

// Forget removes what the named channels found from tasks that ended at least
// age ago, and returns the shortened results. The question, the cost, and the
// answer stay, and so does a page that another service also found or read.
func (s *Store) Forget(ctx context.Context, channels []string, age time.Duration) (map[string]core.Result, error) {
	names, err := marshal(channels)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,result FROM runs WHERE status IN ('succeeded','partial','failed','cancelled') AND result IS NOT NULL AND updated_at<=? AND json_extract(result,'$.forgotten') IS NULL
AND id IN (SELECT run_id FROM attempts WHERE json_extract(data,'$.channel') IN (SELECT value FROM json_each(?)))`, time.Now().UTC().Add(-age).UnixNano(), names)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	done := map[string]core.Result{}
	for rows.Next() {
		var id, raw string
		var r core.Result
		if err = rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &r); err != nil {
			return nil, err
		}
		forget(&r, channels)
		done[id] = r
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for id, r := range done {
		j, err := marshal(r)
		if err != nil {
			return nil, err
		}
		// updated_at stays, so that the rest still expires on time.
		if _, err = tx.ExecContext(ctx, `UPDATE runs SET result=?,checkpoint=NULL WHERE id=?`, j, id); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil || len(done) == 0 {
		return done, err
	}
	// The log still has the old text until it is emptied. A reader can delay
	// that; the next deletion or the end of the service then does it.
	_, _ = s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return done, nil
}

var answerSource = regexp.MustCompile(`\[(S[0-9]+)\]`)

func forget(r *core.Result, channels []string) {
	providers := []string{}
	for _, a := range r.Attempts {
		if slices.Contains(channels, a.Channel) && !slices.Contains(r.Forgotten, a.Channel) {
			r.Forgotten = append(r.Forgotten, a.Channel)
			providers = append(providers, a.Provider)
		}
	}
	cited := map[string]bool{}
	for _, m := range answerSource.FindAllStringSubmatch(r.Answer, -1) {
		cited[m[1]] = true
	}
	removed := map[string]bool{}
	kept := []core.Source{}
	for _, src := range r.Results {
		mine, others := false, []core.Occurrence{}
		for _, o := range src.Occurrences {
			// Research notes a repeated page without its channel.
			if slices.Contains(channels, o.Channel) || (o.Channel == "" && slices.Contains(providers, o.Provider)) {
				mine, removed[o.Provider] = true, true
			} else {
				others = append(others, o)
			}
		}
		if mine {
			if len(others) == 0 && src.Content == "" && !cited[src.ID] {
				continue
			}
			// Merging does not record which service a text came from.
			src.Title, src.Snippet, src.PublishedAt = "", "", ""
			src.Occurrences = others
			src.FoundBy = slices.DeleteFunc(src.FoundBy, func(p string) bool {
				return !slices.ContainsFunc(others, func(o core.Occurrence) bool { return o.Provider == p })
			})
		}
		kept = append(kept, src)
	}
	r.Results = kept
	r.Raw = nil
	for _, p := range slices.Sorted(maps.Keys(removed)) {
		r.Warnings = append(r.Warnings, "Results from "+p+" were deleted because store_results is false. Search again only if needed. Charges may apply.")
	}
}
