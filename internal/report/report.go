package report

import (
	"fmt"
	"sort"
	"time"

	"github-due-diligence-collector/internal/models"
	"github.com/xuri/excelize/v2"
)

// ExcelGenerator generates an Excel report with multiple sheets
type ExcelGenerator struct {
	outputFile string
}

// NewExcelGenerator creates a new Excel report generator
func NewExcelGenerator(outputFile string) *ExcelGenerator {
	return &ExcelGenerator{
		outputFile: outputFile,
	}
}

// Generate generates an Excel report with all due diligence data
func (g *ExcelGenerator) Generate(dd *models.DueDiligence) error {
	fmt.Println("Generating Excel report...")

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Warning: failed to close Excel file: %v\n", err)
		}
	}()

	// Generate each sheet
	if err := g.generateMetadataSheet(f, dd); err != nil {
		return fmt.Errorf("failed to generate metadata sheet: %w", err)
	}

	if err := g.generateOriginalReposSheet(f, dd); err != nil {
		return fmt.Errorf("failed to generate original repositories sheet: %w", err)
	}

	if err := g.generateForkedReposSheet(f, dd); err != nil {
		return fmt.Errorf("failed to generate forked repositories sheet: %w", err)
	}

	if err := g.generateLanguagesSheet(f, dd); err != nil {
		return fmt.Errorf("failed to generate languages sheet: %w", err)
	}

	if err := g.generateStatsSheet(f, dd); err != nil {
		return fmt.Errorf("failed to generate stats sheet: %w", err)
	}

	// Delete the default "Sheet1"
	f.DeleteSheet("Sheet1")

	// Save the Excel file
	if err := f.SaveAs(g.outputFile); err != nil {
		return fmt.Errorf("failed to save Excel file: %w", err)
	}

	return nil
}

// generateMetadataSheet creates a sheet with user metadata
func (g *ExcelGenerator) generateMetadataSheet(f *excelize.File, dd *models.DueDiligence) error {
	sheetName := "Metadata"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	f.SetActiveSheet(index)

	fmt.Printf("  - Creating sheet: %s\n", sheetName)

	// Define metadata rows (Field, Value)
	metadata := [][]interface{}{
		{"Field", "Value"},
		{"Username", dd.Username},
		{"Name", dd.Name},
		{"Email", dd.Email},
		{"Bio", dd.Bio},
		{"Company", dd.Company},
		{"Location", dd.Location},
		{"Blog", dd.Blog},
		{"Twitter Username", dd.TwitterUsername},
		{"Account Created", dd.CreatedAt.Format("2006-01-02")},
		{"Last Updated", dd.UpdatedAt.Format("2006-01-02")},
		{"Public Repos", dd.PublicRepos},
		{"Followers", dd.Followers},
		{"Following", dd.Following},
		{"Total Stars", dd.TotalStars},
		{"Total Forks", dd.TotalForks},
		{"Recent Commits", dd.RecentCommits},
		{"Collected At", dd.CollectedAt.Format("2006-01-02 15:04:05")},
	}

	// Write data to sheet
	for i, row := range metadata {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		f.SetSheetRow(sheetName, cell, &row)
	}

	// Style the header row
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	f.SetCellStyle(sheetName, "A1", "B1", headerStyle)

	// Auto-fit columns
	f.SetColWidth(sheetName, "A", "A", 20)
	f.SetColWidth(sheetName, "B", "B", 50)

	return nil
}

