package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const testTokenKey = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

func TestWorkoutStoredEncrypted(t *testing.T) {
	resetDBTables(t)
	uid := "u-crypto"
	payload := map[string]any{"body": map[string]any{"weights": []float64{80.5}}}
	if err := saveWorkout(uid, payload); err != nil {
		t.Fatalf("saveWorkout: %v", err)
	}

	var raw []byte
	if err := dbConn.QueryRow(`SELECT data FROM workouts WHERE user_id=?`, uid).Scan(&raw); err != nil {
		t.Fatalf("lecture brute: %v", err)
	}
	if bytes.Contains(raw, []byte("weights")) || bytes.Contains(raw, []byte("80.5")) {
		t.Fatalf("le blob est lisible en base : %s", raw)
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil || !strings.HasPrefix(s, encPrefix) {
		t.Fatalf("format stocké inattendu : %s", raw)
	}

	got, err := loadWorkout(uid)
	if err != nil {
		t.Fatalf("loadWorkout: %v", err)
	}
	want, _ := json.Marshal(payload)
	if !bytes.Equal(got, want) {
		t.Fatalf("aller-retour : got %s, want %s", got, want)
	}
}

func TestWorkoutLegacyCleartextReadable(t *testing.T) {
	resetDBTables(t)
	uid := "u-legacy"
	plain := []byte(`{"profile":{"goal":"hypertrophie"}}`)
	if _, err := dbConn.Exec(`INSERT INTO workouts (user_id,data,updated_at) VALUES (?,?,NOW(6))`, uid, plain); err != nil {
		t.Fatalf("insert: %v", err)
	}
	got, err := loadWorkout(uid)
	if err != nil {
		t.Fatalf("loadWorkout: %v", err)
	}
	var a, b any
	_ = json.Unmarshal(got, &a)
	_ = json.Unmarshal(plain, &b)
	ga, _ := json.Marshal(a)
	gb, _ := json.Marshal(b)
	if !bytes.Equal(ga, gb) {
		t.Fatalf("got %s", got)
	}
}

func TestOpenWorkoutWrongKeyFails(t *testing.T) {
	other, err := newAEADFromHexKey(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	enc, err := encryptWithAEAD(other, `{"x":1}`)
	if err != nil {
		t.Fatal(err)
	}
	stored, _ := json.Marshal(enc)
	if _, err := openWorkout(stored); err == nil {
		t.Fatal("un blob chiffré avec une autre clé ne doit pas s'ouvrir")
	}
}
