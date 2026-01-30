# Complete Variable Mapping for create_pr-plugin

## Overview
This document provides a complete mapping of all available environment variables to the create_pr-plugin configuration, based on actual runtime environment from Harness CI/CD pipelines.

## Variable Sources Priority
1. **DRONE_*** - Primary source (most reliable, reflects actual runtime state)
2. **HARNESS_*** - Secondary source (Harness-specific configuration)
3. **CI_*** - Tertiary source (generic CI variables)
4. **PLUGIN_*** - Direct plugin configuration (highest priority if set)

---

## 🎯 Complete Plugin Variable Configuration

### Scenario: GitHub Repository (ahimanshu56/test) via Harness CI

Based on your environment variables, here's the **complete configuration** for the create_pr-plugin:

```yaml
# In pipeline.yaml under the push_and_create_pr step
with:
  # ============================================
  # REQUIRED VARIABLES
  # ============================================
  
  # SCM Provider - Detected from DRONE_REPO_SCM
  scm_provider: github  # Value: "Github" -> lowercase "github"
  # Source: DRONE_REPO_SCM=Github
  
  # Authentication Token
  token: <+inputs.harnessKey>  # Your secret API key
  # For GitHub: Use GitHub Personal Access Token
  # For Harness Code: Use Harness API Key
  
  # Repository
  repo: <+inputs.repo>  # For GitHub: "ahimanshu56/test"
  # Source: DRONE_REPO_NAME=test (need to construct owner/repo)
  # Full format: ahimanshu56/test
  
  # Source Branch
  source_branch: <+inputs.branch>  # "main"
  # Source: DRONE_SOURCE_BRANCH=main or DRONE_BRANCH=main
  
  # ============================================
  # GIT AUTHENTICATION (Required for Push)
  # ============================================
  
  # Git Server Hostname
  netrc_machine: github.com
  # Source: DRONE_GIT_HTTP_URL=https://github.com/ahimanshu56/test.git
  # Extracted: github.com
  
  # Git Username
  netrc_username: ahimanshu56
  # Source: Extract from DRONE_REPO_LINK or DRONE_GIT_HTTP_URL
  
  # Git Password/Token
  netrc_password: <+inputs.harnessKey>  # Same as token
  # Use the same GitHub PAT for authentication
  
  # ============================================
  # BRANCH CONFIGURATION
  # ============================================
  
  branch_suffix: code-coverage-agent
  # Creates branch like: main-code-coverage-agent-1769632452
  
  unique_per_execution: "true"
  # Adds timestamp for unique branch each run
  
  force_push: "true"
  # Force push to branch (default)
  
  # ============================================
  # COMMIT CONFIGURATION
  # ============================================
  
  commit_message: "Code coverage: automated coverage increase by code-coverage-agent"
  
  git_user_email: harness-auto-fix-ai@harness.io
  git_user_name: Harness Auto-fix Bot
  
  # ============================================
  # PULL REQUEST CONFIGURATION
  # ============================================
  
  create_pr: "true"
  
  pr_title: "Code Coverage: Automated test additions"
  
  pr_description: "Automated code coverage improvements created by code-coverage-agent. Please review the generated tests before merging."
  
  is_draft: "false"
  
  # Note: bypass_rules only works for Harness Code
  bypass_rules: "false"
  
  # ============================================
  # CONTROL FLAGS
  # ============================================
  
  push_changes: "true"
  
  debug: "true"
  
  dry_run: "false"
  
  # ============================================
  # OUTPUT CONFIGURATION
  # ============================================
  
  output_file: <+env.DRONE_OUTPUT>
  # Source: DRONE_OUTPUT=/tmp/engine/run43a00cd7c74a40c7a85a05b30b11307e-output.env

env:
  # ============================================
  # HARNESS-SPECIFIC (if pushing to Harness Code)
  # ============================================
  # Note: These are NOT needed for GitHub repos
  # Only required when scm_provider=harness
  
  HARNESS_ACCOUNT_ID: <+account.identifier>
  # Value: MGY3MmJmM2ItNTY5Ny00Yj
  
  HARNESS_ORG_ID: <+org.identifier>
  # Value: default
  
  HARNESS_PROJECT_ID: <+project.identifier>
  # Value: hmtest
  
  HARNESS_BASE_URL: <+pipeline.stages.code_coverage.steps.setup_base_url.output.outputVariables.HARNESS_BASE_URL>
  # Value: https://unifiedpipeline.harness.io
```

---

## 📊 Environment Variable Mapping Table

### For GitHub Repository (ahimanshu56/test)

