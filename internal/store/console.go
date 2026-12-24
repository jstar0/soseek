package store

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/jstar0/soseek/internal/core"
)

// RunFilter narrows the task list. Empty fields do not filter.
type RunFilter struct {
	State     string // active, problem, or one exact status
	Operation string
	Principal string
	Text      string
}

func (f RunFilter) where() ([]string, []any, error) {
	var parts []string
	var args []any
	switch f.State {
	case "":
	case "active":
		parts = append(parts, `r.status IN ('queued','running')`)
	case "problem":
		parts = append(parts, `r.status IN ('failed','partial')`)
	case "queued", "running", "succeeded", "partial", "failed", "cancelled":
		parts, args = append(parts, `r.status=?`), append(args, f.State)
	default:
		return nil, nil, core.E("invalid_request", "unknown task state")
	}
	if f.Operation != "" {
		parts, args = append(parts, `json_extract(r.request,'$.operation')=?`), append(args, f.Operation)
	}
	if f.Principal != "" {
		parts, args = append(parts, `r.principal_id=?`), append(args, f.Principal)
	}
	if text := strings.TrimSpace(f.Text); text != "" {
		if len(text) > 200 {
			return nil, nil, core.E("invalid_request", "search text is too long")
		}
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
		parts = append(parts, `(json_extract(r.request,'$.query') LIKE ? ESCAPE '\' OR json_extract(r.request,'$.url') LIKE ? ESCAPE '\' OR r.id=?)`)
		args = append(args, pattern, pattern, text)
	}
	return parts, args, nil
}

// TraceStep is one upstream call, placed on the time line of its task.
type TraceStep struct {
	Operation string `json:"operation"`
	Provider  string `json:"provider"`
	Status    string `json:"status"`
	Start     int64  `json:"start_ms"`
	Length    int64  `json:"length_ms"`
}

// traces loads the calls of several tasks at once.
func (s *Store) traces(ctx context.Context, runs []AdminRunSummary) (map[string][]TraceStep, error) {
	out := map[string][]TraceStep{}
	if len(runs) == 0 {
		return out, nil
	}
	created := map[string]time.Time{}
	args := []any{}
	for _, r := range runs {
		created[r.ID] = r.CreatedAt
		args = append(args, r.ID)
	}
	rows, err := s.read.QueryContext(ctx, `SELECT run_id,data FROM attempts WHERE run_id IN (?`+strings.Repeat(",?", len(args)-1)+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, data string
		var a core.Attempt
		if err = rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(data), &a) != nil {
			continue
		}
		end := time.Now()
		if a.FinishedAt != nil {
			end = *a.FinishedAt
		}
		out[id] = append(out[id], TraceStep{Operation: a.Operation, Provider: a.Provider, Status: a.Status, Start: max(0, a.StartedAt.Sub(created[id]).Milliseconds()), Length: max(0, end.Sub(a.StartedAt).Milliseconds())})
	}
	for _, steps := range out {
		sort.SliceStable(steps, func(i, j int) bool { return steps[i].Start < steps[j].Start })
	}
	return out, rows.Err()
}

type SpendingDay struct {
	Date            string `json:"date"`
	PrincipalID     string `json:"principal_id"`
	Tasks           int64  `json:"tasks"`
	ReportedMicros  int64  `json:"reported_micros"`
	EstimatedMicros int64  `json:"estimated_micros"`
	ReservedMicros  int64  `json:"reserved_micros"`
}
type SpendingService struct {
	Date        string `json:"date"`
	PrincipalID string `json:"principal_id"`
	Provider    string `json:"provider"`
	Calls       int64  `json:"calls"`
	Micros      int64  `json:"micros"`
}
type Spending struct {
	Today    string            `json:"today"`
	Days     []SpendingDay     `json:"days"`
	Services []SpendingService `json:"services"`
}

