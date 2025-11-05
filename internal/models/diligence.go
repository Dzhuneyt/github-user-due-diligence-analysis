package models

import "time"

// DueDiligence represents the collected information about a GitHub user
type DueDiligence struct {
	// User metadata
	Username      string
	Name          string
	Email         string
	Bio           string
	Company       string
	Location      string
	Blog          string
	TwitterUsername string

	// Account information
	CreatedAt     time.Time
	UpdatedAt     time.Time
	PublicRepos   int
	Followers     int
	Following     int

	// Repository collections
	OriginalRepositories []Repository
	ForkedRepositories   []Repository

	// Repository statistics
	TotalStars    int
	TotalForks    int

	// Language statistics (language -> count of repos using it)
	LanguageStats map[string]int

	// Activity metrics
	RecentCommits int

	// Contribution statistics (last year)
	ContributionStats *ContributionStats

	// Timestamps
	CollectedAt   time.Time
}

// Repository represents key information about a repository
type Repository struct {
	Name          string
	Description   string
	Language      string
	Stars         int
	Forks         int
	OpenIssues    int
	CommitCount   int
	CreatedAt     time.Time
	UpdatedAt     time.Time
	IsPrivate     bool
	IsFork        bool
}

// ContributionStats represents user contribution statistics from GitHub
type ContributionStats struct {
	// Total contribution counts (last 365 days)
	TotalCommits             int
	TotalIssues              int
	TotalPullRequests        int
	TotalPullRequestReviews  int
	TotalRepositoriesCreated int
	TotalContributions       int

	// Daily contribution breakdown
	DailyContributions []DailyContribution
}

// DailyContribution represents contributions on a specific day
type DailyContribution struct {
	Date              time.Time
	ContributionCount int
	Weekday           int // 0 = Sunday, 6 = Saturday
}
