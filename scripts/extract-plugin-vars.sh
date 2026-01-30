#!/bin/bash
# extract-plugin-vars.sh
# Extracts all necessary plugin variables from Drone/Harness environment variables
# and writes them to DRONE_OUTPUT for use by create-pr-plugin

set -e

echo "=========================================="
echo "Extracting Plugin Variables from Environment"
echo "=========================================="

# Output file (fallback to /tmp if DRONE_OUTPUT not set)
OUTPUT_FILE="${DRONE_OUTPUT:-/tmp/plugin-vars.env}"
echo "Output file: $OUTPUT_FILE"

# ============================================
# 1. SCM PROVIDER
# ============================================
SCM_PROVIDER=$(echo "${DRONE_REPO_SCM:-github}" | tr '[:upper:]' '[:lower:]')
echo "PLUGIN_SCM_PROVIDER=$SCM_PROVIDER" >> "$OUTPUT_FILE"
echo "✓ SCM Provider: $SCM_PROVIDER"

# ============================================
# 2. REPOSITORY
# ============================================
# Try to extract from DRONE_REPO_LINK (most reliable)
if [[ -n "$DRONE_REPO_LINK" ]]; then
  # GitHub pattern: https://github.com/owner/repo
  if [[ "$DRONE_REPO_LINK" =~ github\.com/([^/]+)/([^/]+) ]]; then
    REPO_OWNER="${BASH_REMATCH[1]}"
    REPO_NAME="${BASH_REMATCH[2]}"
    PLUGIN_REPO="$REPO_OWNER/$REPO_NAME"
    NETRC_MACHINE="github.com"
    NETRC_USERNAME="$REPO_OWNER"
  # GitLab pattern: https://gitlab.com/owner/repo
  elif [[ "$DRONE_REPO_LINK" =~ gitlab\.com/([^/]+)/([^/]+) ]]; then
    REPO_OWNER="${BASH_REMATCH[1]}"
    REPO_NAME="${BASH_REMATCH[2]}"
    PLUGIN_REPO="$REPO_OWNER/$REPO_NAME"
    NETRC_MACHINE="gitlab.com"
    NETRC_USERNAME="$REPO_OWNER"
  # Bitbucket pattern: https://bitbucket.org/owner/repo
  elif [[ "$DRONE_REPO_LINK" =~ bitbucket\.org/([^/]+)/([^/]+) ]]; then
    REPO_OWNER="${BASH_REMATCH[1]}"
    REPO_NAME="${BASH_REMATCH[2]}"
    PLUGIN_REPO="$REPO_OWNER/$REPO_NAME"
    NETRC_MACHINE="bitbucket.org"
    NETRC_USERNAME="$REPO_OWNER"
  else
    # Fallback to DRONE_REPO_NAME
    PLUGIN_REPO="${DRONE_REPO_NAME:-unknown}"
    NETRC_MACHINE=""
    NETRC_USERNAME=""
  fi
