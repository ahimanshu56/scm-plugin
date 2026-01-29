package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/drone/go-scm/scm"
	"github.com/himanshuagrawal/create-pr-plugin/internal/harness"
	scmclient "github.com/himanshuagrawal/create-pr-plugin/internal/scm"
	"github.com/sirupsen/logrus"
)

// Plugin represents the create-pr plugin
type Plugin struct {
	config  Config
	client  *scm.Client
	harness *harness.Client
	log     *logrus.Entry
	output  OutputVars
}

// New creates a new Plugin instance
func New(cfg Config) (*Plugin, error) {
	log := logrus.WithField("component", "plugin")

	provider := scmclient.Provider(strings.ToLower(cfg.SCMProvider))

	client, err := scmclient.NewClient(scmclient.ClientOptions{
		Provider: provider,
		Endpoint: cfg.SCMEndpoint,
		Token:    cfg.Token,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create SCM client: %w", err)
	}

	p := &Plugin{
		config: cfg,
		client: client,
		log:    log,
		output: OutputVars{},
	}

	// Initialize Harness wrapper if using Harness Code
	if provider == scmclient.ProviderHarness {
		harnessClient, err := harness.NewClient(harness.Config{
			Endpoint:  cfg.SCMEndpoint,
			Token:     cfg.Token,
			AccountID: cfg.HarnessAccountID,
			OrgID:     cfg.HarnessOrgID,
			ProjectID: cfg.HarnessProjectID,
			BaseURL:   cfg.HarnessBaseURL,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create Harness client: %w", err)
		}
		p.harness = harnessClient
	}

	return p, nil
}

// Execute runs the plugin
func (p *Plugin) Execute(ctx context.Context) error {
	p.log.WithFields(logrus.Fields{
		"scm_provider":       p.config.SCMProvider,
		"scm_endpoint":       p.config.SCMEndpoint,
		"repo":               p.config.Repo,
		"source_branch":      p.config.SourceBranch,
		"commit_sha":         p.config.CommitSHA,
		"harness_account_id": p.config.HarnessAccountID,
		"harness_org_id":     p.config.HarnessOrgID,
		"harness_project_id": p.config.HarnessProjectID,
		"push_changes":       p.config.PushChanges,
		"create_pr":          p.config.CreatePR,
		"debug":              p.config.Debug,
		"dry_run":            p.config.DryRun,
	}).Info("executing create-pr plugin with configuration")

	if p.config.DryRun {
		p.log.Info("dry run - would push changes and create PR")
		return nil
	}

	// Variables to track results
	var fixBranch string
	var isDiffPresent bool
	var err error

	// Step 1: Push changes (if enabled)
	if p.config.PushChanges {
		p.log.Info("push changes enabled - pushing files")

		fixBranch, isDiffPresent, err = p.pushChangesToBranch(ctx)
		if err != nil {
			return fmt.Errorf("failed to push changes: %w", err)
		}
		p.output.FixBranch = fixBranch
		p.output.IsDiffPresent = isDiffPresent
	} else {
		p.log.Info("push changes disabled - skipping file commit")
		fixBranch = p.config.SourceBranch
		p.output.FixBranch = fixBranch
		p.output.IsDiffPresent = false
	}

	// Step 2: Create PR (if enabled) - FROM fixBranch TO sourceBranch
	if p.config.CreatePR {
		// Only create PR if:
		// 1. There were changes (isDiffPresent=true), OR
		// 2. Push changes is disabled (creating PR from existing branch)
		if isDiffPresent || !p.config.PushChanges {
			// Don't create PR if source and target branches are the same
			if fixBranch == p.config.SourceBranch {
				p.log.WithField("branch", fixBranch).Info("source and target branches are the same, skipping PR creation")
			} else {
				p.log.Info("create PR enabled - creating pull request")

				// PR is FROM fixBranch (with changes) TO sourceBranch (original)
				prNumber, prURL, err := p.createPullRequest(ctx, fixBranch, p.config.SourceBranch)
				if err != nil {
					return fmt.Errorf("failed to create pull request: %w", err)
				}
				p.output.PRNumber = prNumber
				p.output.PRURL = prURL
			}
		} else {
			p.log.Info("no changes detected, skipping PR creation")
		}
	} else {
		p.log.Info("create PR disabled - skipping pull request creation")
	}

	// Step 3: Write output variables
	if err := p.writeOutput(); err != nil {
		p.log.WithError(err).Warn("failed to write output variables")
	}

	p.log.WithFields(logrus.Fields{
		"fix_branch":      p.output.FixBranch,
		"is_diff_present": p.output.IsDiffPresent,
		"pr_number":       p.output.PRNumber,
		"pr_url":          p.output.PRURL,
	}).Info("plugin executed successfully")

	return nil
}

// pushChangesToBranch commits all changed files to a branch
func (p *Plugin) pushChangesToBranch(ctx context.Context) (fixBranch string, isDiffPresent bool, err error) {
	// Check if there are any changes using git status
	cmd := exec.Command("git", "status", "--porcelain")
	statusOutput, err := cmd.Output()
	if err != nil {
		return "", false, fmt.Errorf("failed to check git status: %w", err)
	}

	// No changes to commit
	if len(strings.TrimSpace(string(statusOutput))) == 0 {
		p.log.Info("no changes detected - working tree clean")
		return p.config.SourceBranch, false, nil
	}

	// Count changed files for logging
	changedFileCount := len(strings.Split(strings.TrimSpace(string(statusOutput)), "\n"))
	p.log.WithField("file_count", changedFileCount).Info("changes detected")

	// Determine fix branch name based on current branch
	fixBranch = p.determineBranchName(p.config.SourceBranch)
	p.log.WithFields(logrus.Fields{
		"source_branch": p.config.SourceBranch,
		"fix_branch":    fixBranch,
	}).Info("determined fix branch name")

	// For ALL providers (including Harness), use git commands to create SINGLE commit
	// This is simpler and more reliable than handling CREATE vs UPDATE logic per file
	p.log.Info("using git commands to create single commit with all files")
	err = p.commitAndPushViaGit(fixBranch)
	if err != nil {
		return "", false, fmt.Errorf("failed to commit and push via git: %w", err)
	}

	return fixBranch, true, nil
}

// determineBranchName implements the smart branch naming logic
func (p *Plugin) determineBranchName(currentBranch string) string {
	suffix := p.config.BranchSuffix

	// Add unique timestamp if requested (to avoid conflicts)
	if p.config.UniquePerExecution {
		suffix = fmt.Sprintf("%s-%d", suffix, time.Now().Unix())
		p.log.WithField("suffix", suffix).Info("using unique suffix per execution")
	}

	// Case 1: Detached HEAD - create branch from commit
	if currentBranch == "HEAD" || currentBranch == "" {
		// Use commit SHA if available
		if p.config.CommitSHA != "" {
			shortSHA := p.config.CommitSHA
			if len(shortSHA) > 7 {
				shortSHA = shortSHA[:7]
			}
			return fmt.Sprintf("commit-%s-%s", shortSHA, suffix)
		}
		return fmt.Sprintf("detached-%s", suffix)
	}

	// Case 2: Branch already has the base suffix (not unique) - reuse same branch
	if !p.config.UniquePerExecution && strings.Contains(currentBranch, p.config.BranchSuffix) {
		p.log.WithField("branch", currentBranch).Info("branch already contains suffix, reusing same branch")
		return currentBranch
	}

	// Case 3: Regular branch - add suffix
	return fmt.Sprintf("%s-%s", currentBranch, suffix)
}

// collectChangedFiles collects all modified/new files from working directory
func (p *Plugin) collectChangedFiles() ([]FileChange, error) {
	var files []FileChange
	workDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	p.log.WithField("workdir", workDir).Debug("scanning for changed files")

	// Walk the directory and collect all non-git files
	err = filepath.WalkDir(workDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip .git directory
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Get relative path
		relPath, err := filepath.Rel(workDir, path)
		if err != nil {
			return err
		}

		// Skip if it's the output file itself
		if p.config.OutputFile != "" && strings.HasSuffix(path, filepath.Base(p.config.OutputFile)) {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			p.log.WithError(err).WithField("path", relPath).Warn("failed to read file, skipping")
			return nil
		}

		files = append(files, FileChange{
			Path:    relPath,
			Content: string(content),
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	p.log.WithField("file_count", len(files)).Debug("collected files from working directory")
	return files, nil
}

// FileChange represents a file to be committed
type FileChange struct {
	Path    string
	Content string
}

// commitFilesViaAPI commits files to a branch using API (creates branch if needed)
// Note: This creates one commit per file due to API limitations
func (p *Plugin) commitFilesViaAPI(ctx context.Context, files []FileChange, fixBranch, sourceBranch string) error {
	p.log.WithFields(logrus.Fields{
		"fix_branch":    fixBranch,
		"source_branch": sourceBranch,
		"file_count":    len(files),
	}).Info("committing files via API")

	// Step 1: Check if fix branch exists
	_, resp, err := p.client.Git.FindBranch(ctx, p.config.Repo, fixBranch)
	branchExists := err == nil && resp != nil && resp.Status < 300

	if !branchExists {
		// Step 2: Get source branch to create fix branch from it
		sourceBranchRef, _, err := p.client.Git.FindBranch(ctx, p.config.Repo, sourceBranch)
		if err != nil {
			return fmt.Errorf("failed to find source branch %s: %w", sourceBranch, err)
		}

		// Step 3: Create fix branch from source branch
		_, err = p.client.Git.CreateBranch(ctx, p.config.Repo, &scm.ReferenceInput{
			Name: fixBranch,
			Sha:  sourceBranchRef.Sha,
		})
		if err != nil {
			return fmt.Errorf("failed to create branch %s: %w", fixBranch, err)
		}
		p.log.WithFields(logrus.Fields{
			"branch":      fixBranch,
			"from_sha":    sourceBranchRef.Sha,
			"from_branch": sourceBranch,
		}).Info("created new branch via API")
	}

	// Step 4: Commit each file to the branch
	// Note: This creates one commit per file (API limitation for non-Harness providers)
	for i, file := range files {
		p.log.WithFields(logrus.Fields{
			"index": i + 1,
			"total": len(files),
			"path":  file.Path,
		}).Debug("committing file via API")

		params := &scm.ContentParams{
			Data:    []byte(file.Content),
			Message: p.config.CommitMessage,
			Branch:  fixBranch,
		}

		// Add author signature
		if p.config.GitUserName != "" && p.config.GitUserEmail != "" {
			params.Signature = scm.Signature{
				Name:  p.config.GitUserName,
				Email: p.config.GitUserEmail,
			}
		}

		// Try to create file (if new) or update (if exists)
		_, createErr := p.client.Contents.Create(ctx, p.config.Repo, file.Path, params)
		if createErr != nil {
			// File might exist, try to update
			existingFile, _, findErr := p.client.Contents.Find(ctx, p.config.Repo, file.Path, fixBranch)
			if findErr == nil && existingFile != nil {
				params.BlobID = existingFile.BlobID
				params.Sha = existingFile.Sha
				_, updateErr := p.client.Contents.Update(ctx, p.config.Repo, file.Path, params)
				if updateErr != nil {
					return fmt.Errorf("failed to update file %s: %w", file.Path, updateErr)
				}
			} else {
				return fmt.Errorf("failed to create file %s: %w", file.Path, createErr)
			}
		}
	}

	p.log.WithField("branch", fixBranch).Info("successfully committed all files to branch via API")
	return nil
}

// DEPRECATED: commitAndPushViaGit - keeping for reference but no longer used
// commitAndPushViaGit commits and pushes all changes in a SINGLE commit using git commands
// This is necessary because go-scm Contents API creates one commit per file
func (p *Plugin) commitAndPushViaGit(fixBranch string) error {
	p.log.Info("using git commands to create single commit with all changes")

	// Create .netrc for authentication
	if err := p.createNetrc(); err != nil {
		return fmt.Errorf("failed to create .netrc: %w", err)
	}

	// Configure git user
	cmd := exec.Command("git", "config", "--global", "user.email", p.config.GitUserEmail)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set git user.email: %w, output: %s", err, string(output))
	}

	cmd = exec.Command("git", "config", "--global", "user.name", p.config.GitUserName)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set git user.name: %w, output: %s", err, string(output))
	}

	p.log.WithFields(logrus.Fields{
		"email": p.config.GitUserEmail,
		"name":  p.config.GitUserName,
	}).Debug("configured git user")

	// Get original commit SHA
	cmd = exec.Command("git", "rev-parse", "HEAD")
	originalCommitBytes, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get original commit SHA: %w", err)
	}
	originalCommit := strings.TrimSpace(string(originalCommitBytes))
	p.output.OriginalCommit = originalCommit
	p.log.WithField("original_commit", originalCommit).Debug("original commit SHA")

	// Stage all changes
	cmd = exec.Command("git", "add", ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to stage changes: %w, output: %s", err, string(output))
	}

	// Create a single commit with all changes
	cmd = exec.Command("git", "commit", "-m", p.config.CommitMessage)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if error is because nothing to commit
		outputStr := string(output)
		if strings.Contains(outputStr, "nothing to commit") || strings.Contains(outputStr, "working tree clean") {
			p.log.Info("nothing to commit, working tree clean - no changes detected")
			return nil // Not an error, just no changes
		}
		return fmt.Errorf("failed to commit changes: %w, output: %s", err, outputStr)
	}

	// Get new commit SHA
	cmd = exec.Command("git", "rev-parse", "HEAD")
	commitSHABytes, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get commit SHA: %w", err)
	}
	commitSHA := strings.TrimSpace(string(commitSHABytes))
	p.output.CommitSHA = commitSHA
	p.log.WithField("commit_sha", commitSHA).Info("created single commit with all changes")

	// Handle branch creation for detached HEAD or new branch
	currentBranch := p.config.SourceBranch
	if currentBranch == "HEAD" {
		// Detached HEAD - create and checkout new branch
		cmd = exec.Command("git", "checkout", "-b", fixBranch)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create branch from detached HEAD: %w, output: %s", err, string(output))
		}
		p.log.WithField("branch", fixBranch).Info("created branch from detached HEAD")
	} else if !strings.Contains(currentBranch, p.config.BranchSuffix) {
		// Regular branch without suffix - we're on a new branch
		// No checkout needed, we'll push to remote with different name
		p.log.WithField("fix_branch", fixBranch).Debug("will push to new remote branch")
	}

	// Push to remote
	pushArgs := []string{"push"}
	if p.config.ForcePush {
		pushArgs = append(pushArgs, "-f")
	}
	pushArgs = append(pushArgs, "origin", fmt.Sprintf("HEAD:%s", fixBranch))

	cmd = exec.Command("git", pushArgs...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to push to branch: %w, output: %s", err, string(output))
	}

	p.log.WithField("branch", fixBranch).Info("successfully pushed single commit to branch")
	return nil
}

