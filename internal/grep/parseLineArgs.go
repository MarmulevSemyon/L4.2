package grep

import (
	"fmt"
	"strings"

	"github.com/spf13/pflag"
)

// Flags - структура котрая хранит флаги
type Flags struct {
	After      int  // -A N — после каждой найденной строки дополнительно вывести N строк после неё (контекст).
	Before     int  // -B N — вывести N строк до каждой найденной строки.
	Context    int  // -C N — вывести N строк контекста вокруг найденной строки (включает и до, и после; эквивалентно -A N -B N).
	Count      bool // -c — выводить только то количество строк, что совпадающих с шаблоном (т.е. вместо самих строк — число).
	IgnoreCase bool // -i — игнорировать регистр.
	Invert     bool // -v — инвертировать фильтр: выводить строки, не содержащие шаблон.
	Fixed      bool // -F — воспринимать шаблон как фиксированную строку, а не регулярное выражение (т.е. выполнять точное совпадение подстроки).
	LineNum    bool // -n — выводить номер строки перед каждой найденной строкой.
}

// ServiceFlags хранит флаги распределённого режима.
type ServiceFlags struct {
	Serve bool     // Serve включает режим worker-сервера.
	Addr  string   // Addr задаёт адрес worker-сервера.
	Peers []string // Peers задаёт список worker-серверов для coordinator.
}

// ParseLine парсит массив строк(командной строки), возвращает структуру Flags.
func ParseLine(args []string) (Flags, ServiceFlags, []string, error) {
	var flags Flags

	serviceFlags := ServiceFlags{
		Addr: ":9001",
	}

	fs := pflag.NewFlagSet("grep", pflag.ContinueOnError)

	fs.IntVarP(&(flags.After), "after-context", "A", 0, "после каждой найденной строки дополнительно вывести N строк после неё (контекст)")
	fs.IntVarP(&(flags.Before), "before-context", "B", 0, "вывести N строк до каждой найденной строки.")
	fs.IntVarP(&(flags.Context), "context", "C", 0, "вывести N строк контекста вокруг найденной строки (включает и до, и после).")

	fs.BoolVarP(&(flags.Count), "count", "c", false, "выводить только то количество строк, что совпадающих с шаблоном (т.е. вместо самих строк — число)")
	fs.BoolVarP(&(flags.IgnoreCase), "ignore-case", "i", false, "игнорировать регистр")
	fs.BoolVarP(&(flags.Invert), "invert-match", "v", false, "выводить строки, не содержащие шаблон")
	fs.BoolVarP(&(flags.Fixed), "fixed-strings", "F", false, "выполнять точное совпадение подстроки")
	fs.BoolVarP(&(flags.LineNum), "line-number", "n", false, "выводить номер строки перед каждой найденной строкой.")

	fs.BoolVar(&serviceFlags.Serve, "serve", false, "запустить программу в режиме worker-сервера")
	fs.StringVar(&serviceFlags.Addr, "addr", serviceFlags.Addr, "адрес worker-сервера")
	fs.StringSliceVar(&serviceFlags.Peers, "peers", nil, "список worker-серверов через запятую")

	if err := fs.Parse(args); err != nil {
		return Flags{}, ServiceFlags{}, nil, fmt.Errorf("Ошибка аргументов: %w", err)
	}

	if err := validateFlags(flags); err != nil {
		return Flags{}, ServiceFlags{}, nil, fmt.Errorf("Ошибка аргументов: %w", err)
	}

	if flags.Context > 0 && flags.After == 0 {
		flags.After = flags.Context
	}

	if flags.Context > 0 && flags.Before == 0 {
		flags.Before = flags.Context
	}

	serviceFlags.Peers = normalizePeers(serviceFlags.Peers)
	remainingArgs := fs.Args()

	if !serviceFlags.Serve {
		if err := validateArgs(remainingArgs); err != nil {
			return Flags{}, ServiceFlags{}, nil, fmt.Errorf("ошибка аргументов: %w", err)
		}
	}

	return flags, serviceFlags, remainingArgs, nil
}

func validateFlags(flags Flags) error {
	if flags.After < 0 {
		return fmt.Errorf("%d не может быть количеством строчек", flags.After)
	}
	if flags.Before < 0 {
		return fmt.Errorf("%d не может быть количеством строчек", flags.Before)
	}
	if flags.Context < 0 {
		return fmt.Errorf("%d не может быть количеством строчек", flags.Context)
	}
	return nil
}

func validateArgs(arg []string) error {
	if len(arg) == 0 {
		return fmt.Errorf("не указано регулярное выражение")
	}
	if len(arg) < 2 {
		return fmt.Errorf("не указан файл")
	}

	return nil
}

func normalizePeers(rawPeers []string) []string {
	peers := make([]string, 0, len(rawPeers))

	for _, rawPeer := range rawPeers {
		parts := strings.Split(rawPeer, ",")

		for _, part := range parts {
			peer := strings.TrimSpace(part)
			if peer == "" {
				continue
			}

			if strings.HasPrefix(peer, ":") {
				peer = "localhost" + peer
			}

			peers = append(peers, peer)
		}
	}

	return peers
}