elif [[ -n "$DRONE_GIT_HTTP_URL" ]]; then
  # Try extracting from GIT HTTP URL as fallback
  if [[ "$DRONE_GIT_HTTP_URL" =~ https?://([^/]+)/([^/]+)/([^/]+)\.git ]]; then
    NETRC_MACHINE="${BASH_REMATCH[1]}"
    REPO_OWNER="${BASH_REMATCH[2]}"
    REPO_NAME="${BASH_REMATCH[3]}"
    PLUGIN_REPO="$REPO_OWNER/$REPO_NAME"
    NETRC_USERNAME="$REPO_OWNER"
  else
    PLUGIN_REPO="${DRONE_REPO_NAME:-unknown}"
    NETRC_MACHINE=""
    NETRC_USERNAME=""
  fi
else
  # Final fallback
  PLUGIN_REPO="${DRONE_REPO_NAME:-unknown}"
  NETRC_MACHINE=""
  NETRC_USERNAME=""
fi

echo "PLUGIN_REPO=$PLUGIN_REPO" >> "$OUTPUT_FILE"
echo "✓ Repository: $PLUGIN_REPO"

# ============================================
# 3. SOURCE BRANCH
# ============================================
SOURCE_BRANCH="${DRONE_SOURCE_BRANCH:-${DRONE_BRANCH:-main}}"
echo "PLUGIN_SOURCE_BRANCH=$SOURCE_BRANCH" >> "$OUTPUT_FILE"
echo "✓ Source Branch: $SOURCE_BRANCH"

# ============================================
# 4. COMMIT SHA
# ============================================
if [[ -n "$DRONE_COMMIT_SHA" ]]; then
  COMMIT_SHA="$DRONE_COMMIT_SHA"
elif [[ -n "$DRONE_COMMIT" ]]; then
  COMMIT_SHA="$DRONE_COMMIT"
else
  # Try to get from git
  COMMIT_SHA=$(git rev-parse HEAD 2>/dev/null || echo "")
fi

if [[ -n "$COMMIT_SHA" ]]; then
  echo "PLUGIN_COMMIT_SHA=$COMMIT_SHA" >> "$OUTPUT_FILE"
  echo "✓ Commit SHA: $COMMIT_SHA"
fi

# ============================================
# 5. GIT AUTHENTICATION (NETRC)
# ============================================
# Machine
if [[ -n "$NETRC_MACHINE" ]]; then
  echo "PLUGIN_NETRC_MACHINE=$NETRC_MACHINE" >> "$OUTPUT_FILE"
  echo "✓ Netrc Machine: $NETRC_MACHINE"
elif [[ -n "$DRONE_NETRC_MACHINE" ]]; then
  echo "PLUGIN_NETRC_MACHINE=$DRONE_NETRC_MACHINE" >> "$OUTPUT_FILE"
  echo "✓ Netrc Machine: $DRONE_NETRC_MACHINE"
fi

# Username
if [[ -n "$NETRC_USERNAME" ]]; then
  echo "PLUGIN_NETRC_USERNAME=$NETRC_USERNAME" >> "$OUTPUT_FILE"
  echo "✓ Netrc Username: $NETRC_USERNAME"
elif [[ -n "$DRONE_NETRC_USERNAME" ]]; then
  echo "PLUGIN_NETRC_USERNAME=$DRONE_NETRC_USERNAME" >> "$OUTPUT_FILE"
  echo "✓ Netrc Username: $DRONE_NETRC_USERNAME"
fi

# Password (Note: This should come from secrets, not environment)
# We just set a placeholder here - actual password should be passed via plugin 'with' config
if [[ -n "$DRONE_NETRC_PASSWORD" ]]; then
  echo "PLUGIN_NETRC_PASSWORD=$DRONE_NETRC_PASSWORD" >> "$OUTPUT_FILE"
  echo "✓ Netrc Password: [REDACTED]"
fi

# ============================================
# 6. HARNESS-SPECIFIC VARIABLES
# ============================================
if [[ -n "$HARNESS_ACCOUNT_ID" ]]; then
  echo "PLUGIN_HARNESS_ACCOUNT_ID=$HARNESS_ACCOUNT_ID" >> "$OUTPUT_FILE"
  echo "✓ Harness Account ID: $HARNESS_ACCOUNT_ID"
fi

if [[ -n "$HARNESS_ORG_ID" ]]; then
  echo "PLUGIN_HARNESS_ORG_ID=$HARNESS_ORG_ID" >> "$OUTPUT_FILE"
  echo "✓ Harness Org ID: $HARNESS_ORG_ID"
fi

if [[ -n "$HARNESS_PROJECT_ID" ]]; then
  echo "PLUGIN_HARNESS_PROJECT_ID=$HARNESS_PROJECT_ID" >> "$OUTPUT_FILE"
  echo "✓ Harness Project ID: $HARNESS_PROJECT_ID"
fi

# ============================================
# 7. BASE URL (Construct from DRONE variables)
# ============================================
if [[ -n "$DRONE_SYSTEM_PROTO" ]] && [[ -n "$DRONE_SYSTEM_HOST" ]]; then
  BASE_URL="${DRONE_SYSTEM_PROTO}://${DRONE_SYSTEM_HOST}"
  echo "PLUGIN_HARNESS_BASE_URL=$BASE_URL" >> "$OUTPUT_FILE"
  echo "HARNESS_BASE_URL=$BASE_URL" >> "$OUTPUT_FILE"
  echo "✓ Base URL: $BASE_URL"
elif [[ -n "$HARNESS_BASE_URL" ]]; then
  echo "PLUGIN_HARNESS_BASE_URL=$HARNESS_BASE_URL" >> "$OUTPUT_FILE"
  echo "✓ Base URL: $HARNESS_BASE_URL"
fi

# ============================================
# 8. OUTPUT FILE
# ============================================
if [[ -n "$DRONE_OUTPUT" ]]; then
  echo "PLUGIN_OUTPUT_FILE=$DRONE_OUTPUT" >> "$OUTPUT_FILE"
  echo "✓ Output File: $DRONE_OUTPUT"
fi

# ============================================
# 9. WORKSPACE
# ============================================
if [[ -n "$DRONE_WORKSPACE" ]]; then
  echo "PLUGIN_WORKING_DIRECTORY=$DRONE_WORKSPACE" >> "$OUTPUT_FILE"
  echo "✓ Working Directory: $DRONE_WORKSPACE"
elif [[ -n "$HARNESS_WORKSPACE" ]]; then
  echo "PLUGIN_WORKING_DIRECTORY=$HARNESS_WORKSPACE" >> "$OUTPUT_FILE"
  echo "✓ Working Directory: $HARNESS_WORKSPACE"
fi

# ============================================
# SUMMARY
# ============================================
echo "=========================================="
echo "Variable Extraction Complete!"
echo "=========================================="
echo ""
echo "Variables written to: $OUTPUT_FILE"
echo ""
echo "You can now use these in your plugin configuration:"
echo "  scm_provider: <+steps.extract_vars.output.outputVariables.PLUGIN_SCM_PROVIDER>"
echo "  repo: <+steps.extract_vars.output.outputVariables.PLUGIN_REPO>"
echo "  source_branch: <+steps.extract_vars.output.outputVariables.PLUGIN_SOURCE_BRANCH>"
echo ""
echo "=========================================="
echo "Full Variable Dump:"
echo "=========================================="
cat "$OUTPUT_FILE"
echo "=========================================="

