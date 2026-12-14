package database

import (
	"context"
	"testing"
)

func TestOpenTanpaURL(t *testing.T) {
	db, err := Open(context.Background(), "")
	if err != nil {
		t.Fatalf("Open(kosong) error = %v, want nil", err)
	}
	if db != nil {
		t.Fatalf("Open(kosong) = %v, want nil", db)
	}
}

func TestPingTanpaDatabase(t *testing.T) {
	var db *DB
	if err := db.Ping(context.Background()); err == nil {
		t.Fatal("Ping pada DB nil = nil, want error")
	}
}