| Plugin Variable | Value | Source Environment Variable | Notes |
|----------------|-------|----------------------------|-------|
| **PLUGIN_SCM_PROVIDER** | `github` | `DRONE_REPO_SCM=Github` | Convert to lowercase |
| **PLUGIN_TOKEN** | `<secret>` | Manual input (GitHub PAT) | Needs GitHub Personal Access Token |
| **PLUGIN_REPO** | `ahimanshu56/test` | `DRONE_REPO_NAME=test` + owner | Construct from Drone vars |
| **PLUGIN_SOURCE_BRANCH** | `main` | `DRONE_SOURCE_BRANCH=main` or `DRONE_BRANCH=main` | Primary branch |
| **PLUGIN_NETRC_MACHINE** | `github.com` | Extract from `DRONE_GIT_HTTP_URL` | Git hostname |
| **PLUGIN_NETRC_USERNAME** | `ahimanshu56` | Extract from `DRONE_REPO_LINK` | GitHub username |
| **PLUGIN_NETRC_PASSWORD** | `<secret>` | Same as PLUGIN_TOKEN | GitHub PAT |
| **PLUGIN_BRANCH_SUFFIX** | `code-coverage-agent` | Manual configuration | Custom suffix |
| **PLUGIN_UNIQUE_PER_EXECUTION** | `true` | Manual configuration | Unique branches |
| **PLUGIN_COMMIT_MESSAGE** | `Code coverage: automated...` | Manual configuration | Custom message |
| **PLUGIN_CREATE_PR** | `true` | Manual configuration | Enable PR creation |
| **PLUGIN_PR_TITLE** | `Code Coverage: Automated...` | Manual configuration | PR title |
| **PLUGIN_PR_DESCRIPTION** | `Automated code coverage...` | Manual configuration | PR body |
| **PLUGIN_IS_DRAFT** | `false` | Manual configuration | Not a draft |
| **PLUGIN_BYPASS_RULES** | `false` | Manual configuration | Don't bypass (GitHub doesn't support) |
| **PLUGIN_PUSH_CHANGES** | `true` | Manual configuration | Push changes |
| **PLUGIN_DEBUG** | `true` | Manual configuration | Enable debugging |
| **PLUGIN_OUTPUT_FILE** | `/tmp/engine/run...output.env` | `DRONE_OUTPUT` | Output file path |

### For Harness Code Repository (go-example)

| Plugin Variable | Value | Source Environment Variable | Notes |
|----------------|-------|----------------------------|-------|
| **PLUGIN_SCM_PROVIDER** | `harness` | Manual configuration | For Harness Code |
| **PLUGIN_TOKEN** | `<harness_api_key>` | `HARNESS_API_KEY` | Harness API Key |
| **PLUGIN_REPO** | `go-example` | `REPO_IDENTIFIER=go-example` | Just repo name |
| **PLUGIN_SOURCE_BRANCH** | `main` | `SOURCE_BRANCH=main` or `DRONE_BRANCH=main` | Target branch |
| **PLUGIN_NETRC_MACHINE** | `git<env>.harness.io` | Extract from Harness git URL | Harness git server |
| **PLUGIN_NETRC_USERNAME** | `<username>` | Harness username | From credentials |
| **PLUGIN_NETRC_PASSWORD** | `<harness_api_key>` | Same as PLUGIN_TOKEN | Harness API Key |
| **PLUGIN_HARNESS_ACCOUNT_ID** | `MGY3MmJmM2ItNTY5Ny00Yj` | `HARNESS_ACCOUNT_ID` or `ACCOUNT_ID` | Required |
| **PLUGIN_HARNESS_ORG_ID** | `default` | `HARNESS_ORG_ID` or `ORG_ID` | Required |
| **PLUGIN_HARNESS_PROJECT_ID** | `hmtest` | `HARNESS_PROJECT_ID` or `PROJECT_ID` | Required |
| **PLUGIN_HARNESS_BASE_URL** | `https://unifiedpipeline.harness.io` | `HARNESS_BASE_URL` or `BASE_URL` | Harness instance URL |
| **PLUGIN_BYPASS_RULES** | `true` | Manual configuration | Bypass branch protection |

---

## 🔧 Updated Pipeline Configuration

Here's the **COMPLETE** pipeline.yaml configuration with ALL variables properly mapped:

