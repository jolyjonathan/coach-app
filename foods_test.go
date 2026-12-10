package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCiqualEmbeddedAndFolded(t *testing.T) {
	foods := ciqual()
	if len(foods) < 3000 {
		t.Fatalf("Ciqual embarquée : %d aliments", len(foods))
	}
	if foldFR("Crème brûlée, œuf") != "creme brulee, oeuf" {
		t.Fatalf("pliage des accents : %q", foldFR("Crème brûlée, œuf"))
	}
}

func TestFoodSearchCiqualAndOffCache(t *testing.T) {
	mux, cleanup := newTestServer(t)
	defer cleanup()
	cookies, _ := registerAndLogin(t, mux, "repas@example.test", "Repas-Test-2026!")

	// CA13 : 150 g de filet de poulet → valeurs Ciqual pour 100 g.
	res := doJSON(t, mux, http.MethodGet, "/api/foods/search?q=poulet+filet+cru", nil, cookies, "")
	foods, _ := res.body["foods"].([]any)
	if res.status != http.StatusOK || len(foods) == 0 {
		t.Fatalf("recherche Ciqual : %d %v", res.status, res.body)
	}
	ok := false
	for _, f := range foods {
		m := f.(map[string]any)
		if m["source"] == "ciqual" && m["name"] == "Poulet, filet sans peau cru" && m["prot"] == 23.4 {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("filet de poulet cru absent des résultats : %v", foods)
	}

	calls := 0
	off := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if !strings.HasPrefix(r.URL.Path, "/api/v2/product/3017624010701") || r.Header.Get("User-Agent") == "" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"status":1,"product":{"product_name":"Pâte à tartiner test",` +
			`"nutriments":{"energy-kcal_100g":539,"proteins_100g":6.3,"carbohydrates_100g":57.5,"sugars_100g":56.3,"fat_100g":30.9}}}`))
	}))
	defer off.Close()
	prev := offBaseURL
	offBaseURL = off.URL
	defer func() { offBaseURL = prev }()

	res = doJSON(t, mux, http.MethodGet, "/api/foods/search?barcode=3017624010701", nil, cookies, "")
	if res.status != http.StatusOK {
		t.Fatalf("code-barres : %d %v", res.status, res.body)
	}
	res = doJSON(t, mux, http.MethodGet, "/api/foods/search?barcode=3017624010701", nil, cookies, "")
	if res.status != http.StatusOK || calls != 1 {
		t.Fatalf("second appel servi par le cache : %d, %d appels", res.status, calls)
	}
	// CA13 : un produit absent de Ciqual est retrouvé par son nom dans le cache.
	res = doJSON(t, mux, http.MethodGet, "/api/foods/search?q=pate+tartiner", nil, cookies, "")
	foods, _ = res.body["foods"].([]any)
	found := false
	for _, f := range foods {
		if m := f.(map[string]any); m["source"] == "off" && m["code"] == "3017624010701" {
			found = true
		}
	}
	if !found {
		t.Fatalf("produit Open Food Facts absent de la recherche par nom : %v", res.body)
	}

	if r := doJSON(t, mux, http.MethodGet, "/api/foods/search?barcode=12ab", nil, cookies, ""); r.status != http.StatusBadRequest {
		t.Fatalf("code-barres invalide accepté : %d", r.status)
	}
	if r := doJSON(t, mux, http.MethodGet, "/api/foods/search?barcode=00000000", nil, cookies, ""); r.status != http.StatusNotFound {
		t.Fatalf("produit absent : %d", r.status)
	}
}

func TestMealsPersistInBody(t *testing.T) {
	mux, cleanup := newTestServer(t)
	defer cleanup()
	cookies, csrf := registerAndLogin(t, mux, "repas2@example.test", "Repas-Test-2026!")
	meal := map[string]any{"t": "2026-12-10T11:00:00Z", "items": []any{map[string]any{"name": "Poulet", "g": 150, "prot": 35.1, "glu": 0, "basis": "pese"}}}
	payload := map[string]any{"data": map[string]any{"body": map[string]any{"meals": []any{meal}}}}
	if r := doJSON(t, mux, http.MethodPut, "/api/data", payload, cookies, csrf); r.status != http.StatusOK {
		t.Fatalf("PUT : %d %v", r.status, r.body)
	}
	r := doJSON(t, mux, http.MethodGet, "/api/data", nil, cookies, "")
	data, _ := r.body["data"].(map[string]any)
	body, _ := data["body"].(map[string]any)
	meals, _ := body["meals"].([]any)
	if len(meals) != 1 {
		t.Fatalf("repas non relu : %v", r.body)
	}
}
