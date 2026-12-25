package push

import (
	"testing"
	"time"
)

func TestNormalizeDays(t *testing.T) {
	cases := map[string]string{
		"":        "",
		"1,1,1":   "1",
		"5,3,1":   "1,3,5",
		"7":       "7",
		" 2 , 4 ": "2,4",
		"1,9":     "1,9", // invalid, rejected by validDays
		"abc":     "abc",
	}
	for in, want := range cases {
		if got := normalizeDays(in); got != want {
			t.Errorf("normalizeDays(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidDays(t *testing.T) {
	for _, ok := range []string{"", "1", "1,2,7"} {
		if !validDays(ok) {
			t.Errorf("validDays(%q) = false", ok)
		}
	}
	for _, bad := range []string{"0", "8", "1,9", "11", "a"} {
		if validDays(bad) {
			t.Errorf("validDays(%q) = true", bad)
		}
	}
}

func TestDue(t *testing.T) {
	jkt, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Skip("no tzdata")
	}

	sub := Subscription{Days: "", TimeHM: "08:00", TZ: "Asia/Jakarta"}

	at := func(h, m int) time.Time { return time.Date(2026, 12, 21, h, m, 0, 0, jkt) } // Monday

	if !sub.Due(at(8, 0)) {
		t.Error("08:00 with empty days should be due")
	}
	if !sub.Due(at(8, 59)) {
		t.Error("08:59 should still be inside the default 1h window")
	}
	if sub.Due(at(9, 0)) {
		t.Error("09:00 is outside the default 1h window")
	}
	if sub.Due(at(7, 59)) {
		t.Error("07:59 is before the window")
	}

	sub.Days = "1,3,5" // Mon, Wed, Fri
	if !sub.Due(at(8, 30)) {
		t.Error("Monday is in days")
	}
	if sub.Due(time.Date(2026, 12, 22, 8, 30, 0, 0, jkt)) {
		t.Error("Tuesday is not in days")
	}
}

func TestDueRange(t *testing.T) {
	jkt, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Skip("no tzdata")
	}
	at := func(h, m int) time.Time { return time.Date(2026, 12, 21, h, m, 0, 0, jkt) }

	sub := Subscription{Days: "", TimeHM: "08:00", EndHM: "17:00", TZ: "Asia/Jakarta"}
	for _, c := range []struct {
		h, m int
		want bool
	}{{7, 59, false}, {8, 0, true}, {12, 30, true}, {16, 59, true}, {17, 0, false}} {
		if got := sub.Due(at(c.h, c.m)); got != c.want {
			t.Errorf("Due(%02d:%02d) = %v, want %v", c.h, c.m, got, c.want)
		}
	}
}

func TestInputNormalize(t *testing.T) {
	in := Input{Endpoint: " https://x ", Keys: SubscriptionKey{P256dh: " k ", Auth: " a "}, Days: "5,1,1"}
	if err := in.normalize(); err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if in.Days != "1,5" {
		t.Errorf("days = %q, want 1,5", in.Days)
	}
	if in.TimeHM != "08:00" {
		t.Errorf("default time = %q, want 08:00", in.TimeHM)
	}
	if in.TZ != "Asia/Jakarta" {
		t.Errorf("default tz = %q", in.TZ)
	}

	bad := Input{Endpoint: "https://x", TimeHM: "9:5"}
	_ = bad
	if err := (&Input{Endpoint: "https://x", TimeHM: "99:99"}).normalize(); err == nil {
		t.Error("bad time should fail")
	}
	if err := (&Input{Endpoint: "https://x", Days: "9"}).normalize(); err == nil {
		t.Error("bad days should fail")
	}
	if err := (&Input{Endpoint: "https://x", TimeHM: "17:00", EndHM: "08:00"}).normalize(); err == nil {
		t.Error("reversed range should fail")
	}
	if err := (&Input{}).normalize(); err == nil {
		t.Error("missing endpoint should fail")
	}
}

func TestNotificationPayload(t *testing.T) {
	one := notificationPayload([]Pending{{Nama: "Budi", RT: "002", Keperluan: "Sekolah"}})
	want := "Dari Budi (RT 002). Keperluan: Sekolah."
	if one.Title != "Permohonan surat baru" || one.Body != want || one.URL != "/admin/surat-pengantar" {
		t.Errorf("unexpected payload %+v", one)
	}

	many := notificationPayload([]Pending{
		{Nama: "Budi", RT: "002", Keperluan: "Sekolah"},
		{Nama: "Siti", RT: "001", Keperluan: "Bansos"},
		{Nama: "Agus", RT: "003", Keperluan: "SKCK"},
	})
	if many.Title != "3 permohonan surat baru" || many.Count != 3 {
		t.Errorf("grouped payload = %+v", many)
	}
	if many.Body != "Terbaru dari Budi. Buka panel untuk memeriksa semuanya." {
		t.Errorf("grouped body = %q", many.Body)
	}
}