```yaml
version: 1
pipeline:
  clone:
    depth: 1
    ref:
      name: <+inputs.branch>
      type: branch
    repo: <+inputs.repo>
    connector: "<+inputs.gitConnector != null ? inputs.gitConnector.id : ''>"
  stages:
    - name: code-coverage
      steps:
        - name: coding_agent
          run:
            container:
              image: himanshu6956/codecov:coding-agent-with-go
            with:
              detailed_logging: "true"
              max_iterations: "200"
              working_directory: /harness
              show_diff: "false"
              prompt: <+inputs.prompt>
              code_coverage: "true"
              verify: "true"
              verification_criteria: <+inputs.verificationCriteria>
            env:
              ANTHROPIC_API_KEY: <+inputs.anthropicKey>
              
        - name: show_git_diff
          run:
            shell: bash
            script: |-
              git add -A
              git diff --cached
              
        - name: extract_git_info
          run:
            shell: bash
            script: |-
              # Extract git information for PR creation
              
              # Determine SCM Provider
              SCM_PROVIDER=$(echo "${DRONE_REPO_SCM:-github}" | tr '[:upper:]' '[:lower:]')
              echo "PLUGIN_SCM_PROVIDER=$SCM_PROVIDER" >> $DRONE_OUTPUT
              
              # Extract repository owner/name from DRONE_REPO_LINK or DRONE_REMOTE_URL
              if [[ "$DRONE_REPO_LINK" =~ github\.com/([^/]+)/([^/]+) ]]; then
                REPO_OWNER="${BASH_REMATCH[1]}"
                REPO_NAME="${BASH_REMATCH[2]}"
                FULL_REPO="$REPO_OWNER/$REPO_NAME"
                echo "PLUGIN_REPO=$FULL_REPO" >> $DRONE_OUTPUT
                echo "PLUGIN_NETRC_MACHINE=github.com" >> $DRONE_OUTPUT
                echo "PLUGIN_NETRC_USERNAME=$REPO_OWNER" >> $DRONE_OUTPUT
              elif [[ "$DRONE_REPO_LINK" =~ gitlab\.com/([^/]+)/([^/]+) ]]; then
                REPO_OWNER="${BASH_REMATCH[1]}"
                REPO_NAME="${BASH_REMATCH[2]}"
                FULL_REPO="$REPO_OWNER/$REPO_NAME"
                echo "PLUGIN_REPO=$FULL_REPO" >> $DRONE_OUTPUT
                echo "PLUGIN_NETRC_MACHINE=gitlab.com" >> $DRONE_OUTPUT
                echo "PLUGIN_NETRC_USERNAME=$REPO_OWNER" >> $DRONE_OUTPUT
              else
                # Fallback to DRONE_REPO_NAME
                echo "PLUGIN_REPO=${DRONE_REPO_NAME:-<+inputs.repo>}" >> $DRONE_OUTPUT
              fi
              
              # Source branch
              echo "PLUGIN_SOURCE_BRANCH=${DRONE_SOURCE_BRANCH:-${DRONE_BRANCH:-main}}" >> $DRONE_OUTPUT
              
              # Construct base URL from DRONE variables
              BASE_URL="${DRONE_SYSTEM_PROTO}://${DRONE_SYSTEM_HOST}"
              echo "HARNESS_BASE_URL=$BASE_URL" >> $DRONE_OUTPUT
              echo "PLUGIN_HARNESS_BASE_URL=$BASE_URL" >> $DRONE_OUTPUT
              
              # Output file
              echo "PLUGIN_OUTPUT_FILE=$DRONE_OUTPUT" >> $DRONE_OUTPUT
              
              # Debug output
              echo "=== Extracted Git Information ==="
              echo "SCM Provider: $SCM_PROVIDER"
              echo "Repository: $FULL_REPO"
              echo "Source Branch: ${DRONE_SOURCE_BRANCH:-${DRONE_BRANCH}}"
              echo "Netrc Machine: $(grep PLUGIN_NETRC_MACHINE $DRONE_OUTPUT | cut -d= -f2)"
              echo "Base URL: $BASE_URL"
              
        - name: push_and_create_pr
          run:
            container:
              image: himanshu6956/create-pr-plugin:latest
            with:
              # ====== REQUIRED VARIABLES ======
              scm_provider: <+pipeline.stages.code_coverage.steps.extract_git_info.output.outputVariables.PLUGIN_SCM_PROVIDER>
              token: <+inputs.scmToken>
              repo: <+pipeline.stages.code_coverage.steps.extract_git_info.output.outputVariables.PLUGIN_REPO>
              source_branch: <+pipeline.stages.code_coverage.steps.extract_git_info.output.outputVariables.PLUGIN_SOURCE_BRANCH>
              
              # ====== GIT AUTHENTICATION ======
              netrc_machine: <+pipeline.stages.code_coverage.steps.extract_git_info.output.outputVariables.PLUGIN_NETRC_MACHINE>
              netrc_username: <+pipeline.stages.code_coverage.steps.extract_git_info.output.outputVariables.PLUGIN_NETRC_USERNAME>
              netrc_password: <+inputs.scmToken>
              
              # ====== BRANCH CONFIGURATION ======
              branch_suffix: code-coverage-agent
              unique_per_execution: "true"
              force_push: "true"
              
              # ====== COMMIT CONFIGURATION ======
              commit_message: "Code coverage: automated coverage increase by code-coverage-agent"
              git_user_email: harness-auto-fix-ai@harness.io
              git_user_name: Harness Auto-fix Bot
              
              # ====== PR CONFIGURATION ======
              create_pr: "true"
              pr_title: "Code Coverage: Automated test additions"
              pr_description: "Automated code coverage improvements created by code-coverage-agent. Please review the generated tests before merging."
              is_draft: "false"
              bypass_rules: "false"
              
              # ====== CONTROL FLAGS ======
              push_changes: "true"
              debug: "true"
              dry_run: "false"
              
              # ====== OUTPUT ======
              output_file: <+env.DRONE_OUTPUT>
              
            env:
              # ====== HARNESS-SPECIFIC (Only for Harness Code) ======
              HARNESS_ACCOUNT_ID: <+account.identifier>
              HARNESS_ORG_ID: <+org.identifier>
              HARNESS_PROJECT_ID: <+project.identifier>
              HARNESS_BASE_URL: <+pipeline.stages.code_coverage.steps.extract_git_info.output.outputVariables.HARNESS_BASE_URL>

      platform:
        os: linux
        arch: arm64
        
  inputs:
    anthropicKey:
      type: secret
      default: autofix_anthropic_api_key
      description: Anthropic API key for the coding agent
      
    scmToken:
      type: secret
      required: true
      description: GitHub Personal Access Token or Harness API Key (depending on SCM provider)
      
    gitConnector:
      type: connector
      description: Git connector for cloning the repository
      
    repo:
      type: string
      required: true
      description: Repository name (for GitHub - owner/repo, for Harness - just repo name)
      
    branch:
      type: string
      default: main
      description: The branch to clone from and create PR against
      
    prompt:
      type: string
      required: true
      description: The prompt/task for the coding agent to execute
      
    verificationCriteria:
      type: string
      description: The verification criteria code coverage agent should meet
```

