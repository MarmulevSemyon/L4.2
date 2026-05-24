package grep

import (
	"bufio"
	"io"
)

// Line описывает одну строку результата grep.
type Line struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

// SearchGrep ищет строки, подходящие под matcher, и возвращает найденные строки.
func SearchGrep(r io.Reader, match Match, flags Flags, lineOffset int) ([]Line, error) {
	sc := bufio.NewScanner(r)

	before := make([]Line, 0, flags.Before)
	afterLeft := 0

	lastAdded := 0
	lineNumber := 0

	result := make([]Line, 0)

	for sc.Scan() {
		lineNumber++

		realLineNumber := lineOffset + lineNumber

		line := sc.Text()

		isMatch := match(line)
		if isMatch {
			result = flushBefore(result, before, &lastAdded)

			// печатаем текущую строку (если ещё не печатали)
			if realLineNumber > lastAdded {
				result = append(result, Line{
					Number: realLineNumber,
					Text:   line,
				})
				lastAdded = realLineNumber
			}

			afterLeft = flags.After
			continue
		}

		// если нет совпадения, то печатаем контекст after
		if afterLeft > 0 {
			if realLineNumber > lastAdded {
				result = append(result, Line{
					Number: realLineNumber,
					Text:   line,
				})
				lastAdded = realLineNumber
			}
			afterLeft--
			continue
		}

		// иначе копим элик (контекст before)
		if flags.Before > 0 {
			if len(before) == flags.Before {
				copy(before, before[1:])
				before = before[:flags.Before-1]
			}
			before = append(before, Line{Number: realLineNumber, Text: line})
		}
	}

	if err := sc.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func flushBefore(result []Line, before []Line, lastAdded *int) []Line {
	for _, line := range before {
		if line.Number <= *lastAdded {
			continue
		}

		result = append(result, line)
		*lastAdded = line.Number
	}

	return result
}

// CountOfMatch считает количество строк, содержащих паттерн, в файле
// возвращает количество строк и ошибку
func CountOfMatch(match Match, r io.Reader) (int, error) {
	count := 0
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		if match(line) {
			count++
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return count, nil
}
