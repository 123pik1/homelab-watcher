package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"

	"rsc.io/quote"
)

func main() {
	fmt.Print(quote.Go())

	file := getFileName(os.Args)

	endpoints, error := loadEndpoints(file)

	if error == nil {
		return
	}

	var client http.Client

	var waiter sync.WaitGroup

	for _, e := range endpoints {
		waiter.Add(1)
		// There will be called of checker function
	}
	waiter.Wait()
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