---

## 🎯 Key Recommendations

### 1. **Use DRONE Variables as Primary Source**
✅ **Correct Approach:**
- `DRONE_REPO_SCM` → `PLUGIN_SCM_PROVIDER`
- `DRONE_SOURCE_BRANCH` → `PLUGIN_SOURCE_BRANCH`
- `DRONE_REPO_LINK` → Extract owner/repo
- `DRONE_GIT_HTTP_URL` → Extract netrc_machine
- `DRONE_OUTPUT` → `PLUGIN_OUTPUT_FILE`

### 2. **Variable Extraction Step**
The `extract_git_info` step automatically:
- Detects SCM provider from `DRONE_REPO_SCM`
- Extracts owner/repo from `DRONE_REPO_LINK`
- Determines netrc machine from git URL
- Constructs base URL from `DRONE_SYSTEM_*`

### 3. **Token Management**
- **GitHub repos**: Use GitHub Personal Access Token (scope: `repo`)
- **Harness Code repos**: Use Harness API Key
- Store as secrets: `<+inputs.scmToken>`

### 4. **Output Variables**
After execution, the plugin exports to `DRONE_OUTPUT`:
```bash
FIX_BRANCH=main-code-coverage-agent-1769693963
IS_DIFF_PRESENT=true
PR_NUMBER=15
AUTOFIX_PR_ID=15
PR_URL=https://github.com/ahimanshu56/test/pull/15
COMMIT_SHA=abc123def456
ORIGINAL_COMMIT_SHA=def456abc123
```

### 5. **Using Output in Subsequent Steps**
```yaml
- name: notify_pr_created
  run:
    shell: bash
    script: |-
      PR_URL="<+pipeline.stages.code_coverage.steps.push_and_create_pr.output.outputVariables.PR_URL>"
      echo "Pull request created: $PR_URL"
```

---

## 🐛 Troubleshooting

### Issue: "Resource not accessible by personal access token"
**Solution:** Ensure GitHub token has `repo` scope.

### Issue: "Invalid repository format"
**Solution:** For GitHub/GitLab, use `owner/repo`. For Harness Code, use just `repo-name`.

### Issue: "Failed to push to branch"
**Solution:** Verify `netrc_*` variables are correctly set for git authentication.

### Issue: "PR already exists"
**Solution:** Set `unique_per_execution: "true"` to create unique branches each run.

---

## 📝 Summary

**For GitHub Repository (ahimanshu56/test):**
- Use DRONE variables for automatic detection
- Requires GitHub Personal Access Token
- No Harness-specific variables needed

**For Harness Code Repository (go-example):**
- Set `scm_provider: harness`
- Requires Harness API Key
- Must provide HARNESS_ACCOUNT_ID, HARNESS_ORG_ID, HARNESS_PROJECT_ID

**Priority Order:**
1. DRONE_* variables (most reliable)
2. Extracted/computed values
3. Manual configuration inputs
4. Default values

