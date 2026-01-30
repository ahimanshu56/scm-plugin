# Variable Quick Reference for create_pr-plugin

## 🎯 TL;DR - What You Need

### For GitHub Repository (ahimanshu56/test)

```yaml
with:
  scm_provider: github                    # From: DRONE_REPO_SCM (lowercase)
  token: <+secrets.github_token>          # GitHub Personal Access Token
  repo: ahimanshu56/test                  # From: DRONE_REPO_LINK extraction
  source_branch: main                     # From: DRONE_SOURCE_BRANCH or DRONE_BRANCH
  netrc_machine: github.com               # From: DRONE_REPO_LINK extraction
  netrc_username: ahimanshu56             # From: DRONE_REPO_LINK extraction
  netrc_password: <+secrets.github_token> # Same as token
```

### For Harness Code Repository (go-example)

```yaml
with:
  scm_provider: harness
  token: <+secrets.harness_api_key>
  repo: go-example                        # Just repo name
  source_branch: main
  netrc_machine: git.harness.io           # Harness git server
  netrc_username: your-username
  netrc_password: <+secrets.harness_api_key>
  
env:
  HARNESS_ACCOUNT_ID: MGY3MmJmM2ItNTY5Ny00Yj    # From: HARNESS_ACCOUNT_ID
  HARNESS_ORG_ID: default                      # From: HARNESS_ORG_ID
  HARNESS_PROJECT_ID: hmtest                   # From: HARNESS_PROJECT_ID
  HARNESS_BASE_URL: https://unifiedpipeline.harness.io
```

---

## 📋 Complete Mapping Table

### Priority: DRONE > HARNESS > CI > Defaults

| Plugin Variable | Source (Priority Order) | Example Value | Notes |
|----------------|------------------------|---------------|-------|
| **PLUGIN_SCM_PROVIDER** | `DRONE_REPO_SCM` → lowercase | `github` | "Github" → "github" |
| **PLUGIN_TOKEN** | Input secret | `ghp_xxxxx` or `pat.xxxxx` | GitHub PAT or Harness API Key |
| **PLUGIN_REPO** | Extract from `DRONE_REPO_LINK` | `ahimanshu56/test` | For Harness: just `repo-name` |
| **PLUGIN_SOURCE_BRANCH** | `DRONE_SOURCE_BRANCH` → `DRONE_BRANCH` → `main` | `main` | Current branch |
| **PLUGIN_NETRC_MACHINE** | Extract from `DRONE_REPO_LINK` or `DRONE_GIT_HTTP_URL` | `github.com` | Git server hostname |
| **PLUGIN_NETRC_USERNAME** | Extract from `DRONE_REPO_LINK` or `DRONE_NETRC_USERNAME` | `ahimanshu56` | Repository owner |
| **PLUGIN_NETRC_PASSWORD** | Same as `PLUGIN_TOKEN` | `ghp_xxxxx` | Authentication token |
| **PLUGIN_COMMIT_SHA** | `DRONE_COMMIT_SHA` → `DRONE_COMMIT` → `git rev-parse HEAD` | `abc123def456` | Current commit |
| **PLUGIN_OUTPUT_FILE** | `DRONE_OUTPUT` | `/tmp/engine/run...-output.env` | Output file path |
| **PLUGIN_HARNESS_ACCOUNT_ID** | `HARNESS_ACCOUNT_ID` → `ACCOUNT_ID` | `MGY3MmJmM2ItNTY5Ny00Yj` | Only for Harness Code |
| **PLUGIN_HARNESS_ORG_ID** | `HARNESS_ORG_ID` → `ORG_ID` | `default` | Only for Harness Code |
| **PLUGIN_HARNESS_PROJECT_ID** | `HARNESS_PROJECT_ID` → `PROJECT_ID` | `hmtest` | Only for Harness Code |
| **PLUGIN_HARNESS_BASE_URL** | `${DRONE_SYSTEM_PROTO}://${DRONE_SYSTEM_HOST}` → `HARNESS_BASE_URL` | `https://unifiedpipeline.harness.io` | Harness instance URL |

---

## 🔍 Variable Extraction Patterns

### 1. Repository Extraction from DRONE_REPO_LINK

