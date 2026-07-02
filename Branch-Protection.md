# Branch Protection on Main

Applied via gh api PUT to /repos/tcuKhadi/weread.sh/branches/main/protection.

Configuration:
- required_status_checks.strict: true
- required_status_checks.contexts: [build]
- enforce_admins: true
- required_pull_request_reviews.required_approving_review_count: 0
- restrictions: null

Verified via:
gh api repos/tcuKhadi/weread.sh/branches/main/protection
