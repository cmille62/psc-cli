package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cmille62/psc-cli/config"
	"github.com/cmille62/psc-cli/utils"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize PSC Code configurations",
	Args:  cobra.ExactArgs(0),
	Run:   initRun,
}

var initLiquibaseCmd = &cobra.Command{
	Use:   "liquibase",
	Short: "Initialize Liquibase SQL table configuration",
	Args:  cobra.ExactArgs(0),
	Run:   initLiquibaseRun,
}

func init() {
	RootCmd.AddCommand(initCmd)
	initCmd.AddCommand(initLiquibaseCmd)
}

func initRun(cmd *cobra.Command, args []string) {
	configFile := "psccli.ini"

	if _, err := os.Stat(configFile); err == nil {
		fmt.Printf("Config file %s already exists. Overwrite? (y/n): ", configFile)

		var response string
		fmt.Scanln(&response)

		if strings.ToLower(response) != "y" {
			fmt.Println("Aborting initialization...")
			return
		}
	}

	reader := bufio.NewReader(os.Stdin)

	apiUrl, err := utils.PromptInput(reader, "Enter PSC Tool API URL", config.APIDefaultUrl)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading API Url: %v\n", err)
	}

	// Remove trailing slash if present
	if strings.HasSuffix(apiUrl, "/") {
		apiUrl = strings.TrimRight(apiUrl, "/")
	}

	content := fmt.Sprintf(`[default]
api_url = %s
`, apiUrl)

	err = os.WriteFile(configFile, []byte(content), 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write config file: %v\n", err)
		os.Exit(1)
	}

	absPath, _ := filepath.Abs(configFile)
	fmt.Printf("Configuration file saved to %s\n", absPath)
}

func initLiquibaseRun(cmd *cobra.Command, args []string) {
	configFile := "psccli.ini"

	reader := bufio.NewReader(os.Stdin)

	sqlTablespace, err := utils.PromptInput(reader, "SQL tablespace (leave empty if none)", "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading SQL tablespace: %v\n", err)
		return
	}

	defaultTableName := "psc_codes"
	sqlTableName, err := utils.PromptInput(reader, "SQL table name", defaultTableName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading SQL table name: %v\n", err)
		return
	}
	if sqlTableName == "" {
		sqlTableName = defaultTableName
	}

	var lines []string
	if _, err := os.Stat(configFile); err == nil {
		content, err := os.ReadFile(configFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read config file: %v\n", err)
			return
		}
		lines = strings.Split(string(content), "\n")
	} else {
		// Initialize with [default] section if file does not exist
		lines = []string{"[default]"}
	}

	inDefaultSection := false
	var newLines []string
	foundTablespace := false
	foundTableName := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Detect section headers
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			if trimmed == "[default]" {
				inDefaultSection = true
			} else {
				inDefaultSection = false
			}
		}

		if inDefaultSection {
			if strings.HasPrefix(trimmed, "sql_tablespace") {
				newLines = append(newLines, fmt.Sprintf("sql_tablespace = %s", sqlTablespace))
				foundTablespace = true
				continue
			}
			if strings.HasPrefix(trimmed, "sql_tablename") {
				newLines = append(newLines, fmt.Sprintf("sql_tablename = %s", sqlTableName))
				foundTableName = true
				continue
			}
		}

		newLines = append(newLines, line)

		// If last line and still in default section, and keys missing, insert them after last key of default
		if i == len(lines)-1 && inDefaultSection {
			if !foundTablespace {
				newLines = append(newLines, fmt.Sprintf("sql_tablespace = %s", sqlTablespace))
			}
			if !foundTableName {
				newLines = append(newLines, fmt.Sprintf("sql_tablename = %s", sqlTableName))
			}
		}
	}

	// If file has no [default] section, add it and the keys at the end
	if !inDefaultSection && !containsSection(lines, "default") {
		newLines = append(newLines, "")
		newLines = append(newLines, "[default]")
		newLines = append(newLines, fmt.Sprintf("sql_tablespace = %s", sqlTablespace))
		newLines = append(newLines, fmt.Sprintf("sql_tablename = %s", sqlTableName))
	}

	err = os.WriteFile(configFile, []byte(strings.Join(newLines, "\n")), 0600)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write config file: %v\n", err)
		os.Exit(1)
	}

	absPath, _ := filepath.Abs(configFile)
	fmt.Printf("Config file %s updated with Liquibase settings.\n", absPath)
}

// Helper to check if a section exists in the file
func containsSection(lines []string, section string) bool {
	sectionHeader := "[" + section + "]"
	for _, line := range lines {
		if strings.TrimSpace(line) == sectionHeader {
			return true
		}
	}
	return false
}
