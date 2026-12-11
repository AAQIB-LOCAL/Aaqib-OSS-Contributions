package audit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSearchPullRequestsPaginatesAndDeduplicates(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" { t.Fatalf("missing bearer token") }
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		calls.Add(1)
		items := make([]SearchPullRequest, 0)
		if page == 1 {
			for i := int64(1); i <= 100; i++ { id := i; items = append(items, SearchPullRequest{ID: &id, Number: i}) }
		} else {
			id := int64(101)
			items = append(items, SearchPullRequest{ID: &id, Number: 101})
		}
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{TotalCount: int64Pointer(101), Items: items})
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	count, items, err := client.SearchPullRequests(context.Background(), "author:test is:pr")
	if err != nil { t.Fatal(err) }
	if count != 101 || len(items) != 101 || calls.Load() != 2 { t.Fatalf("count=%d items=%d calls=%d", count, len(items), calls.Load()) }
}

func TestSearchPullRequestsRetriesIncompleteResultsWithBackoff(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{TotalCount: int64Pointer(0), IncompleteResults: true, Items: []SearchPullRequest{}})
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	_, _, err := client.SearchPullRequests(context.Background(), "author:test is:pr")
	if err == nil || calls.Load() != maxSearchAttempts { t.Fatalf("err=%v calls=%d", err, calls.Load()) }
}

func TestSearchPullRequestsRejectsOversizedNonMergedQueries(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{TotalCount: int64Pointer(1001), Items: []SearchPullRequest{}})
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	_, _, err := client.SearchPullRequests(context.Background(), "author:test is:pr")
	if err == nil || calls.Load() != 1 { t.Fatalf("err=%v calls=%d; expected immediate rejection after one request", err, calls.Load()) }
}

func parseMergedSearchRange(query string) (time.Time, time.Time, bool) {
	index := strings.LastIndex(query, "merged:")
	if index < 0 {
		return time.Time{}, time.Time{}, false
	}
	parts := strings.Fields(query[index+len("merged:"):])
	if len(parts) == 0 {
		return time.Time{}, time.Time{}, false
	}
	bounds := strings.Split(parts[0], "..")
	if len(bounds) != 2 {
		return time.Time{}, time.Time{}, false
	}
	start, startErr := time.Parse(time.RFC3339, bounds[0])
	end, endErr := time.Parse(time.RFC3339, bounds[1])
	if startErr != nil || endErr != nil {
		return time.Time{}, time.Time{}, false
	}
	return start, end, true
}

