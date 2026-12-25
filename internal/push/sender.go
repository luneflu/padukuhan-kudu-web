package push

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"padukuhan-kudu-web/internal/api"
)

// Sender sends queued notifications to subscriptions whose schedule is due.
type Sender struct {
	repo  *Repo
	vapid VAPID
}

// VAPID holds the Web Push keys from the environment.
type VAPID struct {
	Public  string
	Private string
	Subject string
}

// Enabled reports whether push can actually be sent.
func (v VAPID) Enabled() bool { return v.Public != "" && v.Private != "" }

func NewSender(repo *Repo, vapid VAPID) *Sender {
	return &Sender{repo: repo, vapid: vapid}
}

// Run ticks every 30s until ctx is cancelled.
func (s *Sender) Run(ctx context.Context) {
	if !s.vapid.Enabled() {
		log.Println("push: VAPID keys missing, notifications disabled")
		return
	}
	// Delivery happens on enqueue; this is only a retry for failed sends.
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.Sweep(ctx); err != nil {
				log.Printf("push: sweep: %v", err)
			}
		}
	}
}

// Sweep sends everything due right now. Exported for tests and the /test route.
func (s *Sender) Sweep(ctx context.Context) error {
	subs, err := s.repo.List(ctx)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, sub := range subs {
		if !sub.Enabled || !sub.Due(now) {
			continue
		}
		if err := s.Deliver(ctx, sub); err != nil {
			log.Printf("push: deliver %d: %v", sub.ID, err)
		}
	}
	return nil
}

// send posts one payload to the browser push service.
func (s *Sender) send(ctx context.Context, sub Subscription, payload []byte) error {
	res, err := webpush.SendNotification(payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		Subscriber:      s.vapid.Subject,
		VAPIDPublicKey:  s.vapid.Public,
		VAPIDPrivateKey: s.vapid.Private,
		TTL:             86400,
	})
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// 404/410 means the browser dropped the subscription.
	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone {
		return s.repo.Delete(ctx, sub.Endpoint)
	}
	if res.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return fmt.Errorf("push service %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// SendTest delivers one immediate notification, ignoring the queue and schedule.
func (s *Sender) SendTest(ctx context.Context, sub Subscription) error {
	payload, err := json.Marshal(payloadBody{
		Title: "Notifikasi uji",
		Body:  "Kalau pesan ini muncul, notifikasi surat baru sudah aktif di perangkat ini.",
		URL:   "/admin/pengaturan",
		Tag:   "admin-test",
		Count: 1,
	})
	if err != nil {
		return err
	}
	return s.send(ctx, sub, payload)
}

// Deliver sends all unsent notifications for one subscription.
func (s *Sender) Deliver(ctx context.Context, sub Subscription) error {
	items, err := s.repo.PendingFor(ctx, sub.ID, 20)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}

	payload, err := json.Marshal(notificationPayload(items))
	if err != nil {
		return err
	}
	if err := s.send(ctx, sub, payload); err != nil {
		return err
	}

	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	if err := s.repo.MarkSent(ctx, ids); err != nil {
		return err
	}
	return s.repo.TouchSent(ctx, sub.ID)
}

type payloadBody struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// notificationPayload turns queued surat into one notification body.
// Reads like a sentence a person would say, not a log line.
func notificationPayload(items []Pending) payloadBody {
	first := items[0]

	if len(items) == 1 {
		body := "Dari " + first.Nama
		if first.RT != "" {
			body += " (RT " + first.RT + ")"
		}
		if first.Keperluan != "" {
			body += ". Keperluan: " + first.Keperluan + "."
		} else {
			body += "."
		}
		return payloadBody{
			Title: "Permohonan surat baru",
			Body:  body,
			URL:   "/admin/surat-pengantar",
			Tag:   "surat-pengantar",
			Count: 1,
		}
	}

	return payloadBody{
		Title: itoa(len(items)) + " permohonan surat baru",
		Body:  "Terbaru dari " + first.Nama + ". Buka panel untuk memeriksa semuanya.",
		URL:   "/admin/surat-pengantar",
		Tag:   "surat-pengantar",
		Count: len(items),
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// Handler exposes the subscription endpoints.
type Handler struct {
	repo   *Repo
	sender *Sender
	vapid  VAPID
}

func NewHandler(repo *Repo, sender *Sender, vapid VAPID) *Handler {
	return &Handler{repo: repo, sender: sender, vapid: vapid}
}

// Key returns the VAPID public key the browser needs to subscribe.
func (h *Handler) Key(w http.ResponseWriter, r *http.Request) {
	if !h.vapid.Enabled() {
		api.Fail(w, 0, ErrPushDisabled)
		return
	}
	api.OK(w, map[string]string{"public_key": h.vapid.Public})
}

func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	sub, err := h.repo.Upsert(r.Context(), in)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, sub)
}

func (h *Handler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	if err := h.repo.Delete(r.Context(), in.Endpoint); err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.NoContent(w)
}

// Test sends pending notifications immediately, ignoring the schedule.
func (h *Handler) Test(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	sub, err := h.repo.get(r.Context(), in.Endpoint)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	if err := h.sender.SendTest(r.Context(), sub); err != nil {
		log.Printf("push: test %d: %v", sub.ID, err)
		api.Error(w, http.StatusBadGateway, "Notifikasi gagal dikirim: "+err.Error())
		return
	}
	api.OK(w, map[string]string{"message": "Notifikasi uji dikirim."})
}
