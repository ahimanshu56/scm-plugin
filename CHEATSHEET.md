# create_pr-plugin Configuration Cheatsheet

## 🎯 Copy-Paste Ready Configurations

### For GitHub Repository

```yaml
- name: push_and_create_pr
  run:
    container:
      image: himanshu6956/create-pr-plugin:latest
    with:
      # Required
      scm_provider: github
      token: <+secrets.github_token>
      repo: owner/repo  # e.g., ahimanshu56/test
      source_branch: main
      
      # Git Auth (Required for push)
      netrc_machine: github.com
      netrc_username: owner  # e.g., ahimanshu56
      netrc_password: <+secrets.github_token>
      
      # Optional - Branch
      branch_suffix: ai-autofix
      unique_per_execution: "false"
      force_push: "true"
      
      # Optional - Commit
      commit_message: "Auto-fix by AI agent"
      git_user_email: bot@company.com
      git_user_name: AI Bot
      
      # Optional - PR
      create_pr: "true"
      pr_title: "Automated fixes"
      pr_description: "Auto-generated changes"
      is_draft: "false"
      
      # Optional - Control
      push_changes: "true"
      debug: "false"
      dry_run: "false"
```

### For Harness Code Repository

```yaml
- name: push_and_create_pr
  run:
    container:
      image: himanshu6956/create-pr-plugin:latest
    with:
      # Required
      scm_provider: harness
      token: <+secrets.harness_api_key>
      repo: repo-name  # Just name, no owner/
      source_branch: main
      
      # Git Auth
      netrc_machine: git.harness.io
      netrc_username: your-username
      netrc_password: <+secrets.harness_api_key>
      
      # PR Options
      create_pr: "true"
      pr_title: "Automated fixes"
      pr_description: "Auto-generated changes"
      bypass_rules: "true"  # Harness only
      
    env:
      # Harness-specific (Required)
      HARNESS_ACCOUNT_ID: <+account.identifier>
      HARNESS_ORG_ID: <+org.identifier>
      HARNESS_PROJECT_ID: <+project.identifier>
      HARNESS_BASE_URL: https://app.harness.io
```

---

## 🔧 Auto-Extract Variables from DRONE

```yaml
- name: extract_vars
  run:
    shell: bash
    script: |-
      echo "PLUGIN_SCM_PROVIDER=$(echo ${DRONE_REPO_SCM:-github} | tr '[:upper:]' '[:lower:]')" >> $DRONE_OUTPUT
      echo "PLUGIN_SOURCE_BRANCH=${DRONE_SOURCE_BRANCH:-${DRONE_BRANCH:-main}}" >> $DRONE_OUTPUT
      
      if [[ "$DRONE_REPO_LINK" =~ github\.com/([^/]+)/([^/]+) ]]; then
        echo "PLUGIN_REPO=${BASH_REMATCH[1]}/${BASH_REMATCH[2]}" >> $DRONE_OUTPUT
        echo "PLUGIN_NETRC_MACHINE=github.com" >> $DRONE_OUTPUT
        echo "PLUGIN_NETRC_USERNAME=${BASH_REMATCH[1]}" >> $DRONE_OUTPUT
      fi

- name: push_and_create_pr
  run:
    container:
      image: himanshu6956/create-pr-plugin:latest
    with:
      scm_provider: <+steps.extract_vars.output.outputVariables.PLUGIN_SCM_PROVIDER>
      repo: <+steps.extract_vars.output.outputVariables.PLUGIN_REPO>
      source_branch: <+steps.extract_vars.output.outputVariables.PLUGIN_SOURCE_BRANCH>
      netrc_machine: <+steps.extract_vars.output.outputVariables.PLUGIN_NETRC_MACHINE>
      netrc_username: <+steps.extract_vars.output.outputVariables.PLUGIN_NETRC_USERNAME>
      token: <+secrets.scm_token>
      netrc_password: <+secrets.scm_token>
```

---

## 📋 All Available Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `scm_provider` | ✅ | - | `github`, `gitlab`, `bitbucket`, `gitea`, `gogs`, `harness` |
| `token` | ✅ | - | GitHub PAT or Harness API Key |
| `repo` | ✅ | - | `owner/repo` (GitHub) or `repo-name` (Harness) |
| `source_branch` | ✅ | - | Branch to create PR against |
| `netrc_machine` | ⚠️ | - | Git server hostname (required for push) |
| `netrc_username` | ⚠️ | - | Git username (required for push) |
| `netrc_password` | ⚠️ | - | Git password/token (required for push) |
| `branch_suffix` | ❌ | `ai-autofix` | Suffix for fix branch |
| `unique_per_execution` | ❌ | `false` | Add timestamp to branch |
| `force_push` | ❌ | `true` | Force push to branch |
| `commit_message` | ❌ | `harness-auto-fix...` | Commit message |
| `git_user_email` | ❌ | `harness-auto-fix-ai@harness.io` | Git author email |
| `git_user_name` | ❌ | `harness-auto-fix` | Git author name |
| `commit_sha` | ❌ | - | Current commit SHA |
| `create_pr` | ❌ | `true` | Whether to create PR |
| `pr_title` | ❌ | `Auto-fix by Harness AI` | PR title |
| `pr_description` | ❌ | `Auto-generated fixes` | PR description |
| `is_draft` | ❌ | `false` | Create as draft PR |
| `bypass_rules` | ❌ | `false` | Bypass branch protection (Harness only) |
| `push_changes` | ❌ | `true` | Whether to push changes |
| `debug` | ❌ | `false` | Enable debug logging |
| `dry_run` | ❌ | `false` | Simulate without executing |
| `scm_endpoint` | ❌ | - | Custom SCM endpoint |
| `output_file` | ❌ | - | Output file path |

