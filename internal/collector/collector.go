package collector

import (
	"fmt"
	"time"

	"github-due-diligence-collector/internal/github"
	"github-due-diligence-collector/internal/models"
)

// Collector gathers due diligence information about a GitHub user
type Collector struct {
	client *github.Client
}

// New creates a new Collector instance
func New(client *github.Client) *Collector {
	return &Collector{
		client: client,
	}
}

// Collect gathers all due diligence information for the specified username
func (c *Collector) Collect(username string) (*models.DueDiligence, error) {
	dd := &models.DueDiligence{
		Username:    username,
		CollectedAt: time.Now(),
	}

	fmt.Printf("Collecting profile information for %s...\n", username)
	user, err := c.client.GetUser(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	// Populate user metadata
	dd.Name = safeString(user.Name)
	dd.Email = safeString(user.Email)
	dd.Bio = safeString(user.Bio)
	dd.Company = safeString(user.Company)
	dd.Location = safeString(user.Location)
	dd.Blog = safeString(user.Blog)
	dd.TwitterUsername = safeString(user.TwitterUsername)
	dd.PublicRepos = safeInt(user.PublicRepos)
	dd.Followers = safeInt(user.Followers)
	dd.Following = safeInt(user.Following)

	if user.CreatedAt != nil {
		dd.CreatedAt = user.CreatedAt.Time
	}
	if user.UpdatedAt != nil {
		dd.UpdatedAt = user.UpdatedAt.Time
	}

	fmt.Printf("Collecting repository information...\n")
	repos, err := c.client.GetRepositories(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get repositories: %w", err)
	}

	// Separate original repos from forks and collect language statistics
	totalStars := 0
	totalForks := 0
	dd.LanguageStats = make(map[string]int)

	for _, repo := range repos {
		modelRepo := models.Repository{
			Name:        safeString(repo.Name),
			Description: safeString(repo.Description),
			Language:    safeString(repo.Language),
			Stars:       safeInt(repo.StargazersCount),
			Forks:       safeInt(repo.ForksCount),
			OpenIssues:  safeInt(repo.OpenIssuesCount),
			IsPrivate:   safeBool(repo.Private),
			IsFork:      safeBool(repo.Fork),
		}

		if repo.CreatedAt != nil {
			modelRepo.CreatedAt = repo.CreatedAt.Time
		}
		if repo.UpdatedAt != nil {
			modelRepo.UpdatedAt = repo.UpdatedAt.Time
		}

		totalStars += modelRepo.Stars
		totalForks += modelRepo.Forks

		if modelRepo.IsFork {
			dd.ForkedRepositories = append(dd.ForkedRepositories, modelRepo)
		} else {
			dd.OriginalRepositories = append(dd.OriginalRepositories, modelRepo)

			// Count languages from original repos only
			if modelRepo.Language != "" {
				dd.LanguageStats[modelRepo.Language]++
			}
		}
	}

	dd.TotalStars = totalStars
	dd.TotalForks = totalForks

	fmt.Printf("Found %d original repositories and %d forked repositories\n",
		len(dd.OriginalRepositories), len(dd.ForkedRepositories))

	// Fetch commit counts for original repositories
	fmt.Printf("Fetching commit counts for original repositories...\n")
	for i := range dd.OriginalRepositories {
		commitCount, err := c.client.GetCommitCount(username, dd.OriginalRepositories[i].Name)
		if err != nil {
			fmt.Printf("  Warning: failed to get commit count for %s: %v\n", dd.OriginalRepositories[i].Name, err)
			dd.OriginalRepositories[i].CommitCount = 0
		} else {
			dd.OriginalRepositories[i].CommitCount = commitCount
		}
	}

	// Collect contribution statistics
	fmt.Printf("Collecting contribution statistics...\n")
	contributions, err := c.client.GetUserContributions(username)
	if err != nil {
		// Non-fatal: continue without contribution stats if there's an error
		fmt.Printf("Warning: failed to collect contribution statistics: %v\n", err)
	} else {
		dd.ContributionStats = contributions
		fmt.Printf("Collected %d total contributions over the last year\n", contributions.TotalContributions)
	}

	return dd, nil
}

func safeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func safeInt(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

func safeBool(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}