func TestSearchPullRequestsRecursivelyPartitionsMergedResultsBeyondOneThousand(t *testing.T) {
	var calls atomic.Int32
	var rootEnd time.Time
	var leafRanges [][2]time.Time
	epoch := time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		query := r.URL.Query().Get("q")
		if !strings.Contains(query, "author:test") || !strings.Contains(query, "is:merged") {
			t.Errorf("unexpected merged search query: %q", query)
			http.Error(w, "unexpected query", http.StatusBadRequest)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		start, end, ok := parseMergedSearchRange(query)
		if !ok {
			t.Errorf("query is missing a valid merged time range: %q", query)
			http.Error(w, "missing time range", http.StatusBadRequest)
			return
		}
		spanSeconds := int64(end.Sub(start) / time.Second)

		var total, idBase int64
		switch {
		case spanSeconds > 1_500_000_000:
			rootEnd = end
			total, idBase = 2101, 9001
		case spanSeconds > 500_000_000:
			if start.Equal(epoch) {
				total, idBase = 1050, 9001
			} else {
				total, idBase = 1051, 9001
			}
		default:
			firstMid := epoch.Add(time.Duration(int64(rootEnd.Sub(epoch)/time.Second)/2) * time.Second)
			rightStart := firstMid.Add(time.Second)
			rightMid := rightStart.Add(time.Duration(int64(rootEnd.Sub(rightStart)/time.Second)/2) * time.Second)
			switch {
			case start.Equal(epoch):
				total, idBase = 525, 1
			case start.After(epoch) && !start.After(firstMid):
				total, idBase = 525, 526
			case start.Equal(rightStart):
				total, idBase = 525, 1051
			case start.After(rightMid):
				total, idBase = 526, 1576
			default:
				t.Errorf("unexpected leaf search range %s..%s", start, end)
				total, idBase = 0, 0
			}
			if page == 1 {
				leafRanges = append(leafRanges, [2]time.Time{start, end})
			}
		}

		offset := int64((page - 1) * searchPageSize)
		limit := offset + searchPageSize
		if limit > total {
			limit = total
		}
		items := make([]SearchPullRequest, 0, limit-offset)
		for index := offset; index < limit; index++ {
			id := idBase + index
			items = append(items, SearchPullRequest{ID: &id, Number: id})
		}
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{
			TotalCount: int64Pointer(total),
			Items:      items,
		})
	}))
	defer server.Close()

	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	count, items, err := client.SearchPullRequests(context.Background(), "author:test is:pr is:merged")
	if err != nil {
		t.Fatal(err)
	}
	if count != 2101 || len(items) != 2101 {
		t.Fatalf("count=%d items=%d, want 2101 complete merged PRs", count, len(items))
	}
	if calls.Load() != 27 {
		t.Fatalf("calls=%d, want 27 requests across two recursive splits and four paginated leaves", calls.Load())
	}
	if len(leafRanges) != 4 {
		t.Fatalf("got %d leaf ranges, want 4: %#v", len(leafRanges), leafRanges)
	}
	if !leafRanges[0][0].Equal(epoch) || !leafRanges[3][1].Equal(rootEnd) {
		t.Fatalf("partition leaves do not cover the full root interval: %#v", leafRanges)
	}
	for index := 1; index < len(leafRanges); index++ {
		if !leafRanges[index-1][1].Add(time.Second).Equal(leafRanges[index][0]) {
			t.Fatalf("partition leaves are not contiguous and disjoint: %#v", leafRanges)
		}
	}
}

func TestSearchPullRequestsFailsWhenPartitionCountsDoNotReconcile(t *testing.T) {
	base := time.Date(2026, time.December, 11, 5, 0, 0, 0, time.UTC)
	end := base.Add(10 * time.Second)
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		start, queryEnd, ok := parseMergedSearchRange(r.URL.Query().Get("q"))
		if !ok {
			t.Errorf("query is missing a valid merged time range: %q", r.URL.Query().Get("q"))
			http.Error(w, "missing time range", http.StatusBadRequest)
			return
		}
		total, idBase := int64(500), int64(501)
		if start.Equal(base) && queryEnd.Equal(end) {
			total, idBase = 1001, 9001
		} else if start.Equal(base) {
			total, idBase = 500, 1
		}
		offset := int64((page - 1) * searchPageSize)
		limit := offset + searchPageSize
		if limit > total {
			limit = total
		}
		items := make([]SearchPullRequest, 0, limit-offset)
		for index := offset; index < limit; index++ {
			id := idBase + index
			items = append(items, SearchPullRequest{ID: &id, Number: id})
		}
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{TotalCount: int64Pointer(total), Items: items})
	}))
	defer server.Close()

	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	count, items, err := client.searchPullRequestsByMergeTimeRange(
		context.Background(),
		"author:test is:pr is:merged",
		base,
		end,
	)
	if err == nil || !strings.Contains(err.Error(), "result count changed from 1001 to 1000") {
		t.Fatalf("err=%v, want a parent/child count reconciliation error", err)
	}
	if count != 0 || len(items) != 0 {
		t.Fatalf("returned partial results after reconciliation failure: count=%d items=%d", count, len(items))
	}
	if calls.Load() != 11 {
		t.Fatalf("calls=%d, want one parent query and ten leaf pagination requests", calls.Load())
	}
}

