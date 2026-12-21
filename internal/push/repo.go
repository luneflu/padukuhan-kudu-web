package push

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"padukuhan-kudu-web/internal/api"
)

var (
	ErrNotFound      = api.NewProblem(api.CodeNotFound, "Langganan notifikasi tidak ditemukan.")
	ErrBadTime       = api.NewProblem(api.CodeBadTime, "Jam notifikasi tidak valid, gunakan format HH:MM.")
	ErrBadDays       = api.NewProblem(api.CodeBadDays, "Hari notifikasi tidak valid.")
	ErrBadRange      = api.NewProblem(api.CodeBadTime, "Jam selesai harus setelah jam mulai.")
	ErrPushDisabled  = api.NewProblem(api.CodePushOffline, "Notifikasi belum dikonfigurasi di server.")
	ErrBadSubscribtn = api.NewProblem(api.CodeBadSubscribe, "Data langganan notifikasi tidak lengkap.")
)

// Subscription is one browser's push endpoint plus its reminder schedule.
type Subscription struct {
	ID         int64      `json:"id"`
	Endpoint   string     `json:"endpoint"`
	P256dh     string     `json:"-"`
	Auth       string     `json:"-"`
	Days       string     `json:"days"`    // "1,2,3" ISO weekday; empty = every day
	TimeHM     string     `json:"time_hm"` // window start "08:00"
	EndHM      string     `json:"end_hm"`  // window end "17:00"
	TZ         string     `json:"tz"`
	Enabled    bool       `json:"enabled"`
	LastSentAt *time.Time `json:"last_sent_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Input is the client payload for POST /api/push/subscribe.
type Input struct {
	Endpoint string          `json:"endpoint"`
	Keys     SubscriptionKey `json:"keys"`
	Days     string          `json:"days"`
	TimeHM   string          `json:"time_hm"`
	EndHM    string          `json:"end_hm"`
	TZ       string          `json:"tz"`
	Enabled  *bool           `json:"enabled"`
}

type SubscriptionKey struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

func (in *Input) normalize() error {
	in.Endpoint = strings.TrimSpace(in.Endpoint)
	in.Keys.P256dh = strings.TrimSpace(in.Keys.P256dh)
	in.Keys.Auth = strings.TrimSpace(in.Keys.Auth)
	in.TimeHM = strings.TrimSpace(in.TimeHM)
	in.EndHM = strings.TrimSpace(in.EndHM)
	in.TZ = strings.TrimSpace(in.TZ)
	in.Days = normalizeDays(in.Days)

	// Keys may be omitted on a schedule-only update; the repo keeps the old ones.
	if in.Endpoint == "" {
		return ErrBadSubscribtn
	}
	if in.TimeHM == "" {
		in.TimeHM = "08:00"
	}
	if _, err := time.Parse("15:04", in.TimeHM); err != nil {
		return ErrBadTime
	}
	if in.EndHM == "" {
		in.EndHM = "17:00"
	}
	end, err := time.Parse("15:04", in.EndHM)
	if err != nil {
		return ErrBadTime
	}
	start, _ := time.Parse("15:04", in.TimeHM)
	if !end.After(start) {
		return ErrBadRange
	}
	if in.TZ == "" {
		in.TZ = "Asia/Jakarta"
	}
	if _, err := time.LoadLocation(in.TZ); err != nil {
		in.TZ = "Asia/Jakarta"
	}
	if !validDays(in.Days) {
		return ErrBadDays
	}
	return nil
}

// normalizeDays keeps only 1-7, deduped and sorted, joined by comma.
func normalizeDays(raw string) string {
	seen := [8]bool{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var n int
		for _, r := range part {
			if r < '0' || r > '9' {
				return raw // let validDays reject it
			}
			n = n*10 + int(r-'0')
		}
		if n >= 1 && n <= 7 {
			seen[n] = true
		} else {
			return raw
		}
	}
	out := []string{}
	for d := 1; d <= 7; d++ {
		if seen[d] {
			out = append(out, string(rune('0'+d)))
		}
	}
	return strings.Join(out, ",")
}

func validDays(days string) bool {
	if days == "" {
		return true
	}
	for _, part := range strings.Split(days, ",") {
		if len(part) != 1 || part[0] < '1' || part[0] > '7' {
			return false
		}
	}
	return true
}

// Due reports whether now, in the subscription's timezone, hits the schedule.
func (s Subscription) Due(now time.Time) bool {
	loc, err := time.LoadLocation(s.TZ)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	local := now.In(loc)

	if s.Days != "" {
		iso := int(local.Weekday())
		if iso == 0 {
			iso = 7
		}
		if !strings.Contains(s.Days, string(rune('0'+iso))) {
			return false
		}
	}

	startH, startM, err := parseHM(s.TimeHM)
	if err != nil {
		return false
	}
	endH, endM, err := parseHM(s.EndHM)
	if err != nil {
		// Rows written before the range column existed fall back to 1h.
		endH, endM = startH+1, startM
	}

	nowMin := local.Hour()*60 + local.Minute()
	return nowMin >= startH*60+startM && nowMin < endH*60+endM
}

func parseHM(v string) (int, int, error) {
	t, err := time.Parse("15:04", v)
	if err != nil {
		return 0, 0, err
	}
	return t.Hour(), t.Minute(), nil
}

type Repo struct{ db *sql.DB }

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

// Upsert stores (or refreshes) a subscription keyed by endpoint.
func (r *Repo) Upsert(ctx context.Context, in Input) (Subscription, error) {
	if err := in.normalize(); err != nil {
		return Subscription{}, err
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}

	now := time.Now().UTC()

	// Dialect-agnostic upsert: update first, insert when the row is new.
	// Blank keys mean "keep the stored ones" (schedule-only update).
	res, err := r.db.ExecContext(ctx, `UPDATE push_subscription SET
		p256dh = CASE WHEN ? = '' THEN p256dh ELSE ? END,
		auth   = CASE WHEN ? = '' THEN auth ELSE ? END,
		days = ?, time_hm = ?, end_hm = ?, tz = ?, enabled = ?, updated_at = ?
		WHERE endpoint = ?`,
		in.Keys.P256dh, in.Keys.P256dh, in.Keys.Auth, in.Keys.Auth,
		in.Days, in.TimeHM, in.EndHM, in.TZ, boolInt(enabled), now, in.Endpoint)
	if err != nil {
		return Subscription{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Subscription{}, err
	}
	if n == 0 {
		if in.Keys.P256dh == "" || in.Keys.Auth == "" {
			return Subscription{}, ErrNotFound
		}
		if _, err := r.db.ExecContext(ctx, `INSERT INTO push_subscription
			(endpoint, p256dh, auth, days, time_hm, end_hm, tz, enabled, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?)`,
			in.Endpoint, in.Keys.P256dh, in.Keys.Auth,
			in.Days, in.TimeHM, in.EndHM, in.TZ, boolInt(enabled), now, now); err != nil {
			return Subscription{}, err
		}
	}
	return r.get(ctx, in.Endpoint)
}

func (r *Repo) get(ctx context.Context, endpoint string) (Subscription, error) {
	var s Subscription
	var last sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id, endpoint, p256dh, auth, days, time_hm, end_hm, tz,
		enabled, last_sent_at, created_at FROM push_subscription WHERE endpoint = ?`,
		endpoint).Scan(&s.ID, &s.Endpoint, &s.P256dh, &s.Auth, &s.Days, &s.TimeHM,
		&s.EndHM, &s.TZ, &s.Enabled, &last, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Subscription{}, ErrNotFound
	}
	if last.Valid {
		s.LastSentAt = &last.Time
	}
	return s, err
}

