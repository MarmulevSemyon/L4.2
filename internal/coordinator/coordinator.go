package coordinator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/MarmulevSemyon/distributed-grep/internal/grep"
	"github.com/MarmulevSemyon/distributed-grep/internal/protocol"
)

type peerResult struct {
	peer string
	resp protocol.GrepResponse
	err  error
}

// Run выполняет распределённый поиск по файлу,
// распределяя его части между worker-серверами.
func Run(peers []string, pattern string, fileName string, flags grep.Flags) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}

	chunks := splitLines(string(data), len(peers))

	resultsCh := make(chan peerResult, len(peers))

	for i, peer := range peers {
		req := protocol.GrepRequest{
			Pattern:    pattern,
			Flags:      flags,
			LineOffset: chunks[i].lineOffset,
			Data:       chunks[i].data,
		}

		go func(peer string, req protocol.GrepRequest) {
			resp, err := sendTask(peer, req)
			resultsCh <- peerResult{
				peer: peer,
				resp: resp,
				err:  err,
			}
		}(peer, req)
	}

	quorum := len(peers)/2 + 1
	success := 0
	failed := 0

	var allLines []grep.Line
	totalCount := 0

	for range peers {
		res := <-resultsCh

		if res.err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "peer %s failed: %v\n", res.peer, res.err)
			continue
		}

		if !res.resp.OK {
			failed++
			fmt.Fprintf(os.Stderr, "peer %s error: %s\n", res.peer, res.resp.Error)
			continue
		}
		success++

		if flags.Count {
			totalCount += res.resp.Count
		} else {
			allLines = append(allLines, res.resp.Lines...)
		}
	}

	if success < quorum {
		return fmt.Errorf(
			"quorum not reached: success=%d, failed=%d, quorum=%d",
			success,
			failed,
			quorum,
		)
	}

	if flags.Count {
		fmt.Println(totalCount)
		return nil
	}

	sort.Slice(allLines, func(i, j int) bool {
		return allLines[i].Number < allLines[j].Number
	})

	printLines(allLines, flags.LineNum)

	return nil
}

func sendTask(peer string, req protocol.GrepRequest) (protocol.GrepResponse, error) {
	var resp protocol.GrepResponse

	body, err := json.Marshal(req)
	if err != nil {
		return resp, err
	}

	client := http.Client{
		Timeout: 5 * time.Second,
	}

	url := "http://" + peer + "/grep"

	httpResp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return resp, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(httpResp.Body)
		return resp, fmt.Errorf("bad status: %s, body: %s", httpResp.Status, string(b))
	}

	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return resp, err
	}

	return resp, nil
}

type chunk struct {
	lineOffset int
	data       string
}

func splitLines(data string, parts int) []chunk {
	lines := strings.Split(data, "\n")

	result := make([]chunk, 0, parts)

	chunkSize := (len(lines) + parts - 1) / parts

	for i := 0; i < parts; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if start >= len(lines) {
			result = append(result, chunk{
				lineOffset: len(lines),
				data:       "",
			})
			continue
		}

		if end > len(lines) {
			end = len(lines)
		}

		result = append(result, chunk{
			lineOffset: start,
			data:       strings.Join(lines[start:end], "\n"),
		})
	}

	return result
}

func printLines(lines []grep.Line, withLineNumber bool) {
	for _, line := range lines {
		if withLineNumber {
			fmt.Printf("%d:%s\n", line.Number, line.Text)
		} else {
			fmt.Println(line.Text)
		}
	}
}
