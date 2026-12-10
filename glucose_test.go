package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func ahaeGlucose(units string, points ...string) string {
	return `{"data":{"metrics":[{"name":"blood_glucose","units":"` + units + `","data":[` +
		strings.Join(points, ",") + `]}]}}`
}

func TestParseGlucoseFromAHAE(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	raw := ahaeGlucose("mmol<180.15588000005408>/L",
		`{"date":"2026-12-10 08:00:00 +0100","qty":5.5}`,
		`{"date":"2026-12-10 08:00:00 +0100","qty":5.6}`,
		`{"date":"2026-12-10 08:05:00 +0100","qty":0.2}`,
		`{"date":"pas une date","qty":6}`,
		`{"date":"2030-01-01 08:00:00 +0100","qty":6}`,
	)
	got, ignored := parseGlucoseFromAHAE([]byte(raw), now)
	if len(got) != 1 || ignored != 3 {
		t.Fatalf("échantillons = %v, ignorés = %d", got, ignored)
	}
	if got[0].MgDL != 100.9 || !got[0].T.Equal(time.Date(2026, 12, 10, 7, 0, 0, 0, time.UTC)) {
		t.Fatalf("conversion ou horodatage faux : %+v", got[0])
	}
	if g, _ := parseGlucoseFromAHAE([]byte(ahaeGlucose("furlongs", `{"date":"2026-12-10 08:00:00 +0100","qty":5}`)), now); len(g) != 0 {
		t.Fatalf("unité inconnue acceptée : %v", g)
	}
}

func TestGlucoseGapsAndSummary(t *testing.T) {
	t0 := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	var s []GlucoseSample
	for i := 0; i < 6; i++ {
		s = append(s, GlucoseSample{T: t0.Add(time.Duration(i*5) * time.Minute), MgDL: float64(60 + i*30)})
	}
	s = append(s, GlucoseSample{T: t0.Add(90 * time.Minute), MgDL: 120})
	to := t0.Add(95 * time.Minute)
	gaps := glucoseGaps(s, t0, to)
	if len(gaps) != 1 || !gaps[0].From.Equal(t0.Add(25*time.Minute)) || !gaps[0].To.Equal(t0.Add(90*time.Minute)) {
		t.Fatalf("trous = %+v", gaps)
	}
	sum := summarizeGlucose(s, to, 70, 180)
	if sum.BelowMin != 5 || sum.AboveMin != 15 || sum.CoveredMin != 45 {
		t.Fatalf("bilan = %+v", sum)
	}
}

func TestGlucoseWebhookStoresEncryptedIdempotentAndIsErasable(t *testing.T) {
	mux, cleanup := newTestServer(t)
	defer cleanup()
	email := "glucose@example.test"
	cookies, _ := registerAndLogin(t, mux, email, "Glucose-Test-2026!")
	usersMu.Lock()
	u := usersByEm[email]
	u.PhysioWebhookSecret = "secret-de-test-glucose"
	uid := u.ID
	usersMu.Unlock()

	now := time.Now().UTC().Truncate(time.Minute)
	var pts []string
	for i := 0; i < 4; i++ {
		ts := now.Add(-time.Duration(60-i*5) * time.Minute).Format("2006-01-02 15:04:05 -0700")
		pts = append(pts, fmt.Sprintf(`{"date":%q,"qty":%d}`, ts, 90+i*10))
	}
	body := ahaeGlucose("mg/dL", pts...)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/physio/webhook/"+uid+"/secret-de-test-glucose", strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"glucose":4`) {
			t.Fatalf("envoi %d : %d %s", i+1, rec.Code, rec.Body.String())
		}
	}

	integ := doJSON(t, mux, http.MethodGet, "/api/physio/integrations", nil, cookies, "")
	wh, _ := integ.body["integrations"].(map[string]any)["webhook"].(map[string]any)
	rc, _ := wh["glucose"].(map[string]any)
	if wh["lastSync"] == nil || rc["total"] != float64(4) || rc["last24h"] != float64(4) || rc["lastSample"] == nil {
		t.Fatalf("dernière réception : %v", wh)
	}

	var n int
	if err := dbConn.QueryRow(`SELECT COUNT(*) FROM glucose_samples WHERE user_id=?`, uid).Scan(&n); err != nil || n != 4 {
		t.Fatalf("CA8 : %d lignes après deux envois (err %v), 4 attendues", n, err)
	}
	var stored string
	if err := dbConn.QueryRow(`SELECT val FROM glucose_samples WHERE user_id=? LIMIT 1`, uid).Scan(&stored); err != nil || !strings.HasPrefix(stored, encPrefix) {
		t.Fatalf("CA12 : valeur stockée en clair : %q (err %v)", stored, err)
	}

	from := now.Add(-2 * time.Hour).Format(time.RFC3339)
	to := now.Format(time.RFC3339)
	res := doJSON(t, mux, http.MethodGet, "/api/glucose?from="+from+"&to="+to+"&low=95&high=115", nil, cookies, "")
	if res.status != http.StatusOK {
		t.Fatalf("GET /api/glucose : %d %v", res.status, res.body)
	}
	if samples, _ := res.body["samples"].([]any); len(samples) != 4 {
		t.Fatalf("échantillons rendus : %v", res.body["samples"])
	}
	if gaps, _ := res.body["gaps"].([]any); len(gaps) == 0 {
		t.Fatalf("le trou avant la première mesure n'est pas signalé")
	}
	if _, ok := res.body["summary"]; !ok {
		t.Fatalf("bilan absent malgré les seuils")
	}

	exp := doJSON(t, mux, http.MethodGet, "/api/export", nil, cookies, "")
	if g, _ := exp.body["glucose"].([]any); len(g) != 4 {
		t.Fatalf("CA12 : export sans le glucose : %v", exp.body["glucose"])
	}

	if err := deleteUserDataFiles(uid); err != nil {
		t.Fatalf("suppression : %v", err)
	}
	if err := dbConn.QueryRow(`SELECT COUNT(*) FROM glucose_samples WHERE user_id=?`, uid).Scan(&n); err != nil || n != 0 {
		t.Fatalf("CA12 : %d lignes après suppression", n)
	}
}