```bash
# GitHub
DRONE_REPO_LINK="https://github.com/ahimanshu56/test"
# Extract: owner=ahimanshu56, repo=test
# Result: PLUGIN_REPO="ahimanshu56/test"
# Result: PLUGIN_NETRC_MACHINE="github.com"
# Result: PLUGIN_NETRC_USERNAME="ahimanshu56"

# GitLab
DRONE_REPO_LINK="https://gitlab.com/myorg/myproject"
# Extract: owner=myorg, repo=myproject
# Result: PLUGIN_REPO="myorg/myproject"
# Result: PLUGIN_NETRC_MACHINE="gitlab.com"
# Result: PLUGIN_NETRC_USERNAME="myorg"

# Bitbucket
DRONE_REPO_LINK="https://bitbucket.org/team/project"
# Extract: owner=team, repo=project
# Result: PLUGIN_REPO="team/project"
# Result: PLUGIN_NETRC_MACHINE="bitbucket.org"
# Result: PLUGIN_NETRC_USERNAME="team"
```

### 2. Base URL Construction

```bash
# From DRONE variables
DRONE_SYSTEM_PROTO="https"
DRONE_SYSTEM_HOST="unifiedpipeline.harness.io"
# Result: PLUGIN_HARNESS_BASE_URL="https://unifiedpipeline.harness.io"
```

### 3. SCM Provider Normalization

```bash
# Input variations
DRONE_REPO_SCM="Github"   → PLUGIN_SCM_PROVIDER="github"
DRONE_REPO_SCM="GITHUB"   → PLUGIN_SCM_PROVIDER="github"
DRONE_REPO_SCM="GitLab"   → PLUGIN_SCM_PROVIDER="gitlab"
DRONE_REPO_SCM="Harness"  → PLUGIN_SCM_PROVIDER="harness"
```

---

## 📦 Your Actual Environment Variables

### From Environment Set 1 (Harness Code - go-example)

| Variable | Value | Used For |
|----------|-------|----------|
| `REPO_IDENTIFIER` | `go-example` | ✅ `PLUGIN_REPO` (Harness) |
| `PR_SOURCE_BRANCH` | `code-coverage-agent-1769632452` | Fix branch (output) |
| `PR_TARGET_BRANCH` | `main` | ✅ `PLUGIN_SOURCE_BRANCH` |
| `ACCOUNT_ID` | `MGY3MmJmM2ItNTY5Ny00Yj` | ✅ `PLUGIN_HARNESS_ACCOUNT_ID` |
| `ORG_ID` | `default` | ✅ `PLUGIN_HARNESS_ORG_ID` |
| `PROJECT_ID` | `hmtest` | ✅ `PLUGIN_HARNESS_PROJECT_ID` |
| `BASE_URL` | `https://unifiedpipeline.harness.io` | ✅ `PLUGIN_HARNESS_BASE_URL` |
| `HARNESS_ACCOUNT_ID` | `MGY3MmJmM2ItNTY5Ny00Yj` | ✅ `PLUGIN_HARNESS_ACCOUNT_ID` |
| `HARNESS_ORG_ID` | `default` | ✅ `PLUGIN_HARNESS_ORG_ID` |
| `HARNESS_PROJECT_ID` | `hmtest` | ✅ `PLUGIN_HARNESS_PROJECT_ID` |
| `DRONE_REPO_NAME` | `default/hmtest/go-example` | Repository path |

### From Environment Set 2 (GitHub - ahimanshu56/test)

