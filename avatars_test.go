package sleeper

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAvatar(t *testing.T) {
	body := []byte("avatar-bytes")

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/abc123" {
			t.Errorf("Expected path /abc123, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer ts.Close()

	client := NewClient()
	client.avatarURL = ts.URL

	got, err := client.GetAvatar("abc123")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("Expected avatar bytes %q, got %q", body, got)
	}
}

func TestGetAvatarThumbnail(t *testing.T) {
	body := []byte("thumb-bytes")

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/thumbs/abc123" {
			t.Errorf("Expected path /thumbs/abc123, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer ts.Close()

	client := NewClient()
	client.avatarURL = ts.URL

	got, err := client.GetAvatarThumbnail("abc123")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("Expected thumbnail bytes %q, got %q", body, got)
	}
}

func TestGetAvatarError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClient()
	client.avatarURL = ts.URL

	_, err := client.GetAvatar("missing")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetAvatarThumbnailError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClient()
	client.avatarURL = ts.URL

	_, err := client.GetAvatarThumbnail("missing")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}
