package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

func main() {

	if len(os.Args) > 1 && os.Args[1] == "-h" {
		help()
		return
	}

	file := getFileName(os.Args)

	endpoints, err := loadEndpoints(file)

	if err != nil {
		fmt.Print("Error reading the file: " + file + "\n")
		os.Exit(1)
	}

	var client http.Client

	runCheckCycle(endpoints, &client)

}

func runCheckCycle(endps []endpoint, client *http.Client) {
	resultChannel := make(chan checkResult, len(endps))

	var waiter sync.WaitGroup

	for _, e := range endps {
		waiter.Add(1)
		fmt.Print(e.Name + "\n" + e.ItemURL + "\n" + strconv.Itoa(e.WantStatus) + "\n")
		// There will be called of checker function
		go checkURL(e, client, &waiter, resultChannel)
	}
	waiter.Wait()
	close(resultChannel)
	report := makeReport(resultChannel)
	sendReport(report, client)
}

func getTimer() time.Duration {
	timer, err := time.ParseDuration(os.Getenv("TIME_BETWEEN_CHECKS"))

	if err != nil {
		timer, _ = time.ParseDuration("10m")
	}
	fmt.Print(timer)
	return timer
}

func makeReport(results chan checkResult) string {
	var report string

	for res := range results {
		if res.prevFailed == res.failed {
			continue
		}
		report += "# " + res.name + "\n"
		if res.failed {
			report += "**ERROR** \n"
			if res.err != nil {
				report += "with text " + res.err.Error() + "\n"
			}
		} else {
			report += "**SUCCEDED** "
		}
		report += "Got " + strconv.Itoa(res.statusCode) + " for wanted " + strconv.Itoa(res.wantStatus) + "\n"

		report += "in time of " + res.time.String()

		report += "\n"
	}
	fmt.Print(report)
	return report
}

// Get file name from which read the instances to check
//
// Chooses input argument if possible, else takes FILE_NAME environment var
func getFileName(args []string) string {
	if len(args) > 1 {
		return args[1]
	}
	return os.Getenv("CONFIG_FILE_NAME")
}

func help() {
	fmt.Print("Hello in web status checker\n")
	fmt.Print("How to run it?\n")
	fmt.Print("Default command is: \n program <FILE_NAME of config> <DISCORD_WEBHOOK>\n or the values are read from environmental variables\n")
	fmt.Print("-h\t help\n")
}
