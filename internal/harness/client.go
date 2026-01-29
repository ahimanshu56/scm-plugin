package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// Config holds configuration for the Harness Code client
type Config struct {
	Endpoint  string
	Token     string
	AccountID string
	OrgID     string
	ProjectID string
	BaseURL   string
}

// Client is a specialized client for Harness Code
type Client struct {
	config     Config
	httpClient *http.Client
	baseURL    string
	log        *logrus.Entry
}

// NewClient creates a new Harness Code client
func NewClient(cfg Config) (*Client, error) {
	if cfg.Token == "" {
		return nil, fmt.Errorf("token is required")
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://app.harness.io"
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	log := logrus.WithField("component", "harness")

	// Log configuration (mask token for security)
	tokenPreview := ""
	if len(cfg.Token) > 8 {
		tokenPreview = cfg.Token[:8] + "..."
	}

	log.WithFields(logrus.Fields{
		"base_url":   baseURL,
		"account_id": cfg.AccountID,
		"org_id":     cfg.OrgID,
		"project_id": cfg.ProjectID,
		"token":      tokenPreview,
	}).Info("initialized Harness Code client")

	return &Client{
		config:     cfg,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		baseURL:    baseURL,
		log:        log,
	}, nil
}

// FileChange represents a file change for commit
type FileChange struct {
	Path    string
	Content string
}

// CommitFiles commits multiple files to a branch in Harness Code
func (c *Client) CommitFiles(ctx context.Context, repo, targetBranch, baseBranch, message string, filesData interface{}, authorName, authorEmail string, bypassRules bool) error {
	// Convert interface to our FileChange type
	var files []FileChange
	jsonData, err := json.Marshal(filesData)
	if err != nil {
		return fmt.Errorf("failed to marshal files: %w", err)
	}
	if err := json.Unmarshal(jsonData, &files); err != nil {
		return fmt.Errorf("failed to unmarshal files: %w", err)
	}

	c.log.WithFields(logrus.Fields{
		"repo":          repo,
		"target_branch": targetBranch,
		"base_branch":   baseBranch,
		"file_count":    len(files),
	}).Info("committing files to branch via Harness API")

	// Prepare file changes payload in Harness API format
	// We'll use UPDATE for all files, but handle both CREATE and UPDATE in separate commits if needed
	// For simplicity, let's try a mixed approach: use UPDATE and fallback to CREATE
	fileChanges := make([]map[string]interface{}, len(files))
	for i, file := range files {
		// Use UPDATE by default - if file doesn't exist, we'll need to retry with CREATE
		// But for now, let's use CREATE for all since it's a new branch
		change := map[string]interface{}{
			"action":   "CREATE", // Use CREATE for new branch
			"path":     file.Path,
			"payload":  file.Content,
			"encoding": "string",
		}
		fileChanges[i] = change
	}

	path := c.apiPath(repo, "commits")

	payload := map[string]interface{}{
		"title":         message,
		"message":       message,
		"actions":       fileChanges,
		"bypass_rules":  bypassRules,
		"dry_run_rules": false,
	}

	// If baseBranch is provided, we're creating a new branch
	if baseBranch != "" && baseBranch != targetBranch {
		// Creating new branch: branch should be the base, new_branch is the target
		payload["branch"] = baseBranch       // Create FROM this branch
		payload["new_branch"] = targetBranch // Create TO this branch name
	} else {
		// Updating existing branch
		payload["branch"] = targetBranch
	}

	// Add author info
	if authorName != "" || authorEmail != "" {
		payload["author"] = map[string]string{
			"name":  authorName,
			"email": authorEmail,
		}
	}

	resp, err := c.do(ctx, http.MethodPost, path, payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := c.checkResponse(resp); err != nil {
		return fmt.Errorf("failed to commit files: %w", err)
	}

	c.log.Info("committed files successfully")
	return nil
}

// CreatePullRequest creates a pull request in Harness Code
// FROM sourceBranch (with fixes) TO targetBranch (original)
func (c *Client) CreatePullRequest(ctx context.Context, repo, sourceBranch, targetBranch, title, description string, isDraft, bypassRules bool) (prNumber int, prURL string, err error) {
	c.log.WithFields(logrus.Fields{
		"repo":        repo,
		"from_branch": sourceBranch, // Branch with fixes
		"to_branch":   targetBranch, // Original branch
		"title":       title,
	}).Info("creating pull request in Harness Code")

	path := c.apiPath(repo, "pullreq")

	payload := map[string]interface{}{
		"source_branch": sourceBranch,
		"target_branch": targetBranch,
		"title":         title,
		"is_draft":      isDraft,
		"bypass_rules":  bypassRules,
	}

	if description != "" {
		payload["description"] = description
	}

	resp, err := c.do(ctx, http.MethodPost, path, payload)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	// Handle 409 - PR already exists
	if resp.StatusCode == 409 {
		c.log.Info("pull request already exists, extracting PR details")

		// Try to parse the existing PR number from response
		body, _ := io.ReadAll(resp.Body)
		var existingPR struct {
			Values struct {
				Number int `json:"number"`
			} `json:"values"`
		}
		if err := json.Unmarshal(body, &existingPR); err == nil && existingPR.Values.Number > 0 {
			prURL := c.buildPRURL(repo, existingPR.Values.Number)

			c.log.WithFields(logrus.Fields{
				"pr_number": existingPR.Values.Number,
				"pr_url":    prURL,
				"from":      sourceBranch,
				"to":        targetBranch,
			}).Info("PR already exists - returning existing PR link")

			return existingPR.Values.Number, prURL, nil
		}

		return 0, "", fmt.Errorf("pull request already exists but failed to get PR number")
	}

	if err := c.checkResponse(resp); err != nil {
		return 0, "", fmt.Errorf("failed to create pull request: %w", err)
	}

	// Parse response
	var result struct {
		Number int `json:"number"`
	}
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, "", fmt.Errorf("failed to parse PR response: %w", err)
	}

	prURL = c.buildPRURL(repo, result.Number)

	c.log.WithFields(logrus.Fields{
		"pr_number": result.Number,
		"pr_url":    prURL,
	}).Info("created pull request successfully")

	return result.Number, prURL, nil
}

// buildPRURL constructs the PR URL for Harness Code
func (c *Client) buildPRURL(repo string, prNumber int) string {
	// Parse repo to get the actual repo name
	repoName, _, _, _ := c.parseRepoFormat(repo)

	return fmt.Sprintf("%s/ng/account/%s/module/code/orgs/%s/projects/%s/repos/%s/pulls/%d",
		c.baseURL,
		c.config.AccountID,
		c.config.OrgID,
		c.config.ProjectID,
		repoName,
		prNumber,
	)
}

func (c *Client) apiPath(repo, suffix string) string {
	// Parse repo format to determine level
	repoName, orgID, projectID, level := c.parseRepoFormat(repo)

	path := fmt.Sprintf("%s/code/api/v1/repos/%s/%s", c.baseURL, repoName, suffix)

	// Add query parameters based on level
	queryParams := url.Values{}
	if c.config.AccountID != "" {
		queryParams.Set("accountIdentifier", c.config.AccountID)
	}
	if orgID != "" {
		queryParams.Set("orgIdentifier", orgID)
	}
	if projectID != "" {
		queryParams.Set("projectIdentifier", projectID)
	}
	if len(queryParams) > 0 {
		path = fmt.Sprintf("%s?%s", path, queryParams.Encode())
	}

	c.log.WithFields(logrus.Fields{
		"repo":       repo,
		"repo_name":  repoName,
		"level":      level,
		"org_id":     orgID,
		"project_id": projectID,
		"api_url":    path,
	}).Debug("API request URL")

	return path
}

// parseRepoFormat parses the repo string to determine the level and extract components
// Returns: repoName, orgID, projectID, level
func (c *Client) parseRepoFormat(repo string) (string, string, string, string) {
	parts := strings.Split(repo, ".")

	switch len(parts) {
	case 1:
		// "reponame" -> project level, use org and project from config
		return repo, c.config.OrgID, c.config.ProjectID, "project"

	case 2:
		prefix := strings.ToLower(parts[0])
		repoName := parts[1]

		if prefix == "account" {
			// "account.reponame" -> account level, no org/project
			return repoName, "", "", "account"
		}
		// "org.reponame" -> org level, use prefix as org, no project
		return repoName, parts[0], "", "org"

	default:
		// Unexpected format, treat as project level
		c.log.WithField("repo", repo).Warn("unexpected repo format, treating as project level")
		return repo, c.config.OrgID, c.config.ProjectID, "project"
	}
}

func (c *Client) do(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(jsonBody)
		c.log.WithField("payload", string(jsonBody)).Debug("request payload")
	}

	c.log.WithFields(logrus.Fields{
		"method": method,
		"url":    path,
	}).Debug("making API request")

	req, err := http.NewRequestWithContext(ctx, method, path, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.config.Token)
	if c.config.AccountID != "" {
		req.Header.Set("Harness-Account", c.config.AccountID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.log.WithError(err).Error("API request failed")
		return nil, err
	}

	c.log.WithFields(logrus.Fields{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
	}).Debug("received API response")

	return resp, nil
}

func (c *Client) checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	body, _ := io.ReadAll(resp.Body)

	c.log.WithFields(logrus.Fields{
		"status_code":   resp.StatusCode,
		"response_body": string(body),
	}).Error("API request returned error")

	return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
}
