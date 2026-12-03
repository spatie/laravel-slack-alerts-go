#!/usr/bin/env python3
"""Configure GitHub metadata and features for the configured repository."""

import os
import subprocess

env = os.environ.copy()
if not env.get("GITHUB_ENVIRONMENTS_TOKEN"):
    raise SystemExit("Set GITHUB_ENVIRONMENTS_TOKEN to a token with repository Administration write access.")
env["GH_TOKEN"] = env["GITHUB_ENVIRONMENTS_TOKEN"]
subprocess.run([
    "gh", "api", "--method", "PATCH", "repos/spatie/laravel-slack-alerts-go",
    "-f", "description=" + "Send Slack alerts from Laravel Go",
    "-f", "homepage=https://spatie.be/docs/laravel-slack-alerts-go",
    "-F", "has_discussions=true", "-F", "has_projects=false", "-F", "has_wiki=false",
    "-F", "delete_branch_on_merge=true", "--silent",
], env=env, check=True)
