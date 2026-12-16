package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNetworkControlPostsScriptAndDistinguishesFalseFromError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected method or authorization")
		}
		switch {
		case r.URL.Path == "/query" && r.PostFormValue("script") == `deck 3 get_time "remain"`:
			fmt.Fprintln(w, "120000")
		case r.URL.Path == "/execute" && r.PostFormValue("script") == "deck 3 pause":
			fmt.Fprintln(w, "false")
		case r.URL.Path == "/query" && r.PostFormValue("script") == "unknown":
			fmt.Fprintln(w, "error:-2147467259")
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer server.Close()
	client, err := NewNetworkControl(server.URL, "test-token")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if got, err := client.Query(ctx, `deck 3 get_time "remain"`); err != nil || got != "120000" {
		t.Fatalf("query = %q, %v", got, err)
	}
	if got, err := client.Execute(ctx, "deck 3 pause"); err != nil || got {
		t.Fatalf("execute = %t, %v", got, err)
	}
	if _, err := client.Query(ctx, "unknown"); !errors.Is(err, ErrScript) {
		t.Fatalf("query error = %v; want ErrScript", err)
	}
}

func TestNetworkControlDoesNotFollowRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/execute" {
			t.Errorf("redirect followed to %q", r.URL.Path)
			return
		}
		http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	client, err := NewNetworkControl(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Execute(context.Background(), "deck 3 pause"); err == nil {
		t.Fatal("expected redirect error")
	}
}

func TestSetSettingReportsIgnoredWrites(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/execute" && r.PostFormValue("script") == `setting "quantizeLoop" on`:
			fmt.Fprintln(w, "true")
		case r.URL.Path == "/query" && r.PostFormValue("script") == `setting "quantizeLoop"`:
			fmt.Fprintln(w, "off")
		default:
			t.Errorf("unexpected setting request")
		}
	}))
	defer server.Close()
	client, err := NewNetworkControl(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	on, err := Token("on")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.SetSetting(context.Background(), "quantizeLoop", on, "on"); err == nil {
		t.Fatal("expected ignored write to fail readback verification")
	}
}
