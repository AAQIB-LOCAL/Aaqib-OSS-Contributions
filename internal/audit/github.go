package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultGitHubAPIBase = "https://api.github.com"
	githubAPIVersion     = "2022-11-28"
	maxSearchAttempts    = 4
	searchPageSize       = 100
	searchResultLimit    = 1000
	rateLimitBaseDelay   = time.Minute
)

type APIError struct {
	StatusCode int
	Body string
	RetryAfter time.Duration
	RateLimitReset time.Time
	RateLimitRemaining string
	RateLimitResource string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("GitHub API %d: %s", e.StatusCode, e.Body)
}

type GitHubClient struct {
	Token      string
	APIBaseURL string
	HTTPClient *http.Client
	Logger     *log.Logger
	Wait       func(context.Context, time.Duration) error
}

type SearchPullRequest struct {
	ID            *int64               `json:"id"`
	NodeID        *string              `json:"node_id"`
	Number        int64                `json:"number"`
	Title         string               `json:"title"`
	HTMLURL       *string              `json:"html_url"`
	RepositoryURL *string              `json:"repository_url"`
	PullRequest   *PullRequestMetadata `json:"pull_request"`
}

type PullRequestMetadata struct {
	MergedAt *string `json:"merged_at"`
}

type GitHubSearchResponse struct {
	TotalCount        *int64              `json:"total_count"`
	IncompleteResults bool                `json:"incomplete_results"`
	Items             []SearchPullRequest `json:"items"`
}

type searchResultLimitError struct {
	count int64
}

func (e *searchResultLimitError) Error() string {
	return fmt.Sprintf(
		"GitHub Search API returned %d results, exceeding its 1,000-result pagination limit",
		e.count,
	)
}

type unpartitionableSearchRangeError struct {
	count     int64
	timestamp time.Time
}

func (e *unpartitionableSearchRangeError) Error() string {
	return fmt.Sprintf(
		"GitHub Search API returned %d results for merged timestamp %s, which still exceeds the 1,000-result limit at one-second precision; refusing to publish an incomplete audit",
		e.count,
		e.timestamp.Format(time.RFC3339),
	)
}

type GitHubRepositoryResponse struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
}

type AuthoredPullRequestCountResponse struct {
	TotalCount *int64 `json:"total_count"`
}

func NewGitHubClient(token string) *GitHubClient {
	return &GitHubClient{
		Token:      token,
		APIBaseURL: defaultGitHubAPIBase,
		HTTPClient: http.DefaultClient,
		Logger:     log.New(io.Discard, "", 0),
		Wait:       waitContext,
	}
}