| Variable | Value | Used For |
|----------|-------|----------|
| `DRONE_REPO_SCM` | `Github` | ✅ `PLUGIN_SCM_PROVIDER=github` |
| `DRONE_BRANCH` | `main` | ✅ `PLUGIN_SOURCE_BRANCH` |
| `DRONE_SOURCE_BRANCH` | `main` | ✅ `PLUGIN_SOURCE_BRANCH` |
| `DRONE_TARGET_BRANCH` | `main` | Target for PR |
| `DRONE_REPO_NAME` | `test` | Part of repo |
| `DRONE_REPO_LINK` | `https://github.com/ahimanshu56/test` | ✅ Extract owner/repo |
| `DRONE_GIT_HTTP_URL` | `https://github.com/ahimanshu56/test.git` | ✅ Extract git info |
| `DRONE_REMOTE_URL` | `https://github.com/ahimanshu56/test.git` | Git remote |
| `DRONE_OUTPUT` | `/tmp/engine/run...output.env` | ✅ `PLUGIN_OUTPUT_FILE` |
| `DRONE_SYSTEM_PROTO` | `https` | ✅ Part of base URL |
| `DRONE_SYSTEM_HOST` | `unifiedpipeline.harness.io` | ✅ Part of base URL |
| `HARNESS_ACCOUNT_ID` | `MGY3MmJmM2ItNTY5Ny00Yj` | ✅ `PLUGIN_HARNESS_ACCOUNT_ID` |
| `HARNESS_ORG_ID` | `default` | ✅ `PLUGIN_HARNESS_ORG_ID` |
| `HARNESS_PROJECT_ID` | `hmtest` | ✅ `PLUGIN_HARNESS_PROJECT_ID` |
| `HARNESS_WORKSPACE` | `/harness` | Working directory |

---

## ✅ Recommended Configuration

### Use This in Your Pipeline

```yaml
- name: extract_and_push
  steps:
    # Step 1: Extract variables from DRONE environment
    - name: extract_vars
      run:
        shell: bash
        script: |-
          # SCM Provider (lowercase)
          echo "PLUGIN_SCM_PROVIDER=$(echo ${DRONE_REPO_SCM:-github} | tr '[:upper:]' '[:lower:]')" >> $DRONE_OUTPUT
          
          # Repository (extract from DRONE_REPO_LINK)
          if [[ "$DRONE_REPO_LINK" =~ github\.com/([^/]+)/([^/]+) ]]; then
            echo "PLUGIN_REPO=${BASH_REMATCH[1]}/${BASH_REMATCH[2]}" >> $DRONE_OUTPUT
            echo "PLUGIN_NETRC_MACHINE=github.com" >> $DRONE_OUTPUT
            echo "PLUGIN_NETRC_USERNAME=${BASH_REMATCH[1]}" >> $DRONE_OUTPUT
          fi
          
          # Source Branch
          echo "PLUGIN_SOURCE_BRANCH=${DRONE_SOURCE_BRANCH:-${DRONE_BRANCH:-main}}" >> $DRONE_OUTPUT
          
          # Base URL
          echo "PLUGIN_HARNESS_BASE_URL=${DRONE_SYSTEM_PROTO}://${DRONE_SYSTEM_HOST}" >> $DRONE_OUTPUT
    
    # Step 2: Use extracted variables
    - name: push_and_create_pr
      run:
        container:
          image: himanshu6956/create-pr-plugin:latest
        with:
          scm_provider: <+steps.extract_vars.output.outputVariables.PLUGIN_SCM_PROVIDER>
          token: <+secrets.scm_token>
          repo: <+steps.extract_vars.output.outputVariables.PLUGIN_REPO>
          source_branch: <+steps.extract_vars.output.outputVariables.PLUGIN_SOURCE_BRANCH>
          netrc_machine: <+steps.extract_vars.output.outputVariables.PLUGIN_NETRC_MACHINE>
          netrc_username: <+steps.extract_vars.output.outputVariables.PLUGIN_NETRC_USERNAME>
          netrc_password: <+secrets.scm_token>
          # ... other configuration ...
        env:
          HARNESS_ACCOUNT_ID: <+account.identifier>
          HARNESS_ORG_ID: <+org.identifier>
          HARNESS_PROJECT_ID: <+project.identifier>
          HARNESS_BASE_URL: <+steps.extract_vars.output.outputVariables.PLUGIN_HARNESS_BASE_URL>
```

---

## 🎪 Decision Tree: Which Variables to Use?