func TestSearchPullRequestsRejectsUnpartitionableSingleSecond(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{
			TotalCount: int64Pointer(1001),
			Items:      []SearchPullRequest{},
		})
	}))
	defer server.Close()

	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	timestamp := time.Date(2026, time.December, 11, 5, 0, 0, 0, time.UTC)
	_, _, err := client.searchPullRequestsByMergeTimeRange(
		context.Background(),
		"author:test is:pr is:merged",
		timestamp,
		timestamp,
	)
	if err == nil || !strings.Contains(err.Error(), "one-second precision") {
		t.Fatalf("err=%v, want an explicit one-second precision limit error", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls=%d, want one failed single-second query", calls.Load())
	}
}

func TestHistoricalRepository404IsRetainedButLive404Fails(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	historical, err := client.ResolveRepositoryMetadata(context.Background(), []string{"deleted/repo"}, nil, map[string]struct{}{})
	if err != nil || historical["deleted/repo"] != nil { t.Fatalf("historical 404 not retained: metadata=%v err=%v", historical, err) }
	_, err = client.ResolveRepositoryMetadata(context.Background(), []string{"new/repo"}, nil, map[string]struct{}{"new/repo": {}})
	if err == nil { t.Fatal("live repository 404 should fail") }
}

func TestAuthoredPullRequestCountUsesUnauthenticatedSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" { t.Fatal("auth header must not be sent for public count") }
		if r.URL.Query().Get("q") != "author:Aaqibhafeezkhan is:pr" || r.URL.Query().Get("per_page") != "1" || r.URL.Query().Get("page") != "1" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte("{\"total_count\":27}"))
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	count, err := client.FetchAuthoredPullRequestCount(context.Background(), "Aaqibhafeezkhan")
	if err != nil || count != 27 { t.Fatalf("count=%d err=%v", count, err) }
}


func TestSearchPullRequestsRetriesSecondaryRateLimitAndHonorsRetryAfter(t *testing.T) {
	var calls atomic.Int32
	var delays []time.Duration
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "75")
			w.Header().Set("X-RateLimit-Remaining", "0")
			http.Error(w, "You have exceeded a secondary rate limit.", http.StatusForbidden)
			return
		}
		_ = json.NewEncoder(w).Encode(GitHubSearchResponse{TotalCount: int64Pointer(0), Items: []SearchPullRequest{}})
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	client.Wait = func(_ context.Context, delay time.Duration) error { delays = append(delays, delay); return nil }
	count, items, err := client.SearchPullRequests(context.Background(), "author:test is:pr")
	if err != nil { t.Fatal(err) }
	if count != 0 || len(items) != 0 || calls.Load() != 2 { t.Fatalf("count=%d items=%d calls=%d", count, len(items), calls.Load()) }
	if len(delays) != 1 || delays[0] < 75*time.Second { t.Fatalf("retry delays = %v, want at least 75s", delays) }
}

func TestSearchPullRequestsDoesNotRetryUnauthorized(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Error(w, "bad credentials", http.StatusUnauthorized)
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	client.Wait = func(context.Context, time.Duration) error { t.Fatal("unexpected retry wait"); return nil }
	_, _, err := client.SearchPullRequests(context.Background(), "author:test is:pr")
	if err == nil || calls.Load() != 1 { t.Fatalf("err=%v calls=%d", err, calls.Load()) }
}


func TestAuthoredPullRequestCountRetriesSecondaryRateLimit(t *testing.T) {
	var calls atomic.Int32
	var delays []time.Duration
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "You have exceeded a secondary rate limit.", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte("{\"total_count\":42}"))
	}))
	defer server.Close()
	client := NewGitHubClient("test-token")
	client.APIBaseURL = server.URL
	client.Wait = func(_ context.Context, delay time.Duration) error { delays = append(delays, delay); return nil }
	count, err := client.FetchAuthoredPullRequestCount(context.Background(), "test")
	if err != nil { t.Fatal(err) }
	if count != 42 || calls.Load() != 2 { t.Fatalf("count=%d calls=%d", count, calls.Load()) }
	if len(delays) != 1 || delays[0] < 60*time.Second { t.Fatalf("retry delays=%v; want at least 60s", delays) }
}

func int64Pointer(value int64) *int64 { return &value }
