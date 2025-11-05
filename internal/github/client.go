package github

import (
	"context"
	"fmt"
	"time"

	"github-due-diligence-collector/internal/models"
	"github.com/google/go-github/v57/github"
	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

// Client wraps the GitHub API client
type Client struct {
	gh  *github.Client
	gql *githubv4.Client
	ctx context.Context
}

// NewClient creates a new GitHub client
// token is optional - if empty, uses unauthenticated requests (lower rate limit)
func NewClient(token string) *Client {
	ctx := context.Background()

	var restClient *github.Client
	var graphqlClient *githubv4.Client

	if token != "" {
		ts := oauth2.StaticTokenSource(
			&oauth2.Token{AccessToken: token},
		)
		tc := oauth2.NewClient(ctx, ts)
		restClient = github.NewClient(tc)
		graphqlClient = githubv4.NewClient(tc)
	} else {
		restClient = github.NewClient(nil)
		graphqlClient = githubv4.NewClient(nil)
	}

	return &Client{
		gh:  restClient,
		gql: graphqlClient,
		ctx: ctx,
	}
}

// GetUser fetches user information from GitHub
func (c *Client) GetUser(username string) (*github.User, error) {
	user, _, err := c.gh.Users.Get(c.ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// GetRepositories fetches all public repositories for a user
func (c *Client) GetRepositories(username string) ([]*github.Repository, error) {
	opt := &github.RepositoryListOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	var allRepos []*github.Repository
	for {
		repos, resp, err := c.gh.Repositories.List(c.ctx, username, opt)
		if err != nil {
			return nil, fmt.Errorf("failed to list repositories: %w", err)
		}
		allRepos = append(allRepos, repos...)

		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return allRepos, nil
}

// GetUserContributions fetches user contribution statistics for the last 365 days
func (c *Client) GetUserContributions(username string) (*models.ContributionStats, error) {
	// Calculate date range (last 365 days)
	now := time.Now()
	from := githubv4.DateTime{Time: now.AddDate(0, 0, -365)}
	to := githubv4.DateTime{Time: now}

	// Define GraphQL query structure
	var query struct {
		User struct {
			ContributionsCollection struct {
				TotalCommitContributions            int
				TotalIssueContributions             int
				TotalPullRequestContributions       int
				TotalPullRequestReviewContributions int
				TotalRepositoryContributions        int
				ContributionCalendar                struct {
					TotalContributions int
					Weeks              []struct {
						ContributionDays []struct {
							ContributionCount int
							Date              string
							Weekday           int
						}
					}
				}
			} `graphql:"contributionsCollection(from: $from, to: $to)"`
		} `graphql:"user(login: $username)"`
	}

	// Execute GraphQL query
	variables := map[string]interface{}{
		"username": githubv4.String(username),
		"from":     from,
		"to":       to,
	}

	err := c.gql.Query(c.ctx, &query, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to query contributions: %w", err)
	}

	// Convert to our models
	stats := &models.ContributionStats{
		TotalCommits:             query.User.ContributionsCollection.TotalCommitContributions,
		TotalIssues:              query.User.ContributionsCollection.TotalIssueContributions,
		TotalPullRequests:        query.User.ContributionsCollection.TotalPullRequestContributions,
		TotalPullRequestReviews:  query.User.ContributionsCollection.TotalPullRequestReviewContributions,
		TotalRepositoriesCreated: query.User.ContributionsCollection.TotalRepositoryContributions,
		TotalContributions:       query.User.ContributionsCollection.ContributionCalendar.TotalContributions,
		DailyContributions:       []models.DailyContribution{},
	}

	// Extract daily contributions from calendar
	for _, week := range query.User.ContributionsCollection.ContributionCalendar.Weeks {
		for _, day := range week.ContributionDays {
			date, err := time.Parse("2006-01-02", day.Date)
			if err != nil {
				fmt.Printf("Warning: failed to parse contribution date '%s': %v\n", day.Date, err)
				continue
			}
			stats.DailyContributions = append(stats.DailyContributions, models.DailyContribution{
				Date:              date,
				ContributionCount: day.ContributionCount,
				Weekday:           day.Weekday,
			})
		}
	}

	return stats, nil
}

// GetCommitCount fetches the total number of commits in a repository
func (c *Client) GetCommitCount(owner, repo string) (int, error) {
	opt := &github.CommitsListOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	totalCommits := 0
	for {
		commits, resp, err := c.gh.Repositories.ListCommits(c.ctx, owner, repo, opt)
		if err != nil {
			return 0, fmt.Errorf("failed to list commits: %w", err)
		}

		totalCommits += len(commits)

		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return totalCommits, nil
}
