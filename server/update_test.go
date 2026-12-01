package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/selfupdate"
)

func TestUpdateStreamAuthShutdownAndRevocation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &Server{
		ctx:    ctx,
		jwtKey: []byte("0123456789abcdef0123456789abcdef"),
	}

	// Unauthenticated requests must be rejected before starting the stream.
	rec := httptest.NewRecorder()
	s.updateStream(rec, httptest.NewRequest(http.MethodGet, "/api/update/stream", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status=%d, want 401", rec.Code)
	}

	tok, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Server context cancellation must exit updateStream promptly so
	// http.Server.Shutdown does not stall for 10s on self-update restart.
	done := make(chan struct{})
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/update/stream", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	go func() {
		defer close(done)
		s.updateStream(rec, req)
	}()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("updateStream did not exit when s.ctx was canceled")
	}
	if !strings.Contains(rec.Body.String(), "data: ") {
		t.Errorf("expected initial SSE snapshot frame, got %q", rec.Body.String())
	}

	// 2. Password version bump revokes the active SSE session on next broadcast.
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	s2 := &Server{
		ctx:    ctx2,
		jwtKey: []byte("0123456789abcdef0123456789abcdef"),
	}
	tok2, err := signJWTVersion(s2.jwtKey, 0)
	if err != nil {
		t.Fatal(err)
	}
	done2 := make(chan struct{})
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/update/stream", nil)
	req2.Header.Set("Authorization", "Bearer "+tok2)
	go func() {
		defer close(done2)
		s2.updateStream(rec2, req2)
	}()
	time.Sleep(30 * time.Millisecond)
	s2.applyPasswordVersion(1)
	updHub.publish(selfupdate.PhaseDownload, 10, "tick")
	select {
	case <-done2:
	case <-time.After(2 * time.Second):
		t.Fatal("updateStream did not exit after password version revocation")
	}
}

func TestUpdateApplyValidationAndConcurrency(t *testing.T) {
	origVersion := BuildVersion
	origCache := relCache
	origHub := updHub
	defer func() {
		BuildVersion = origVersion
		relCache = origCache
		updHub = origHub
	}()

	relCache = &releaseCache{
		fetch: func(context.Context, *http.Client) (*selfupdate.Release, error) {
			return &selfupdate.Release{TagName: "v0.8.0"}, nil
		},
	}
	updHub = &updateHub{
		cur:  updateProgress{Phase: selfupdate.PhaseIdle, Percent: -1},
		subs: map[chan updateProgress]struct{}{},
	}
	s := &Server{m: &Manager{}}

	// Non-tagged dev builds must refuse one-click update with 400.
	BuildVersion = "dev"
	rec := httptest.NewRecorder()
	s.updateApply(rec, httptest.NewRequest(http.MethodPost, "/api/update/apply", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("dev build status=%d, want 400 (body=%s)", rec.Code, rec.Body.String())
	}

	// Already on latest version must return 400.
	BuildVersion = "0.8.0"
	rec = httptest.NewRecorder()
	s.updateApply(rec, httptest.NewRequest(http.MethodPost, "/api/update/apply", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("latest build status=%d, want 400 (body=%s)", rec.Code, rec.Body.String())
	}

	// Concurrent update must be rejected with 409 Conflict.
	BuildVersion = "0.7.0"
	if !updHub.begin("v0.8.0") {
		t.Fatal("expected updHub.begin to succeed")
	}
	rec = httptest.NewRecorder()
	s.updateApply(rec, httptest.NewRequest(http.MethodPost, "/api/update/apply", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("concurrent apply status=%d, want 409 (body=%s)", rec.Code, rec.Body.String())
	}
}