func TestGlucoseRangeRequiresConsentAndBoundedRange(t *testing.T) {
	mux, cleanup := newTestServer(t)
	defer cleanup()
	email := "glucose-garde@example.test"
	cookies, _ := registerAndLogin(t, mux, email, "Glucose-Test-2026!")
	now := time.Now().UTC()
	long := "/api/glucose?from=" + now.AddDate(0, 0, -30).Format(time.RFC3339) + "&to=" + now.Format(time.RFC3339)
	if res := doJSON(t, mux, http.MethodGet, long, nil, cookies, ""); res.status != http.StatusBadRequest {
		t.Fatalf("période de 30 jours acceptée : %d", res.status)
	}
	usersMu.Lock()
	usersByEm[email].HealthConsent = nil
	usersMu.Unlock()
	short := "/api/glucose?from=" + now.Add(-time.Hour).Format(time.RFC3339) + "&to=" + now.Format(time.RFC3339)
	if res := doJSON(t, mux, http.MethodGet, short, nil, cookies, ""); res.status != http.StatusForbidden {
		t.Fatalf("lecture sans consentement : %d", res.status)
	}
	if res := doJSON(t, mux, http.MethodGet, short, nil, nil, ""); res.status != http.StatusUnauthorized {
		t.Fatalf("lecture anonyme : %d", res.status)
	}
}

// CA12 : le seul envoi sortant porteur de données (vers le frigo, auto-hébergé)
// ne doit jamais embarquer de glucose. Garde-fou structurel sur le JSON émis.
func TestFridgePayloadCarriesNoGlucose(t *testing.T) {
	b, _ := json.Marshal(fridgePayload{
		Seances: []fridgeSeance{{ExternalID: "x", Day: "2026-12-10", Kind: "course"}},
		Energie: []fridgeEnergie{{Day: "2026-12-10", KcalDepense: 300}},
	})
	if s := strings.ToLower(string(b)); strings.Contains(s, "gluc") || strings.Contains(s, "mg/dl") {
		t.Fatalf("charge frigo avec du glucose : %s", s)
	}
}

func TestGlucoseWebhookAcceptsBatchAboveGlobalBodyCap(t *testing.T) {
	mux, cleanup := newTestServer(t)
	defer cleanup()
	handler := maxBody(1 << 20)(mux)
	email := "glucose-gros@example.test"
	registerAndLogin(t, mux, email, "Glucose-Test-2026!")
	usersMu.Lock()
	u := usersByEm[email]
	u.PhysioWebhookSecret = "secret-de-test-gros"
	uid := u.ID
	usersMu.Unlock()

	now := time.Now().UTC().Truncate(time.Minute)
	var pts []string
	for i := 0; i < 15000; i++ {
		ts := now.Add(-time.Duration(i) * time.Minute).Format("2006-01-02 15:04:05 -0700")
		pts = append(pts, fmt.Sprintf(`{"date":%q,"qty":%d,"source":"capteur de glycémie en continu"}`, ts, 100+i%50))
	}
	body := ahaeGlucose("mg/dL", pts...)
	if len(body) <= 1<<20 {
		t.Fatalf("envoi de test trop petit : %d octets", len(body))
	}
	url := "/api/physio/webhook/" + uid + "/secret-de-test-gros"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, url, strings.NewReader(body)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"glucose":15000`) {
		t.Fatalf("envoi de %d octets : %d %s", len(body), rec.Code, rec.Body.String())
	}

	huge := strings.Repeat(" ", physioWebhookMaxBody+1)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, url, strings.NewReader(huge)))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("envoi au-delà de la limite : %d %s", rec.Code, rec.Body.String())
	}
}