func (c *GitHubClient) getJSON(ctx context.Context, path string, params url.Values, authenticated bool, target any) error {
	base := strings.TrimRight(c.APIBaseURL, "/")
	requestURL := base + path
	if len(params) > 0 {
		requestURL += "?" + params.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("create GitHub API request: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	if authenticated {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}

	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("request GitHub API: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read GitHub API response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		apiError := &APIError{StatusCode: response.StatusCode, Body: string(body), RateLimitRemaining: response.Header.Get("X-RateLimit-Remaining"), RateLimitResource: response.Header.Get("X-RateLimit-Resource")}
		if value := response.Header.Get("Retry-After"); value != "" {
			if seconds, parseErr := strconv.Atoi(value); parseErr == nil && seconds >= 0 { apiError.RetryAfter = time.Duration(seconds) * time.Second
			} else if retryTime, parseErr := http.ParseTime(value); parseErr == nil { apiError.RetryAfter = time.Until(retryTime) }
		}
		if value := response.Header.Get("X-RateLimit-Reset"); value != "" {
			if timestamp, parseErr := strconv.ParseInt(value, 10, 64); parseErr == nil { apiError.RateLimitReset = time.Unix(timestamp, 0) }
		}
		return apiError
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decode GitHub API response: %w", err)
	}
	return nil
}


func (c *GitHubClient) getJSONWithRetry(ctx context.Context, path string, params url.Values, authenticated bool, target any) error {
	var lastError error
	for attempt := 1; attempt <= maxSearchAttempts; attempt++ {
		err := c.getJSON(ctx, path, params, authenticated, target)
		if err == nil { return nil }
		lastError = err
		if attempt == maxSearchAttempts || !shouldRetrySearch(err) { break }
		delay := searchRetryDelay(attempt, err)
		if c.Logger != nil { c.Logger.Printf("GitHub API request %s failed on attempt %d/%d; retrying in %s: %v", path, attempt, maxSearchAttempts, delay.Round(time.Second), err) }
		wait := c.Wait
		if wait == nil { wait = waitContext }
		if waitErr := wait(ctx, delay); waitErr != nil { return fmt.Errorf("wait before GitHub API retry: %w", waitErr) }
	}
	return fmt.Errorf("GitHub API request %s failed after %d attempts: %w", path, maxSearchAttempts, lastError)
}

func (c *GitHubClient) FetchAuthoredPullRequestCount(ctx context.Context, author string) (int64, error) {
	params := url.Values{
		"q":        {"author:" + author + " is:pr"},
		"per_page": {"1"},
		"page":     {"1"},
	}
	var result AuthoredPullRequestCountResponse
	if err := c.getJSONWithRetry(ctx, "/search/issues", params, false, &result); err != nil {
		return 0, fmt.Errorf("public GitHub Search API: %w", err)
	}
	if result.TotalCount == nil || *result.TotalCount < 0 {
		return 0, fmt.Errorf("GitHub Search API did not return a valid authored PR count for %s", author)
	}
	return *result.TotalCount, nil
}

func (c *GitHubClient) SearchPullRequests(ctx context.Context, query string) (int64, []SearchPullRequest, error) {
	var lastError error
	attempts := 0
	for attempt := 1; attempt <= maxSearchAttempts; attempt++ {
		attempts = attempt
		count, items, err := c.searchPullRequests(ctx, query)
		if err == nil {
			return count, items, nil
		}
		lastError = err
		if c.Logger != nil {
			c.Logger.Printf("Contribution search attempt %d/%d failed: %v", attempt, maxSearchAttempts, err)
		}
		if attempt == maxSearchAttempts || !shouldRetrySearch(err) {
			break
		}
		delay := searchRetryDelay(attempt, err)
		if c.Logger != nil {
			c.Logger.Printf("Retrying contribution search in %s", delay.Round(time.Second))
		}
		wait := c.Wait
		if wait == nil {
			wait = waitContext
		}
		if waitErr := wait(ctx, delay); waitErr != nil {
			return 0, nil, fmt.Errorf("wait before contribution search retry: %w", waitErr)
		}
	}
	return 0, nil, fmt.Errorf(
		"unable to retrieve a complete, consistent contribution result set after %d attempt(s). README.md was not updated. Last error: %v",
		attempts,
		lastError,
	)
}

func (c *GitHubClient) searchPullRequests(ctx context.Context, query string) (int64, []SearchPullRequest, error) {
	if !strings.Contains(query, "is:merged") {
		return c.searchPullRequestsOnce(ctx, query)
	}

	start := time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Now().UTC().Truncate(time.Second)
	return c.searchPullRequestsByMergeTimeRange(ctx, query, start, end)
}

func (c *GitHubClient) searchPullRequestsByMergeTimeRange(
	ctx context.Context,
	query string,
	start time.Time,
	end time.Time,
) (int64, []SearchPullRequest, error) {
	if end.Before(start) {
		return 0, nil, fmt.Errorf("invalid merged pull request search range: %s is after %s", start, end)
	}

	rangeQuery := fmt.Sprintf(
		"%s merged:%s..%s",
		query,
		start.UTC().Format(time.RFC3339),
		end.UTC().Format(time.RFC3339),
	)
	count, items, err := c.searchPullRequestsOnce(ctx, rangeQuery)
	if err == nil {
		return count, items, nil
	}

	var limitError *searchResultLimitError
	if !errors.As(err, &limitError) {
		return 0, nil, err
	}

	spanSeconds := int64(end.Sub(start) / time.Second)
	if spanSeconds <= 0 {
		return 0, nil, &unpartitionableSearchRangeError{
			count:     limitError.count,
			timestamp: start,
		}
	}

	midpoint := start.Add(time.Duration(spanSeconds/2) * time.Second)
	rightStart := midpoint.Add(time.Second)

	leftCount, leftItems, err := c.searchPullRequestsByMergeTimeRange(ctx, query, start, midpoint)
	if err != nil {
		return 0, nil, err
	}
	rightCount, rightItems, err := c.searchPullRequestsByMergeTimeRange(ctx, query, rightStart, end)
	if err != nil {
		return 0, nil, err
	}

	partitionedCount := leftCount + rightCount
	if partitionedCount != limitError.count {
		return 0, nil, fmt.Errorf(
			"GitHub Search API result count changed from %d to %d while partitioning merged pull requests",
			limitError.count,
			partitionedCount,
		)
	}

	combined := make([]SearchPullRequest, 0, len(leftItems)+len(rightItems))
	combined = append(combined, leftItems...)
	combined = append(combined, rightItems...)
	unique := deduplicateSearchPullRequests(combined)
	if int64(len(unique)) != partitionedCount {
		return 0, nil, fmt.Errorf(
			"GitHub Search API returned %d results across merged-time partitions but only %d unique pull requests",
			partitionedCount,
			len(unique),
		)
	}
	return partitionedCount, unique, nil
}

func shouldRetrySearch(err error) bool {
	var limitError *searchResultLimitError
	if errors.As(err, &limitError) {
		return false
	}
	var unpartitionableError *unpartitionableSearchRangeError
	if errors.As(err, &unpartitionableError) {
		return false
	}

	var apiError *APIError
	if errors.As(err, &apiError) {
		return apiError.StatusCode == http.StatusForbidden || apiError.StatusCode == http.StatusTooManyRequests || apiError.StatusCode >= 500
	}
	return true
}

func searchRetryDelay(attempt int, err error) time.Duration {
	var apiError *APIError
	if errors.As(err, &apiError) && isRateLimitError(apiError) {
		delay := rateLimitBaseDelay
		if apiError.RetryAfter > delay { delay = apiError.RetryAfter }
		if !apiError.RateLimitReset.IsZero() {
			untilReset := time.Until(apiError.RateLimitReset) + time.Second
			if untilReset > delay { delay = untilReset }
		}
		return delay + time.Duration(rand.Int63n(int64(10*time.Second)))
	}
	delay := time.Second * time.Duration(1<<uint(attempt-1))
	if delay > 30*time.Second { delay = 30*time.Second }
	return delay + time.Duration(rand.Int63n(int64(delay/4+1)))
}

func isRateLimitError(apiError *APIError) bool {
	body := strings.ToLower(apiError.Body)
	return apiError.StatusCode == http.StatusTooManyRequests || apiError.RateLimitRemaining == "0" ||
		strings.Contains(body, "secondary rate limit") || strings.Contains(body, "rate limit exceeded") || strings.Contains(body, "abuse detection")
}

func waitContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select { case <-ctx.Done(): return ctx.Err(); case <-timer.C: return nil }
}

func (c *GitHubClient) searchPullRequestsOnce(ctx context.Context, query string) (int64, []SearchPullRequest, error) {
	fetchPage := func(page int) (GitHubSearchResponse, error) {
		params := url.Values{
			"q":        {query},
			"per_page": {strconv.Itoa(searchPageSize)},
			"page":     {strconv.Itoa(page)},
		}
		var result GitHubSearchResponse
		if err := c.getJSONWithRetry(ctx, "/search/issues", params, true, &result); err != nil {
			return GitHubSearchResponse{}, err
		}
		return result, nil
	}

	firstPage, err := fetchPage(1)
	if err != nil {
		return 0, nil, err
	}
	if firstPage.TotalCount == nil || firstPage.Items == nil {
		return 0, nil, errors.New("GitHub Search API returned an incomplete first-page response")
	}
	totalCount := *firstPage.TotalCount
	if totalCount < 0 {
		return 0, nil, errors.New("GitHub Search API returned an invalid result count")
	}
	if firstPage.IncompleteResults {
		return 0, nil, errors.New("GitHub Search API marked the first page as incomplete")
	}
	if totalCount > searchResultLimit {
		return totalCount, nil, &searchResultLimitError{count: totalCount}
	}

	pageCount := int((totalCount + searchPageSize - 1) / searchPageSize)
	results := make([]SearchPullRequest, 0, totalCount)
	results = append(results, firstPage.Items...)
	for page := 2; page <= pageCount; page++ {
		data, err := fetchPage(page)
		if err != nil {
			return 0, nil, err
		}
		if data.IncompleteResults {
			return 0, nil, fmt.Errorf("GitHub Search API marked page %d as incomplete", page)
		}
		if data.TotalCount == nil || data.Items == nil {
			return 0, nil, fmt.Errorf("GitHub Search API returned an incomplete response for page %d", page)
		}
		if *data.TotalCount != totalCount {
			return 0, nil, fmt.Errorf("GitHub Search API result count changed from %d to %d while paging", totalCount, *data.TotalCount)
		}
		results = append(results, data.Items...)
	}

	unique := deduplicateSearchPullRequests(results)
	if int64(len(unique)) != totalCount {
		return 0, nil, fmt.Errorf("GitHub Search API reported %d results but returned %d unique items across %d pages", totalCount, len(unique), pageCount)
	}
	return totalCount, unique, nil
}

func deduplicateSearchPullRequests(results []SearchPullRequest) []SearchPullRequest {
	unique := make([]SearchPullRequest, 0, len(results))
	seen := make(map[string]struct{}, len(results))
	for _, item := range results {
		key := ""
		if item.ID != nil {
			key = strconv.FormatInt(*item.ID, 10)
		} else if item.HTMLURL != nil {
			key = *item.HTMLURL
		} else {
			repositoryURL := ""
			if item.RepositoryURL != nil {
				repositoryURL = *item.RepositoryURL
			}
			key = fmt.Sprintf("%s#%d", repositoryURL, item.Number)
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, item)
	}
	return unique
}

var repositoryURLPattern = regexp.MustCompile(`/repos/([^/]+)/([^/]+)$`)

func RepositoryFromURL(repositoryURL *string) (string, bool) {
	if repositoryURL == nil {
		return "", false
	}
	match := repositoryURLPattern.FindStringSubmatch(*repositoryURL)
	if len(match) != 3 {
		return "", false
	}
	return match[1] + "/" + match[2], true
}

func (c *GitHubClient) ResolveRepositoryMetadata(
	ctx context.Context,
	repositoryNames []string,
	storedRecords []ContributionRecord,
	liveRepositoryNames map[string]struct{},
) (map[string]*RepositoryMetadata, error) {
	metadata := make(map[string]*RepositoryMetadata)
	for _, record := range storedRecords {
		if record.RepositoryID == nil || strings.TrimSpace(*record.RepositoryID) == "" {
			continue
		}
		metadata[NormalizeRepositoryName(record.Repository)] = &RepositoryMetadata{
			ID:       *record.RepositoryID,
			FullName: record.Repository,
		}
	}

	unique := make(map[string]string)
	for _, name := range repositoryNames {
		key := NormalizeRepositoryName(name)
		if _, exists := metadata[key]; exists {
			continue
		}
		unique[key] = name
	}
	unresolved := make([]string, 0, len(unique))
	for _, name := range unique {
		unresolved = append(unresolved, name)
	}
	sort.Slice(unresolved, func(i, j int) bool {
		return strings.ToLower(unresolved[i]) < strings.ToLower(unresolved[j])
	})

	// Resolve metadata sequentially to avoid bursts against the GitHub REST API.
	for _, repository := range unresolved {
		result := c.resolveOneRepository(ctx, repository, liveRepositoryNames)
		if result.err != nil { return nil, result.err }
		metadata[NormalizeRepositoryName(result.requestedName)] = result.metadata
		if result.metadata != nil && result.metadata.FullName != "" {
			metadata[NormalizeRepositoryName(result.metadata.FullName)] = result.metadata
		}
	}
	return metadata, nil
}

type repositoryResolution struct {
	requestedName string
	metadata      *RepositoryMetadata
	err           error
}

func (c *GitHubClient) resolveOneRepository(ctx context.Context, repository string, live map[string]struct{}) repositoryResolution {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return repositoryResolution{requestedName: repository, err: fmt.Errorf("invalid repository full name %q", repository)}
	}
	path := "/repos/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])
	var result GitHubRepositoryResponse
	err := c.getJSONWithRetry(ctx, path, nil, true, &result)
	if err != nil {
		var apiError *APIError
		if errors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound {
			if _, isLive := live[NormalizeRepositoryName(repository)]; !isLive {
				if c.Logger != nil {
					c.Logger.Printf("Keeping historical repository identity by name because it is no longer accessible: %s", repository)
				}
				return repositoryResolution{requestedName: repository, metadata: nil}
			}
		}
		return repositoryResolution{
			requestedName: repository,
			err:           fmt.Errorf("unable to resolve repository identity for %s; refusing to publish a potentially duplicated ledger. %w", repository, err),
		}
	}
	if result.ID <= 0 || result.FullName == "" {
		return repositoryResolution{
			requestedName: repository,
			err:           fmt.Errorf("unable to resolve repository identity for %s; GitHub returned incomplete repository identity metadata", repository),
		}
	}
	return repositoryResolution{
		requestedName: repository,
		metadata:      &RepositoryMetadata{ID: strconv.FormatInt(result.ID, 10), FullName: result.FullName},
	}
}