### Harness Code Only (via `env:`)

| Variable | Required | Default |
|----------|----------|---------|
| `HARNESS_ACCOUNT_ID` | ✅ | - |
| `HARNESS_ORG_ID` | ✅ | - |
| `HARNESS_PROJECT_ID` | ✅ | - |
| `HARNESS_BASE_URL` | ❌ | `https://app.harness.io` |

---

## 📤 Output Variables

After execution, access these in subsequent steps:

```yaml
- name: use_outputs
  run:
    shell: bash
    script: |-
      echo "Branch: <+steps.push_and_create_pr.output.outputVariables.FIX_BRANCH>"
      echo "PR: <+steps.push_and_create_pr.output.outputVariables.PR_URL>"
      echo "PR #: <+steps.push_and_create_pr.output.outputVariables.PR_NUMBER>"
      echo "Changes: <+steps.push_and_create_pr.output.outputVariables.IS_DIFF_PRESENT>"
```

| Output Variable | Description |
|----------------|-------------|
| `FIX_BRANCH` | Branch where changes were pushed |
| `IS_DIFF_PRESENT` | `true` if changes were committed |
| `PR_NUMBER` | Pull request number |
| `AUTOFIX_PR_ID` | Alias for PR_NUMBER |
| `PR_URL` | Pull request URL |
| `COMMIT_SHA` | SHA of new commit |
| `ORIGINAL_COMMIT_SHA` | SHA before changes |

---

## 🎪 Environment Variable Sources

### Use These DRONE Variables

```bash
# Primary sources (use these!)
DRONE_REPO_SCM=Github              # → PLUGIN_SCM_PROVIDER
DRONE_REPO_LINK=https://github.com/owner/repo  # → Extract owner/repo
DRONE_SOURCE_BRANCH=main           # → PLUGIN_SOURCE_BRANCH
DRONE_BRANCH=main                  # → PLUGIN_SOURCE_BRANCH (fallback)
DRONE_OUTPUT=/tmp/output.env       # → PLUGIN_OUTPUT_FILE
DRONE_SYSTEM_PROTO=https           # → Part of base URL
DRONE_SYSTEM_HOST=app.harness.io   # → Part of base URL

# Secondary sources
DRONE_GIT_HTTP_URL=https://github.com/owner/repo.git
DRONE_COMMIT_SHA=abc123            # → PLUGIN_COMMIT_SHA
DRONE_COMMIT=abc123                # → PLUGIN_COMMIT_SHA (fallback)
DRONE_NETRC_MACHINE=github.com     # → PLUGIN_NETRC_MACHINE (fallback)
DRONE_NETRC_USERNAME=owner         # → PLUGIN_NETRC_USERNAME (fallback)
```

### Harness-Specific Variables

```bash
HARNESS_ACCOUNT_ID=acc123          # → PLUGIN_HARNESS_ACCOUNT_ID
HARNESS_ORG_ID=default             # → PLUGIN_HARNESS_ORG_ID
HARNESS_PROJECT_ID=proj123         # → PLUGIN_HARNESS_PROJECT_ID
HARNESS_BASE_URL=https://...       # → PLUGIN_HARNESS_BASE_URL
HARNESS_WORKSPACE=/harness         # → Working directory
```

---

## 🚀 Quick Start Examples

### Example 1: Minimal GitHub Setup

```yaml
with:
  scm_provider: github
  token: <+secrets.github_token>
  repo: ahimanshu56/test
  source_branch: main
  netrc_machine: github.com
  netrc_username: ahimanshu56
  netrc_password: <+secrets.github_token>
```

### Example 2: Push Only (No PR)

```yaml
with:
  scm_provider: github
  token: <+secrets.github_token>
  repo: owner/repo
  source_branch: main
  netrc_machine: github.com
  netrc_username: owner
  netrc_password: <+secrets.github_token>
  create_pr: "false"  # Just push, don't create PR
```

### Example 3: PR Only (No Push)

```yaml
with:
  scm_provider: github
  token: <+secrets.github_token>
  repo: owner/repo
  source_branch: existing-branch
  push_changes: "false"  # Don't push
  create_pr: "true"      # Just create PR from existing branch
```

### Example 4: Unique Branch Per Execution

```yaml
with:
  scm_provider: github
  token: <+secrets.github_token>
  repo: owner/repo
  source_branch: main
  branch_suffix: autofix
  unique_per_execution: "true"  # Creates main-autofix-1234567890
  netrc_machine: github.com
  netrc_username: owner
  netrc_password: <+secrets.github_token>
```

---

## 🐛 Quick Troubleshooting

| Error | Solution |
|-------|----------|
| "Resource not accessible by token" | Token needs `repo` scope (GitHub) or `api` scope (GitLab) |
| "Invalid repository format" | Use `owner/repo` for GitHub/GitLab, just `repo-name` for Harness |
| "Failed to push" | Check `netrc_*` variables are set correctly |
| "PR already exists" | Set `unique_per_execution: "true"` or manually delete existing PR |
| "No changes to commit" | Normal if no files changed, plugin exits successfully |

---

## 📚 Further Reading

- **Full Documentation**: [README.md](README.md)
- **Complete Variable Mapping**: [COMPLETE_VARIABLE_MAPPING.md](COMPLETE_VARIABLE_MAPPING.md)
- **Quick Reference**: [VARIABLE_QUICK_REFERENCE.md](VARIABLE_QUICK_REFERENCE.md)
- **Complete Example**: [examples/complete-pipeline-example.yaml](examples/complete-pipeline-example.yaml)
- **Extraction Script**: [scripts/extract-plugin-vars.sh](scripts/extract-plugin-vars.sh)

