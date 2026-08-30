package worker

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/MarmulevSemyon/distributed-grep/internal/grep"
	"github.com/MarmulevSemyon/distributed-grep/internal/protocol"
)

// Run запускает HTTP-сервер worker на указанном адресе.
func Run(addr string) error {
	http.HandleFunc("/grep", handleGrep)

	log.Printf("worker started on %s\n", addr)
	return http.ListenAndServe(addr, nil)
}

func handleGrep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req protocol.GrepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, protocol.GrepResponse{
			OK:    false,
			Error: err.Error(),
		})
		return
	}

	match, err := grep.BuildMatcher(req.Flags, req.Pattern)
	if err != nil {
		writeJSON(w, protocol.GrepResponse{
			OK:    false,
			Error: err.Error(),
		})
		return
	}

	reader := strings.NewReader(req.Data)

	if req.Flags.Count {
		count, err := grep.CountOfMatch(match, reader)
		if err != nil {
			writeJSON(w, protocol.GrepResponse{
				OK:    false,
				Error: err.Error(),
			})
			return
		}

		writeJSON(w, protocol.GrepResponse{
			OK:    true,
			Count: count,
		})
		return
	}

	lines, err := grep.SearchGrep(reader, match, req.Flags, req.LineOffset)
	if err != nil {
		writeJSON(w, protocol.GrepResponse{
			OK:    false,
			Error: err.Error(),
		})
		return
	}

	writeJSON(w, protocol.GrepResponse{
		OK:    true,
		Lines: lines,
	})
}

func writeJSON(w http.ResponseWriter, resp protocol.GrepResponse) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