// List returns every subscription, enabled or not.
func (r *Repo) List(ctx context.Context) ([]Subscription, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, endpoint, p256dh, auth, days, time_hm, end_hm, tz,
		enabled, last_sent_at, created_at FROM push_subscription ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Subscription{}
	for rows.Next() {
		var s Subscription
		var last sql.NullTime
		if err := rows.Scan(&s.ID, &s.Endpoint, &s.P256dh, &s.Auth, &s.Days, &s.TimeHM,
			&s.EndHM, &s.TZ, &s.Enabled, &last, &s.CreatedAt); err != nil {
			return nil, err
		}
		if last.Valid {
			s.LastSentAt = &last.Time
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Delete removes a subscription by endpoint.
func (r *Repo) Delete(ctx context.Context, endpoint string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM push_subscription WHERE endpoint = ?`, endpoint)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) TouchSent(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE push_subscription SET last_sent_at = ? WHERE id = ?`, time.Now().UTC(), id)
	return err
}

// EnqueueSurat queues one notification per enabled subscription for a new surat.
func (r *Repo) EnqueueSurat(ctx context.Context, suratID int64) error {
	subs, err := r.List(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	local := time.Now()
	for _, sub := range subs {
		// Outside the configured window we simply skip it, no deferred send.
		if !sub.Enabled || !sub.Due(local) {
			continue
		}
		var exists int
		if err := r.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM push_pending WHERE subscription_id = ? AND surat_id = ?`,
			sub.ID, suratID).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		if _, err := r.db.ExecContext(ctx,
			`INSERT INTO push_pending (subscription_id, surat_id, created_at) VALUES (?,?,?)`,
			sub.ID, suratID, now); err != nil {
			return err
		}
	}
	return nil
}

// Pending is one queued notification joined with its surat summary.
type Pending struct {
	ID           int64
	Subscription Subscription
	SuratID      int64
	Nomor        string
	Nama         string
	Keperluan    string
	RT           string
	RW           string
}

// TakePending claims up to limit unsent rows for the given subscription.
func (r *Repo) PendingFor(ctx context.Context, subID int64, limit int) ([]Pending, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT p.id, p.surat_id, s.nomor, s.nama, s.keperluan, s.rt, s.rw
		FROM push_pending p JOIN surat_pengantar s ON s.id = p.surat_id
		WHERE p.subscription_id = ? AND p.sent_at IS NULL
		ORDER BY p.id LIMIT ?`, subID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Pending{}
	for rows.Next() {
		var p Pending
		if err := rows.Scan(&p.ID, &p.SuratID, &p.Nomor, &p.Nama, &p.Keperluan, &p.RT, &p.RW); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) MarkSent(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	now := time.Now().UTC()
	for _, id := range ids {
		if _, err := r.db.ExecContext(ctx,
			`UPDATE push_pending SET sent_at = ? WHERE id = ?`, now, id); err != nil {
			return err
		}
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
