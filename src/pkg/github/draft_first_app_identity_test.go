package github

import (
	"context"
	"net/http/httptest"
	"testing"
)

// TestFetchPRs_DraftFirstWithAdditionalBotLogin verifies that a draft PR
// authored by an additional bot login (OAuth auth path, e.g. hive-automation[bot])
// carrying the draft-first marker produces a DraftFirst row in EnumerateActionable.
// This is the fix for tuna-os/hive#350: the ready sweep was checking only
// c.appBotLogin, but reef App uses OAuth auth where appBotLogin is empty.
func TestFetchPRs_DraftFirstWithAdditionalBotLogin(t *testing.T) {
	org, repo := "acme", "widget"
	prs := []wirePR{
		{
			Number:    1,
			Title:     "draft-first by hive-automation[bot]",
			User:      wireUser{Login: "hive-automation[bot]"},
			Draft:     true,
			CreatedAt: hoursAgo(1),
			UpdatedAt: hoursAgo(1),
			HTMLURL:   "https://github.com/acme/widget/pull/1",
			Body:      "Fixes #1\n\n<!-- hive:draft-first -->",
		},
	}
	mux := buildMux(t, org, repo, nil, prs)
	server := httptest.NewServer(mux)
	defer server.Close()

	c := newTestClient(t, server, org, []string{repo})
	// OAuth auth path: appBotLogin is empty, but additionalBotLogins contains the bot login
	c.additionalBotLogins = []string{"hive-automation[bot]"}

	result, err := c.EnumerateActionable(context.Background())
	if err != nil {
		t.Fatalf("EnumerateActionable: %v", err)
	}

	if len(result.PRs.DraftFirst) != 1 {
		t.Fatalf("DraftFirst = %d, want 1 (OAuth bot draft-first PR should produce DraftFirst row)", len(result.PRs.DraftFirst))
	}
	if result.PRs.DraftFirst[0].Number != 1 {
		t.Errorf("DraftFirst[0].Number = %d, want 1", result.PRs.DraftFirst[0].Number)
	}
	if result.PRs.DraftFirst[0].Author != "hive-automation[bot]" {
		t.Errorf("DraftFirst[0].Author = %q, want hive-automation[bot]", result.PRs.DraftFirst[0].Author)
	}
	if !result.PRs.DraftFirst[0].AppAuthored {
		t.Errorf("DraftFirst[0].AppAuthored = false, want true")
	}
	if !result.PRs.DraftFirst[0].Draft {
		t.Errorf("DraftFirst[0].Draft = false, want true")
	}
}

// TestFetchPRs_DraftFirstWithAppBotLogin verifies that a draft PR authored by
// the GitHub App bot login (App auth path) carrying the draft-first marker
// produces a DraftFirst row. This ensures backward compatibility with the
// original App auth path.
func TestFetchPRs_DraftFirstWithAppBotLogin(t *testing.T) {
	org, repo := "acme", "widget"
	prs := []wirePR{
		{
			Number:    2,
			Title:     "draft-first by acme-bot[bot]",
			User:      wireUser{Login: "acme-bot[bot]"},
			Draft:     true,
			CreatedAt: hoursAgo(1),
			UpdatedAt: hoursAgo(1),
			HTMLURL:   "https://github.com/acme/widget/pull/2",
			Body:      "Fixes #1\n\n<!-- hive:draft-first -->",
		},
	}
	mux := buildMux(t, org, repo, nil, prs)
	server := httptest.NewServer(mux)
	defer server.Close()

	c := newTestClient(t, server, org, []string{repo})
	c.appBotLogin = "acme-bot[bot]"

	result, err := c.EnumerateActionable(context.Background())
	if err != nil {
		t.Fatalf("EnumerateActionable: %v", err)
	}

	if len(result.PRs.DraftFirst) != 1 {
		t.Fatalf("DraftFirst = %d, want 1 (App bot draft-first PR should produce DraftFirst row)", len(result.PRs.DraftFirst))
	}
	if result.PRs.DraftFirst[0].Number != 2 {
		t.Errorf("DraftFirst[0].Number = %d, want 2", result.PRs.DraftFirst[0].Number)
	}
	if result.PRs.DraftFirst[0].Author != "acme-bot[bot]" {
		t.Errorf("DraftFirst[0].Author = %q, want acme-bot[bot]", result.PRs.DraftFirst[0].Author)
	}
	if !result.PRs.DraftFirst[0].AppAuthored {
		t.Errorf("DraftFirst[0].AppAuthored = false, want true")
	}
}

// TestFetchPRs_NonBotDraftFirstMarkerIgnored verifies that a draft PR authored
// by a non-bot user carrying the draft-first marker does NOT produce a
// DraftFirst row — the marker alone is insufficient, the author must be a
// configured hive bot login.
func TestFetchPRs_NonBotDraftFirstMarkerIgnored(t *testing.T) {
	org, repo := "acme", "widget"
	prs := []wirePR{
		{
			Number:    3,
			Title:     "human draft with marker",
			User:      wireUser{Login: "some-contributor"},
			Draft:     true,
			CreatedAt: hoursAgo(1),
			UpdatedAt: hoursAgo(1),
			HTMLURL:   "https://github.com/acme/widget/pull/3",
			Body:      "Fixes #1\n\n<!-- hive:draft-first -->",
		},
	}
	mux := buildMux(t, org, repo, nil, prs)
	server := httptest.NewServer(mux)
	defer server.Close()

	c := newTestClient(t, server, org, []string{repo})
	c.appBotLogin = "acme-bot[bot]"
	c.additionalBotLogins = []string{"hive-automation[bot]"}

	result, err := c.EnumerateActionable(context.Background())
	if err != nil {
		t.Fatalf("EnumerateActionable: %v", err)
	}

	if len(result.PRs.DraftFirst) != 0 {
		t.Errorf("DraftFirst = %d, want 0 (non-bot author should not produce DraftFirst row even with marker)", len(result.PRs.DraftFirst))
	}
}