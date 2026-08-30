package main

import (
	"fmt"
	"os"

	"github.com/MarmulevSemyon/distributed-grep/internal/coordinator"
	"github.com/MarmulevSemyon/distributed-grep/internal/grep"
	"github.com/MarmulevSemyon/distributed-grep/internal/worker"
)

func main() {
	flags, serviceFlags, args, err := grep.ParseLine(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if serviceFlags.Serve {
		if err := worker.Run(serviceFlags.Addr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		return
	}

	if len(serviceFlags.Peers) == 0 {
		fmt.Fprintln(os.Stderr, "не указан список worker-серверов: используйте --peers")
		os.Exit(1)
	}

	pattern := args[0]
	fileName := args[1]

	if err := coordinator.Run(serviceFlags.Peers, pattern, fileName, flags); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