// generateOriginalReposSheet creates a sheet with original repositories
func (g *ExcelGenerator) generateOriginalReposSheet(f *excelize.File, dd *models.DueDiligence) error {
	sheetName := "Original Repositories"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	fmt.Printf("  - Creating sheet: %s\n", sheetName)

	// Write header
	header := []interface{}{
		"Name",
		"Description",
		"Language",
		"Stars",
		"Forks",
		"Commits Count",
		"Created At",
		"Updated At",
	}
	f.SetSheetRow(sheetName, "A1", &header)

	// Style the header row
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	f.SetCellStyle(sheetName, "A1", "H1", headerStyle)

	// Sort repositories by UpdatedAt (most recent first)
	repos := make([]models.Repository, len(dd.OriginalRepositories))
	copy(repos, dd.OriginalRepositories)
	sort.Slice(repos, func(i, j int) bool {
		return repos[i].UpdatedAt.After(repos[j].UpdatedAt)
	})

	// Write repository data
	for i, repo := range repos {
		row := []interface{}{
			repo.Name,
			repo.Description,
			repo.Language,
			repo.Stars,
			repo.Forks,
			repo.CommitCount,
			formatRelativeTime(repo.CreatedAt),
			formatRelativeTime(repo.UpdatedAt),
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		f.SetSheetRow(sheetName, cell, &row)
	}

	// Auto-fit columns
	f.SetColWidth(sheetName, "A", "A", 30)
	f.SetColWidth(sheetName, "B", "B", 50)
	f.SetColWidth(sheetName, "C", "C", 15)
	f.SetColWidth(sheetName, "D", "F", 12)
	f.SetColWidth(sheetName, "G", "H", 12)

	return nil
}

// generateForkedReposSheet creates a sheet with forked repositories
func (g *ExcelGenerator) generateForkedReposSheet(f *excelize.File, dd *models.DueDiligence) error {
	sheetName := "Forked Repositories"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	fmt.Printf("  - Creating sheet: %s\n", sheetName)

	// Write header
	header := []interface{}{
		"Name",
		"Description",
		"Language",
		"Stars",
		"Forks",
		"Created At",
		"Updated At",
	}
	f.SetSheetRow(sheetName, "A1", &header)

	// Style the header row
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	f.SetCellStyle(sheetName, "A1", "G1", headerStyle)

	// Sort repositories by UpdatedAt (most recent first)
	repos := make([]models.Repository, len(dd.ForkedRepositories))
	copy(repos, dd.ForkedRepositories)
	sort.Slice(repos, func(i, j int) bool {
		return repos[i].UpdatedAt.After(repos[j].UpdatedAt)
	})

	// Write repository data
	for i, repo := range repos {
		row := []interface{}{
			repo.Name,
			repo.Description,
			repo.Language,
			repo.Stars,
			repo.Forks,
			formatRelativeTime(repo.CreatedAt),
			formatRelativeTime(repo.UpdatedAt),
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		f.SetSheetRow(sheetName, cell, &row)
	}

	// Auto-fit columns
	f.SetColWidth(sheetName, "A", "A", 30)
	f.SetColWidth(sheetName, "B", "B", 50)
	f.SetColWidth(sheetName, "C", "C", 15)
	f.SetColWidth(sheetName, "D", "E", 12)
	f.SetColWidth(sheetName, "F", "G", 12)

	return nil
}

// generateLanguagesSheet creates a sheet with programming language statistics
func (g *ExcelGenerator) generateLanguagesSheet(f *excelize.File, dd *models.DueDiligence) error {
	sheetName := "Languages"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	fmt.Printf("  - Creating sheet: %s\n", sheetName)

	// Write header
	header := []interface{}{"Language", "Repository Count"}
	f.SetSheetRow(sheetName, "A1", &header)

	// Style the header row
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	f.SetCellStyle(sheetName, "A1", "B1", headerStyle)

	// Sort languages by count (descending)
	type languageCount struct {
		language string
		count    int
	}

	var languages []languageCount
	for lang, count := range dd.LanguageStats {
		languages = append(languages, languageCount{language: lang, count: count})
	}

	sort.Slice(languages, func(i, j int) bool {
		return languages[i].count > languages[j].count
	})

	// Write language data
	for i, lc := range languages {
		row := []interface{}{
			lc.language,
			lc.count,
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		f.SetSheetRow(sheetName, cell, &row)
	}

	// Auto-fit columns
	f.SetColWidth(sheetName, "A", "A", 20)
	f.SetColWidth(sheetName, "B", "B", 18)

	return nil
}

// formatRelativeTime formats a time as relative to now (e.g., "3yr 2mo 21d")
func formatRelativeTime(t time.Time) string {
	now := time.Now()
	duration := now.Sub(t)

	if duration < 0 {
		return "0d"
	}

	// Calculate years, months, and days
	years := 0
	months := 0
	days := int(duration.Hours() / 24)

	// Calculate years
	for days >= 365 {
		years++
		days -= 365
	}

	// Calculate months (approximate as 30 days)
	for days >= 30 {
		months++
		days -= 30
	}

	// Build the relative time string
	if years > 0 && months > 0 && days > 0 {
		return fmt.Sprintf("%dyr %dmo %dd", years, months, days)
	} else if years > 0 && months > 0 {
		return fmt.Sprintf("%dyr %dmo", years, months)
	} else if years > 0 && days > 0 {
		return fmt.Sprintf("%dyr %dd", years, days)
	} else if months > 0 && days > 0 {
		return fmt.Sprintf("%dmo %dd", months, days)
	} else if years > 0 {
		return fmt.Sprintf("%dyr", years)
	} else if months > 0 {
		return fmt.Sprintf("%dmo", months)
	} else if days > 0 {
		return fmt.Sprintf("%dd", days)
	}

	return "0d"
}

// generateStatsSheet creates a sheet with user contribution statistics
func (g *ExcelGenerator) generateStatsSheet(f *excelize.File, dd *models.DueDiligence) error {
	// Skip if no contribution stats available
	if dd.ContributionStats == nil {
		fmt.Printf("  - Skipping Stats sheet (no contribution data available)\n")
		return nil
	}

	sheetName := "Stats"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}

	fmt.Printf("  - Creating sheet: %s\n", sheetName)

	stats := dd.ContributionStats

	// Section 1: Summary Statistics
	summaryHeader := []interface{}{"Metric", "Value"}
	f.SetSheetRow(sheetName, "A1", &summaryHeader)

	summaryData := [][]interface{}{
		{"Total Commits (Last Year)", stats.TotalCommits},
		{"Total Issues Opened (Last Year)", stats.TotalIssues},
		{"Total Pull Requests (Last Year)", stats.TotalPullRequests},
		{"Total PR Reviews (Last Year)", stats.TotalPullRequestReviews},
		{"Total Repositories Created (Last Year)", stats.TotalRepositoriesCreated},
		{"Total Contributions (Last Year)", stats.TotalContributions},
	}

	for i, row := range summaryData {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		f.SetSheetRow(sheetName, cell, &row)
	}

	// Style the summary header
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	f.SetCellStyle(sheetName, "A1", "B1", headerStyle)

	// Column widths for summary
	f.SetColWidth(sheetName, "A", "A", 40)
	f.SetColWidth(sheetName, "B", "B", 15)

	// Section 2: Daily Breakdown (starts at row 10)
	breakdownStartRow := 10
	breakdownHeader := []interface{}{"Week Starting", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	cell, _ := excelize.CoordinatesToCellName(1, breakdownStartRow)
	f.SetSheetRow(sheetName, cell, &breakdownHeader)

	// Style the breakdown header
	startCell := fmt.Sprintf("A%d", breakdownStartRow)
	endCell := fmt.Sprintf("H%d", breakdownStartRow)
	f.SetCellStyle(sheetName, startCell, endCell, headerStyle)

	// Group daily contributions by week
	weeks := groupContributionsByWeek(stats.DailyContributions)

	// Write weekly data
	currentRow := breakdownStartRow + 1
	for _, week := range weeks {
		row := []interface{}{
			week.StartDate.Format("2006-01-02"),
			week.Days[1], // Monday
			week.Days[2], // Tuesday
			week.Days[3], // Wednesday
			week.Days[4], // Thursday
			week.Days[5], // Friday
			week.Days[6], // Saturday
			week.Days[0], // Sunday
		}
		cell, _ := excelize.CoordinatesToCellName(1, currentRow)
		f.SetSheetRow(sheetName, cell, &row)
		currentRow++
	}

	// Column widths for breakdown
	f.SetColWidth(sheetName, "A", "A", 15)
	f.SetColWidth(sheetName, "B", "H", 8)

	return nil
}

// WeekData represents contribution data for one week
type WeekData struct {
	StartDate time.Time
	Days      [7]int // Sunday=0, Monday=1, ..., Saturday=6
}

// groupContributionsByWeek organizes daily contributions into weeks
func groupContributionsByWeek(dailyContribs []models.DailyContribution) []WeekData {
	if len(dailyContribs) == 0 {
		return []WeekData{}
	}

	var weeks []WeekData
	var currentWeek *WeekData

	for _, day := range dailyContribs {
		// If it's Sunday or first day, start a new week
		if day.Weekday == 0 || currentWeek == nil {
			if currentWeek != nil {
				weeks = append(weeks, *currentWeek)
			}
			currentWeek = &WeekData{
				StartDate: day.Date,
				Days:      [7]int{},
			}
		}

		// Add contribution count to appropriate day
		currentWeek.Days[day.Weekday] = day.ContributionCount
	}

	// Add the last week
	if currentWeek != nil {
		weeks = append(weeks, *currentWeek)
	}

	return weeks
}
