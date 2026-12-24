package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWakeHandler(t *testing.T) {
	for _, test := range []struct {
		name, method, auth string
		wakeErr            error
		status             int
		wantCall           bool
	}{
		{"wrong method", "GET", "", nil, 405, false},
		{"missing token", "POST", "", nil, 401, false},
		{"wrong token", "POST", "Bearer invalid", nil, 401, false},
		{"success", "POST", "Bearer secret", nil, 204, true},
		{"helper failure", "POST", "Bearer secret", errors.New("failed"), 502, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			called := false
			handler := wakeHandler("secret", func() error {
				called = true
				return test.wakeErr
			})
			request := httptest.NewRequest(test.method, "/wake", nil)
			request.Header.Set("Authorization", test.auth)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.status || called != test.wantCall {
				t.Fatalf("status = %d, helper called = %t", response.Code, called)
			}
		})
	}
}

func TestWakeHandlerRejectsOverlappingRequests(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	handler := wakeHandler("secret", func() error {
		select {
		case <-started:
			return nil
		default:
			close(started)
		}
		<-release
		return nil
	})
	request := httptest.NewRequest(http.MethodPost, "/wake", nil)
	request.Header.Set("Authorization", "Bearer secret")

	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), request.Clone(request.Context()))
	}()
	<-started
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	close(release)
	<-done
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}

	checkStatus(t, handler, "/wake", http.StatusNoContent)
}

func checkStatus(t *testing.T, h http.Handler, path string, want int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("POST %s returned %d, want %d", path, rec.Code, want)
	}
}

func TestWakeRetryAfterFailure(t *testing.T) {
	calls := 0
	h := wakeHandler("secret", func() error {
		calls++
		if calls == 1 {
			return errors.New("failed")
		}
		return nil
	})
	checkStatus(t, h, "/unknown", http.StatusNotFound)
	checkStatus(t, h, "/wake", http.StatusBadGateway)
	checkStatus(t, h, "/wake", http.StatusNoContent)
	if calls != 2 {
		t.Fatalf("got %d calls, want 2", calls)
	}
}
