package cli

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/cmille62/psc-cli/config"
	"github.com/cmille62/psc-cli/types"
	"github.com/cmille62/psc-cli/utils"
	"github.com/spf13/cobra"

	"github.com/go-resty/resty/v2"
)

var outputType string

var searchCmd = &cobra.Command{
	Use:   "search [code]",
	Short: "Search for a PSC code",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runWithAPIUrl(func(apiUrl string) error {
			query := args[0]
			if query == "" {
				return fmt.Errorf("query must be defined")
			}
			url := fmt.Sprintf("%s/search?q=%s", apiUrl, query)
			fmt.Printf("Searching for PSC Codes matching [ %s ]\n", query)
			return runRequestAndDisplay(url, fmt.Sprintf("Query [ %s ] returned %%d results.", query))
		})
	},
}

var searchAllCmd = &cobra.Command{
	Use:   "all [code]",
	Short: "Fetch all PSC codes",
	Args:  cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		runWithAPIUrl(func(apiUrl string) error {
			url := fmt.Sprintf("%s/pscs", apiUrl)
			fmt.Println("Fetching all PSC Codes")
			return runRequestAndDisplay(url, "PSC Codes included %d results.")
		})
	},
}

var fetchByCodeCmd = &cobra.Command{
	Use:   "code [code]",
	Short: "Fetch by PSC code",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runWithAPIUrl(func(apiUrl string) error {
			code := args[0]
			if code == "" {
				return fmt.Errorf("code must be defined")
			}
			url := fmt.Sprintf("%s/pscs/%s", apiUrl, code)
			fmt.Printf("Fetching PSC Code [ %s ] data\n", code)
			return runRequestAndDisplay(url, fmt.Sprintf("PSC Code [ %s ] result", code))
		})
	},
}

func init() {
	for _, cmd := range []*cobra.Command{searchCmd, searchAllCmd, fetchByCodeCmd} {
		cmd.Flags().StringVarP(&outputType, "type", "t", "json", "Output format (e.g. json, yaml, liquibase-psql)")
		RootCmd.AddCommand(cmd)
	}
}

// Handle fetching the config for required parameters
func runWithAPIUrl(handler func(apiUrl string) error) {
	reader := bufio.NewReader(os.Stdin)
	apiUrl, err := utils.LoadConfig(reader, "apiUrl", config.APIDefaultUrl)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}
	if err := handler(apiUrl); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

// Handle running the REST request and record output accordingly
func runRequestAndDisplay(url string, countMsgFormat string) error {
	response, err := makeGetRequest(url)
	if err != nil {
		return err
	}

	fmt.Printf(countMsgFormat+"\n", response.Count.Value)
	handleOutput(response)
	return nil
}

// Handle outputting the first 10 PSC Code results via cli
func outputFirstTen(response types.SearchResponse) {
	fmt.Printf("\n%-10s %-10s %-50s\n", "Code", "Type", "Name")

	var i = 0
	for i = 0; i < len(response.Psc) && i < 10; i++ {
		fmt.Printf("%-10s %-10s %-50s\n", response.Psc[i].PscCode, response.Psc[i].PscType, response.Psc[i].PscCodeLongName)
	}
	fmt.Println("")
}

// Handle outputting the results to the desired format file
func handleOutput(response types.SearchResponse) {
	fmt.Printf("Returned %d PSC Code results.\n", response.Count.Value)

	outputFirstTen(response)
	var formatter types.Formatter

	switch outputType {
	case "liquibase-psql":
		formatter = utils.LiquibasePSQLFormatter{}
	case "json":
		formatter = utils.JSONFormatter{}
	case "yaml":
		formatter = utils.YAMLFormatter{}
	default:
		fmt.Fprintf(os.Stderr, "Unknown output type: %s\n", outputType)
		os.Exit(1)
	}

	fullPath := utils.BuildFilepath(formatter.Extension())

	if err := formatter.Save(response.Psc, fullPath); err != nil {
		log.Fatalf("Failed saving output: %v", err)
	}
	fmt.Printf("Saved full results to %s\n", fullPath)
}

// Handle an GET REST request returning the PSC Code Search Response
func makeGetRequest(url string) (types.SearchResponse, error) {
	client := resty.New()
	var result types.SearchResponse

	response, err := client.R().
		SetResult(&result).
		Get(url)

	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return types.SearchResponse{}, err
	}
	if response.StatusCode() == 404 {
		fmt.Printf("Unable to find requested PSC Code/s.")
		os.Exit(1)
	} else if response.StatusCode() >= 400 {
		fmt.Printf("Error response (%d): %s\n", response.StatusCode(), response.String())
		return types.SearchResponse{}, fmt.Errorf("error response %s", response.String())
	}

	// if result.Count.Value > len(result.Psc) {
	// 	response, err := client.R().
	// 		SetResult(&result).
	// 		Get(url)
	// }

	return result, nil
}
