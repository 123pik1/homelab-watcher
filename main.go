package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Context is important for gracefull ending f.e. http requests
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if len(os.Args) > 1 && os.Args[1] == "-h" {
		help()
		return
	}

	file := getFileName(os.Args)

	endpoints, err := loadEndpoints(file)

	if err != nil {
		slog.Error("Error reading the file " + file + " " + err.Error())
		os.Exit(1)
	}

	var client http.Client

	ticker := setTimer()
	defer ticker.Stop()

	runCheckCycle(endpoints, &client, sigCtx)

	for {
		select {
		case <-ticker.C:
			runCheckCycle(endpoints, &client, sigCtx)
		case <-sigCtx.Done():
			return
		}
	}
}

func runCheckCycle(endps []endpoint, client *http.Client, sigCtx context.Context) {
	resultChannel := make(chan checkResult, len(endps))

	var waiter sync.WaitGroup

	for i, e := range endps {
		waiter.Add(1)
		slog.Info("checking endpoint",
			"name", e.Name,
			"url", e.ItemURL,
			"want_status", e.WantStatus,
		)
		// There will be called of checker function
		go checkURL(e, client, &waiter, resultChannel, sigCtx, i)
	}
	waiter.Wait()
	close(resultChannel)

	var results []checkResult

	for r := range resultChannel {
		endps[r.endpIndex].lastStateFailed = r.failed
		results = append(results, r)
	}

	report := makeReport(results)
	if report != "" {
		sendReport(report, client, sigCtx)
	}
}

func setTimer() *time.Ticker {
	timer, err := time.ParseDuration(os.Getenv("TIME_BETWEEN_CHECKS"))

	if err != nil || timer <= 0 {
		slog.Warn("Fallback to default value of time between checks")
		timer = 10 * time.Minute
	}
	return time.NewTicker(timer)
}

func makeReport(results []checkResult) string {
	var report string

	for _, res := range results {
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
			report += "**SUCCEEDED** "
		}
		report += "Got " + strconv.Itoa(res.statusCode) + " for wanted " + strconv.Itoa(res.wantStatus) + "\n"

		report += "in time of " + res.time.String()

		report += "\n"
	}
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
	fmt.Println("Hello in web status checker")
	fmt.Println("How to run it?")
	fmt.Println("Default command is: \n program <FILE_NAME of config>\n or the values are read from environmental variables")
	fmt.Println("-h\t help")
}
