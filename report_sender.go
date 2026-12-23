package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type reportMessage struct {
	Content string `json:"content"`
}

func parseReport(report string) []reportMessage {
	var messages []reportMessage

	messages = append(messages, reportMessage{Content: report})

	// In future here should be dividing to few messages

	return messages
}

func sendReport(report string, client *http.Client, programCtx context.Context) {
	messages := parseReport(report)

	dcWebhook := getDcWebHook(os.Args)

	for _, m := range messages {
		parsed, err := parseMessage(m)

		if err != nil {
			fmt.Print("Error parsing message to Discord: " + err.Error())
			return
		}

		m.sendMessage(client, dcWebhook, parsed, programCtx)

	}
}

func (reportMessage) sendMessage(client *http.Client, webhook string, parsedBytes io.Reader, programCtx context.Context) {
	t, _ := time.ParseDuration("10s")

	ctx, cancel := context.WithTimeout(programCtx, t)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, parsedBytes)

	if err != nil {
		fmt.Print(err.Error())
		return
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)

	if err != nil {
		fmt.Print(err.Error())
		return
	}

	if resp.StatusCode >= 400 {
		fmt.Print(resp.StatusCode)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode == 204 {
		fmt.Print("Report sent")
	}

}

func parseMessage(m reportMessage) (io.Reader, error) {
	p, err := json.Marshal(m)

	if err != nil {
		return nil, err
	}

	return bytes.NewReader(p), nil

}

func getDcWebHook(args []string) string {
	if len(args) > 2 {
		return args[2]
	}

	return os.Getenv("DISCORD_WEBHOOK")
}