// Spending sums the ledger by UTC day and person, and calls by service as well.
func (s *Store) Spending(ctx context.Context, actorID string, days int) (Spending, error) {
	out := Spending{Days: []SpendingDay{}, Services: []SpendingService{}}
	if err := requireAdmin(ctx, s.read, actorID); err != nil {
		return out, err
	}
	if days < 1 || days > 90 {
		return out, core.E("invalid_request", "days must be between 1 and 90")
	}
	now := time.Now().UTC()
	out.Today = now.Format("2006-01-02")
	from := now.AddDate(0, 0, 1-days).Format("2006-01-02")
	rows, err := s.read.QueryContext(ctx, `SELECT accepted_day,principal_id,count(*),SUM(reported),SUM(estimated),SUM(reserved) FROM ledger WHERE accepted_day>=? GROUP BY 1,2 ORDER BY 1,2`, from)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var d SpendingDay
		if err = rows.Scan(&d.Date, &d.PrincipalID, &d.Tasks, &d.ReportedMicros, &d.EstimatedMicros, &d.ReservedMicros); err != nil {
			return out, err
		}
		out.Days = append(out.Days, d)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	services, err := s.read.QueryContext(ctx, `SELECT l.accepted_day,l.principal_id,COALESCE(json_extract(a.data,'$.provider'),''),count(*),SUM(a.reported+a.estimated) FROM attempts a JOIN ledger l ON l.run_id=a.run_id WHERE l.accepted_day>=? GROUP BY 1,2,3 ORDER BY 1,2,3`, from)
	if err != nil {
		return out, err
	}
	defer services.Close()
	for services.Next() {
		var v SpendingService
		if err = services.Scan(&v.Date, &v.PrincipalID, &v.Provider, &v.Calls, &v.Micros); err != nil {
			return out, err
		}
		out.Services = append(out.Services, v)
	}
	return out, services.Err()
}

type ServiceStats struct {
	Calls        int64      `json:"calls"`
	Failed       int64      `json:"failed"`
	MedianMillis int64      `json:"median_ms"`
	Micros       int64      `json:"micros"`
	LastError    string     `json:"last_error,omitempty"`
	LastFailed   *time.Time `json:"last_failed_at,omitempty"`
	LastUsed     *time.Time `json:"last_used_at,omitempty"`
}

// ServiceStatistics summarizes the calls of each channel since a point in time.
func (s *Store) ServiceStatistics(ctx context.Context, actorID string, since time.Time) (map[string]ServiceStats, error) {
	if err := requireAdmin(ctx, s.read, actorID); err != nil {
		return nil, err
	}
	rows, err := s.read.QueryContext(ctx, `SELECT a.data FROM attempts a JOIN runs r ON r.id=a.run_id WHERE r.created_at>=? ORDER BY r.created_at DESC LIMIT 20000`, since.UnixNano())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ServiceStats{}
	times := map[string][]int64{}
	for rows.Next() {
		var data string
		var a core.Attempt
		if err = rows.Scan(&data); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(data), &a) != nil || a.Status == "in_flight" {
			continue
		}
		v := out[a.Channel]
		v.Calls++
		v.Micros += a.Usage.ReportedMicros + a.Usage.EstimatedMicros
		if started := a.StartedAt; v.LastUsed == nil || started.After(*v.LastUsed) {
			v.LastUsed = &started
		}
		if a.Status == "succeeded" {
			if a.FinishedAt != nil {
				times[a.Channel] = append(times[a.Channel], a.FinishedAt.Sub(a.StartedAt).Milliseconds())
			}
		} else {
			v.Failed++
			if started := a.StartedAt; v.LastFailed == nil || started.After(*v.LastFailed) {
				v.LastFailed = &started
				if a.Error != nil {
					v.LastError = a.Error.Code
				}
			}
		}
		out[a.Channel] = v
	}
	for channel, list := range times {
		sort.Slice(list, func(i, j int) bool { return list[i] < list[j] })
		v := out[channel]
		v.MedianMillis = list[len(list)/2]
		out[channel] = v
	}
	return out, rows.Err()
}

type PersonActivity struct {
	TodayMicros int64      `json:"today_micros"`
	TodayTasks  int64      `json:"today_tasks"`
	LastActive  *time.Time `json:"last_active_at,omitempty"`
}

// PeopleActivity adds today's use to the list of identities.
func (s *Store) PeopleActivity(ctx context.Context, actorID string) (map[string]PersonActivity, error) {
	if err := requireAdmin(ctx, s.read, actorID); err != nil {
		return nil, err
	}
	rows, err := s.read.QueryContext(ctx, `SELECT p.id,COALESCE(SUM(l.reported+l.estimated+l.reserved),0),count(l.run_id),COALESCE((SELECT MAX(created_at) FROM runs r WHERE r.principal_id=p.id),0) FROM principals p LEFT JOIN ledger l ON l.principal_id=p.id AND l.accepted_day=? GROUP BY p.id`, time.Now().UTC().Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]PersonActivity{}
	for rows.Next() {
		var id string
		var v PersonActivity
		var last int64
		if err = rows.Scan(&id, &v.TodayMicros, &v.TodayTasks, &last); err != nil {
			return nil, err
		}
		if last > 0 {
			t := stamp(last)
			v.LastActive = &t
		}
		out[id] = v
	}
	return out, rows.Err()
}
