# GitHub Due Diligence Collector

A command-line tool for collecting comprehensive due diligence information about GitHub users and their repositories. Generates a detailed Excel report with multiple sheets covering user metadata, repository information, programming languages, and contribution statistics.

## Features

- **User Metadata**: Profile information including bio, location, company, followers, and more
- **Repository Analysis**: Separate sheets for original and forked repositories
- **Commit Tracking**: Total commit count for each original repository
- **Language Statistics**: Programming language distribution across repositories
- **Contribution Stats**: Year-long contribution history including commits, PRs, issues, and reviews
- **Activity Calendar**: Daily contribution breakdown organized by week
- **Smart Formatting**: Relative time formatting (e.g., "3yr 2mo 21d ago")
- **Excel Output**: Single consolidated Excel file with multiple organized sheets

## Installation

### Prerequisites

- Go 1.21 or higher
- GitHub account (optional, but recommended for higher API rate limits)

### Build from Source

```bash
# Clone the repository
git clone https://github.com/Dzhuneyt/github-user-due-diligence-analysis.git
cd github-user-due-diligence-analysis

# Build the application
go build -o github-due-diligence-collector

# Run the application
./github-due-diligence-collector -user USERNAME
```

## Usage

### Basic Usage (No Authentication)

```bash
./github-due-diligence-collector -user octocat
```

**Note**: Without authentication, you're limited to 60 API requests per hour, which may not be sufficient for users with many repositories.

### Recommended Usage (With Authentication)

```bash
./github-due-diligence-collector -user octocat -token YOUR_GITHUB_TOKEN
```

### Custom Output Location

```bash
./github-due-diligence-collector -user octocat -token YOUR_TOKEN -output /path/to/report.xlsx
```

## Command-Line Flags

| Flag | Description | Default | Required |
|------|-------------|---------|----------|
| `-user` | GitHub username to analyze | - | Yes |
| `-token` | GitHub personal access token | - | No |
| `-output` | Output Excel file path | `YYYY-MM-DD-username-due-diligence.xlsx` | No |

## Setting Up GitHub Authentication

To access contribution statistics and avoid rate limits, you'll need a GitHub Personal Access Token:

1. Go to GitHub → **Settings** → **Developer settings** → **Personal access tokens** → **Tokens (classic)**
2. Click **Generate new token (classic)**
3. Give it a descriptive name (e.g., "Due Diligence Collector")
4. Select scopes:
   - `public_repo` or `repo` - for repository data
   - `read:user` - for contribution statistics
5. Click **Generate token**
6. Copy the token and use it with the `-token` flag

**Security Note**: Keep your token secure and never commit it to version control.

## Output Structure

The generated Excel file contains the following sheets:

### 1. Metadata
User profile information in key-value format:
- Username, Name, Email
- Bio, Company, Location
- Blog, Twitter Username
- Account Creation/Update Dates
- Public Repos, Followers, Following
- Total Stars, Total Forks
- Collection Timestamp

### 2. Original Repositories
Table of user's original (non-forked) repositories:
- Name
- Description
- Language
- Stars
- Forks
- Commits Count
- Created At (relative time)
- Updated At (relative time)

**Sorted by**: Most recently updated first

### 3. Forked Repositories
Table of user's forked repositories with the same columns as Original Repositories (except Commits Count).

**Sorted by**: Most recently updated first

### 4. Languages
Programming language statistics:
- Language name
- Number of repositories using that language

**Sorted by**: Repository count (descending)

### 5. Stats (Requires Authentication)
Contribution statistics for the last 365 days:

**Summary Section:**
- Total Commits
- Total Issues Opened
- Total Pull Requests
- Total PR Reviews
- Total Repositories Created
- Total Contributions

**Daily Breakdown Section:**
Weekly calendar showing contribution counts for each day of the week.

## Rate Limiting

GitHub API has rate limits that vary based on authentication:

| Authentication | Rate Limit | Typical Use Case |
|----------------|------------|------------------|
| **None** | 60 requests/hour | Testing, users with few repos |
| **Personal Access Token** | 5,000 requests/hour | Production use, detailed analysis |

### Rate Limit Considerations

- **Without token**: Suitable for users with fewer than 10 repositories
- **With token**: Recommended for all production use
- **Commit counts**: Each repository requires additional API calls
- **Graceful degradation**: Tool continues if rate limits are hit, skipping unavailable data

## Examples

### Example 1: Analyze a User's Profile

```bash
./github-due-diligence-collector -user torvalds -token ghp_your_token_here
```

**Output**: `2025-11-05-torvalds-due-diligence.xlsx`

### Example 2: Custom Output Path

```bash
./github-due-diligence-collector \
  -user octocat \
  -token ghp_your_token_here \
  -output ~/Documents/octocat-analysis.xlsx
```

### Example 3: Quick Check Without Authentication

```bash
./github-due-diligence-collector -user smalluser
```

**Note**: Stats sheet will be skipped without authentication.

## Error Handling

The tool handles errors gracefully:

- **Rate limit exceeded**: Shows warning, skips affected data, continues with remaining operations
- **Repository not found**: Shows warning, sets commit count to 0
- **Authentication failure**: Shows warning, continues with unauthenticated requests
- **Network errors**: Reports error and exits

## Technical Details

### Built With

- **Go 1.21+**
- **GitHub REST API** - User and repository data
- **GitHub GraphQL API** - Contribution statistics
- **Libraries**:
  - `google/go-github/v57` - GitHub REST API client
  - `shurcooL/githubv4` - GitHub GraphQL API client
  - `xuri/excelize/v2` - Excel file generation
  - `golang.org/x/oauth2` - OAuth2 authentication

### Project Structure

```
github-due-diligence-collector/
├── main.go                          # CLI entry point
├── internal/
│   ├── models/
│   │   └── diligence.go            # Data models
│   ├── github/
│   │   └── client.go               # GitHub API client
│   ├── collector/
│   │   └── collector.go            # Data collection logic
│   └── report/
│       └── report.go               # Excel report generation
├── go.mod
├── go.sum
└── README.md
```

## Troubleshooting

### "API rate limit exceeded"

**Problem**: You've hit GitHub's rate limit.

**Solution**:
- Use a GitHub personal access token with `-token` flag
- Wait for rate limit to reset (shown in error message)

### "Failed to query contributions"

**Problem**: Contribution stats require authentication.

**Solution**: Provide a GitHub token with `read:user` scope.

### "Failed to get commit count"

**Problem**: Rate limit hit or repository is empty/private.

**Solution**:
- Use authentication for higher rate limits
- Check that repositories are public
- Tool will continue with `CommitCount = 0` for affected repos

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Author

Created as a due diligence tool for analyzing GitHub developer profiles.
