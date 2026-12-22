package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
)

func main() {

	file := getFileName(os.Args)

	endpoints, err := loadEndpoints(file)

	if err != nil {
		fmt.Print("Error reading the file: " + file + "\n")
		return
	}

	var client http.Client

	resultChannel := make(chan checkResult, len(endpoints))

	var waiter sync.WaitGroup

	for _, e := range endpoints {
		waiter.Add(1)
		fmt.Print(e.Name + "\n" + e.ItemURL + "\n" + strconv.Itoa(e.WantStatus) + "\n")
		// There will be called of checker function
		go checkURL(e, &client, &waiter, resultChannel)
	}
	waiter.Wait()
	close(resultChannel)

	var report string

	for res := range resultChannel {
		report += "#" + res.name + "\n"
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
}

// Get file name from which read the instances to check
//
// Chooses input argument if possible, else takes FILE_NAME environment var
func getFileName(args []string) string {
	if len(args) > 1 {
		return args[1]
	}
	return os.Getenv("FILE_NAME")
}

func help() {
	fmt.Print("Hello in ")
	fmt.Print("-h help")
}
