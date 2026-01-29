package plugin

// Config holds the plugin configuration parsed from environment variables
type Config struct {
	// SCM Provider
	SCMProvider string `envconfig:"SCM_PROVIDER"` // github, gitlab, bitbucket, gitea, gogs, harness
	SCMEndpoint string `envconfig:"SCM_ENDPOINT"` // Custom endpoint for self-hosted
	Token       string `envconfig:"TOKEN" required:"true"`

	// Repository
	Repo string `envconfig:"REPO" required:"true"` // owner/repo

	// Git Configuration - for .netrc creation
	NetrcMachine  string `envconfig:"NETRC_MACHINE"`  // DRONE_NETRC_MACHINE
	NetrcUsername string `envconfig:"NETRC_USERNAME"` // DRONE_NETRC_USERNAME
	NetrcPassword string `envconfig:"NETRC_PASSWORD"` // DRONE_NETRC_PASSWORD

	// Git User Configuration
	GitUserEmail string `envconfig:"GIT_USER_EMAIL" default:"harness-auto-fix-ai@harness.io"`
	GitUserName  string `envconfig:"GIT_USER_NAME" default:"harness-auto-fix"`

	// Branch Configuration
	SourceBranch string `envconfig:"SOURCE_BRANCH"` // DRONE_SOURCE_BRANCH - current branch
	CommitSHA    string `envconfig:"COMMIT_SHA"`    // Current commit SHA

	// Branch Naming Strategy
	BranchSuffix       string `envconfig:"BRANCH_SUFFIX" default:"ai-autofix"`   // Suffix to add to branch name
	ForcePush          bool   `envconfig:"FORCE_PUSH" default:"true"`            // Force push to branch
	UniquePerExecution bool   `envconfig:"UNIQUE_PER_EXECUTION" default:"false"` // Add timestamp to branch name for uniqueness

	// Commit Configuration
	CommitMessage string `envconfig:"COMMIT_MESSAGE" default:"harness-auto-fix created this fix"`

	// Git Operations Control
	PushChanges bool `envconfig:"PUSH_CHANGES" default:"true"` // Whether to commit and push changes

	// Pull Request Configuration
	CreatePR      bool   `envconfig:"CREATE_PR" default:"true"`                      // Whether to create PR
	PRTitle       string `envconfig:"PR_TITLE" default:"Auto-fix by Harness AI"`     // PR title
	PRDescription string `envconfig:"PR_DESCRIPTION" default:"Auto-generated fixes"` // PR description
	IsDraft       bool   `envconfig:"IS_DRAFT" default:"false"`                      // Create as draft PR
	BypassRules   bool   `envconfig:"BYPASS_RULES" default:"false"`                  // Bypass branch protection rules

	// Harness Code Specific
	HarnessAccountID string `envconfig:"HARNESS_ACCOUNT_ID"`
	HarnessOrgID     string `envconfig:"HARNESS_ORG_ID"`
	HarnessProjectID string `envconfig:"HARNESS_PROJECT_ID"`
	HarnessBaseURL   string `envconfig:"HARNESS_BASE_URL" default:"https://app.harness.io"`

	// Output Configuration
	OutputFile string `envconfig:"OUTPUT_FILE"` // File to write output variables (DRONE_OUTPUT)

	// Debug
	Debug  bool `envconfig:"DEBUG"`
	DryRun bool `envconfig:"DRY_RUN"`
}

// OutputVars holds the output variables that will be exported
type OutputVars struct {
	FixBranch      string `json:"fix_branch"`
	IsDiffPresent  bool   `json:"is_diff_present"`
	PRNumber       int    `json:"pr_number,omitempty"`
	PRURL          string `json:"pr_url,omitempty"`
	CommitSHA      string `json:"commit_sha,omitempty"`
	OriginalCommit string `json:"original_commit,omitempty"`
}