// createNetrc creates a .netrc file for git authentication
func (p *Plugin) createNetrc() error {
	// Use provided netrc credentials or fall back to token
	machine := p.config.NetrcMachine
	username := p.config.NetrcUsername
	password := p.config.NetrcPassword

	// If netrc credentials are not provided, skip .netrc creation
	if machine == "" || username == "" || password == "" {
		p.log.Info("netrc credentials not provided, skipping .netrc creation")
		return nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	netrcPath := filepath.Join(homeDir, ".netrc")

	netrcContent := fmt.Sprintf(`machine %s
login %s
password %s
`, machine, username, password)

	if err := os.WriteFile(netrcPath, []byte(netrcContent), 0600); err != nil {
		return fmt.Errorf("failed to write .netrc file: %w", err)
	}

	p.log.WithField("path", netrcPath).Info("created .netrc file")
	return nil
}

// createPullRequest creates a pull request FROM fixBranch TO sourceBranch
func (p *Plugin) createPullRequest(ctx context.Context, fixBranch, sourceBranch string) (prNumber int, prURL string, err error) {
	p.log.WithFields(logrus.Fields{
		"from_branch": fixBranch,    // Source: branch with fixes
		"to_branch":   sourceBranch, // Target: original branch
		"title":       p.config.PRTitle,
	}).Info("creating pull request")

	// Use Harness-specific client if available
	if p.harness != nil {
		return p.harness.CreatePullRequest(
			ctx,
			p.config.Repo,
			fixBranch,    // Source: branch with fixes
			sourceBranch, // Target: original branch
			p.config.PRTitle,
			p.config.PRDescription,
			p.config.IsDraft,
			p.config.BypassRules,
		)
	}

	// Use go-scm for other providers
	input := &scm.PullRequestInput{
		Title:  p.config.PRTitle,
		Body:   p.config.PRDescription,
		Source: fixBranch,    // FROM: branch with fixes
		Target: sourceBranch, // TO: original branch
		// Note: Draft PR support varies by provider
	}

	pr, resp, err := p.client.PullRequests.Create(ctx, p.config.Repo, input)
	if err != nil {
		// Check if PR already exists (409 conflict or 422 validation failed)
		if resp != nil && (resp.Status == 409 || resp.Status == 422 || strings.Contains(err.Error(), "Validation Failed") || strings.Contains(err.Error(), "already exists")) {
			p.log.WithField("error", err.Error()).Info("PR creation failed, checking if PR already exists")

			// Try to find the existing PR
			existingPR, findErr := p.findExistingPR(ctx, fixBranch, sourceBranch)
			if findErr == nil && existingPR != nil {
				// Log the existing PR details
				p.log.WithFields(logrus.Fields{
					"pr_number": existingPR.Number,
					"pr_url":    existingPR.Link,
					"from":      fixBranch,
					"to":        sourceBranch,
				}).Info("✅ PR already exists - returning existing PR link")

				return existingPR.Number, existingPR.Link, nil
			}

			// Couldn't find existing PR, return helpful message
			p.log.WithError(findErr).Warn("failed to find existing PR")
			return 0, "", fmt.Errorf("PR likely already exists (validation failed) but couldn't retrieve it. Enable UNIQUE_PER_EXECUTION=true to create new PRs each run, or check existing PRs at: https://github.com/%s/pulls", p.config.Repo)
		}
		return 0, "", fmt.Errorf("failed to create pull request: %w", err)
	}

	p.log.WithFields(logrus.Fields{
		"pr_number": pr.Number,
		"pr_url":    pr.Link,
	}).Info("created pull request successfully")

	return pr.Number, pr.Link, nil
}

// findExistingPR finds an existing PR for the given source and target branches
func (p *Plugin) findExistingPR(ctx context.Context, source, target string) (*scm.PullRequest, error) {
	opts := scm.PullRequestListOptions{
		Page:   1,
		Size:   100,
		Open:   true,
		Closed: false,
	}

	prs, _, err := p.client.PullRequests.List(ctx, p.config.Repo, opts)
	if err != nil {
		return nil, err
	}

	for _, pr := range prs {
		if pr.Source == source && pr.Target == target {
			return pr, nil
		}
	}

	return nil, fmt.Errorf("existing PR not found")
}

// writeOutput writes output variables to the output file
func (p *Plugin) writeOutput() error {
	if p.config.OutputFile == "" {
		p.log.Debug("no output file specified, skipping output write")
		return nil
	}

	// Write in Drone output format (KEY=VALUE)
	var lines []string
	lines = append(lines, fmt.Sprintf("FIX_BRANCH=%s", p.output.FixBranch))
	lines = append(lines, fmt.Sprintf("IS_DIFF_PRESENT=%t", p.output.IsDiffPresent))
	if p.output.PRNumber > 0 {
		lines = append(lines, fmt.Sprintf("PR_NUMBER=%d", p.output.PRNumber))
		lines = append(lines, fmt.Sprintf("AUTOFIX_PR_ID=%d", p.output.PRNumber))
	}
	if p.output.PRURL != "" {
		lines = append(lines, fmt.Sprintf("PR_URL=%s", p.output.PRURL))
	}
	if p.output.CommitSHA != "" {
		lines = append(lines, fmt.Sprintf("COMMIT_SHA=%s", p.output.CommitSHA))
	}
	if p.output.OriginalCommit != "" {
		lines = append(lines, fmt.Sprintf("ORIGINAL_COMMIT_SHA=%s", p.output.OriginalCommit))
	}

	content := strings.Join(lines, "\n") + "\n"

	// Append to output file
	f, err := os.OpenFile(p.config.OutputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open output file: %w", err)
	}
	defer f.Close()

	if _, err := f.WriteString(content); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	// Also write JSON output for debugging
	jsonData, _ := json.MarshalIndent(p.output, "", "  ")
	p.log.WithField("output", string(jsonData)).Debug("output variables")

	return nil
}