```
Is it a GitHub/GitLab/Bitbucket repository?
│
├─ YES (GitHub: ahimanshu56/test)
│  │
│  ├─ Use DRONE_* variables for:
│  │  ✅ PLUGIN_SCM_PROVIDER ← DRONE_REPO_SCM
│  │  ✅ PLUGIN_REPO ← Extract from DRONE_REPO_LINK
│  │  ✅ PLUGIN_SOURCE_BRANCH ← DRONE_SOURCE_BRANCH or DRONE_BRANCH
│  │  ✅ PLUGIN_NETRC_MACHINE ← Extract from DRONE_REPO_LINK
│  │  ✅ PLUGIN_NETRC_USERNAME ← Extract from DRONE_REPO_LINK
│  │  ✅ PLUGIN_OUTPUT_FILE ← DRONE_OUTPUT
│  │
│  └─ Provide manually:
│     ✅ PLUGIN_TOKEN ← GitHub Personal Access Token (secret)
│     ✅ PLUGIN_NETRC_PASSWORD ← Same as PLUGIN_TOKEN
│
└─ NO (Harness Code: go-example)
   │
   ├─ Use HARNESS_* or DRONE_* variables for:
   │  ✅ PLUGIN_SCM_PROVIDER ← "harness"
   │  ✅ PLUGIN_REPO ← REPO_IDENTIFIER or repo name only
   │  ✅ PLUGIN_SOURCE_BRANCH ← DRONE_BRANCH or PR_TARGET_BRANCH
   │  ✅ PLUGIN_HARNESS_ACCOUNT_ID ← HARNESS_ACCOUNT_ID or ACCOUNT_ID
   │  ✅ PLUGIN_HARNESS_ORG_ID ← HARNESS_ORG_ID or ORG_ID
   │  ✅ PLUGIN_HARNESS_PROJECT_ID ← HARNESS_PROJECT_ID or PROJECT_ID
   │  ✅ PLUGIN_HARNESS_BASE_URL ← HARNESS_BASE_URL or BASE_URL
   │  ✅ PLUGIN_OUTPUT_FILE ← DRONE_OUTPUT
   │
   └─ Provide manually:
      ✅ PLUGIN_TOKEN ← Harness API Key (secret)
      ✅ PLUGIN_NETRC_MACHINE ← git.harness.io or gitprod0.harness.io
      ✅ PLUGIN_NETRC_USERNAME ← Your Harness username
      ✅ PLUGIN_NETRC_PASSWORD ← Same as PLUGIN_TOKEN
```

---

## 🚨 Common Mistakes to Avoid

### ❌ Don't Do This

```yaml
# Wrong: Using HARNESS_* variables for GitHub repo
repo: <+env.REPO_IDENTIFIER>  # This is for Harness Code only!

# Wrong: Not lowercasing SCM provider
scm_provider: <+env.DRONE_REPO_SCM>  # "Github" won't work

# Wrong: Using repo name only for GitHub
repo: test  # Should be "ahimanshu56/test"

# Wrong: Missing netrc configuration
# Plugin won't be able to git push without netrc_* variables
```

### ✅ Do This Instead

```yaml
# Correct: Extract from DRONE_REPO_LINK
repo: <+steps.extract.output.PLUGIN_REPO>  # "ahimanshu56/test"

# Correct: Lowercase SCM provider
scm_provider: <+steps.extract.output.PLUGIN_SCM_PROVIDER>  # "github"

# Correct: Full owner/repo format for GitHub
repo: ahimanshu56/test

# Correct: Complete netrc configuration
netrc_machine: github.com
netrc_username: ahimanshu56
netrc_password: <+secrets.github_token>
```

---

## 📌 Summary

### **Golden Rules:**

1. **Always use DRONE_* variables as primary source** - They reflect the actual runtime state
2. **Extract repository info from DRONE_REPO_LINK** - Most reliable source
3. **Lowercase the SCM provider** - "Github" → "github"
4. **For GitHub/GitLab**: Use `owner/repo` format
5. **For Harness Code**: Use just `repo-name` format
6. **Always configure netrc_* variables** - Required for git push
7. **Use extraction step** - Don't hardcode values

### **Priority Order:**
```
DRONE_* > HARNESS_* > CI_* > Manual Input > Defaults
```

### **Required Variables (Minimum):**
- `scm_provider` ← `DRONE_REPO_SCM`
- `token` ← Secret input
- `repo` ← Extract from `DRONE_REPO_LINK`
- `source_branch` ← `DRONE_SOURCE_BRANCH` or `DRONE_BRANCH`
- `netrc_machine`, `netrc_username`, `netrc_password` ← Extract or manual

