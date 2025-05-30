package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {

	content, err := readFile("sample.txt")
	if err != nil {
		panic(err)
	}

	processedContent := convertHex(content)
	fmt.Println("Hex process:", processedContent)
	processedContent = convertBin(processedContent)
	fmt.Println("Binprocessed : ", processedContent)
	processedContent = convertUp(processedContent)
	fmt.Println("Upprocessed : ", processedContent)
	processedContent = convertLow(processedContent)
	fmt.Println("Lowprocessed :", processedContent)
	processedContent = convertCap(processedContent)
	fmt.Println("Capprocessed :", processedContent)
	processedContent = fixPunctuationSpacing(processedContent)
	fmt.Println("Punctuprocessed :", processedContent)
	processedContent = fixSingleQuotes(processedContent)
	fmt.Println("singequotes :", processedContent)
	processedContent = fixIndefiniteArticles(processedContent)
	fmt.Println("fix voyel :", processedContent)

	err = saveFile("result.txt", processedContent)
	if err != nil {
		panic(err)
	}
	fmt.Println("All conv done ")
}

func readFile(filename string) (string, error) {

	file, err := os.Open(filename)

	if err != nil {
		return "", err

	}
	defer file.Close()

	fileContent, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(fileContent), nil

}

func saveFile(filename, content string) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return err
	}
	return nil
}

func splitPreservingCommands(content string) []string {
	re := regexp.MustCompile(`\(\w+(?:,\s*\d+)?\)|\S+`)
	return re.FindAllString(content, -1)
}

func fixPunctuationSpacing(content string) string {
	// Step 1: Extract grouped punctuation
	groupedPunct := regexp.MustCompile(`([.!?:;]{2,})`)
	groups := make(map[string]string)
	counter := 0

	content = groupedPunct.ReplaceAllStringFunc(content, func(m string) string {
		token := fmt.Sprintf("<<<PUNCT%d>>>", counter)
		groups[token] = m
		counter++
		return token
	})

	// Step 1.5: Remove space before grouped punctuation
	reGroupPre := regexp.MustCompile(`\s+(<<<PUNCT\d+>>>)`)
	content = reGroupPre.ReplaceAllString(content, "$1")

	// Step 2: Fix spacing before single punctuation
	reBefore := regexp.MustCompile(`\s+([.,!?:;])`)
	content = reBefore.ReplaceAllString(content, "$1")

	// Step 3: Fix spacing after single punctuation
	reAfter := regexp.MustCompile(`([.,!?:;])([^\s.,!?:;])`)
	content = reAfter.ReplaceAllString(content, "$1 $2")

	// Step 4: Restore grouped punctuation
	for token, group := range groups {
		content = strings.ReplaceAll(content, token, group)
	}

	return content
}

func fixSingleQuotes(content string) string {
	// Match content within single quotes including leading/trailing spaces
	re := regexp.MustCompile(`'([^']+)'`)

	return re.ReplaceAllStringFunc(content, func(m string) string {
		// Extract inner text
		matches := re.FindStringSubmatch(m)
		if len(matches) < 2 {
			return m
		}
		inner := strings.TrimSpace(matches[1])
		return "'" + inner + "'"
	})
}

func fixIndefiniteArticles(content string) string {
	re := regexp.MustCompile(`\b([Aa])\s+([a-zA-Z]+)`)
	return re.ReplaceAllStringFunc(content, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		article := parts[1]
		nextWord := parts[2]
		first := strings.ToLower(string(nextWord[0]))

		if strings.ContainsAny(first, "aeiouh") {
			// Preserve case: A -> An, a -> an
			if article == "A" {
				return "An " + nextWord
			}
			return "an " + nextWord
		}
		return match
	})
}

func convertWithCount(content, keyword string, transform func(string) string) string {
	tokens := splitPreservingCommands(content)

	i := 0
	for i < len(tokens) {
		token := tokens[i]

		re := regexp.MustCompile(fmt.Sprintf(`^\(%s(?:,\s*(\d+))?\)$`, keyword))
		matches := re.FindStringSubmatch(token)

		if matches != nil {
			count := 1
			if len(matches) == 2 && matches[1] != "" {
				n, err := strconv.Atoi(matches[1])
				if err == nil && n > 0 {
					count = n
				}
			}

			start := i - count
			if start < 0 {
				start = 0
			}

			for j := start; j < i; j++ {
				tokens[j] = transform(tokens[j])
			}

			// Remove the (keyword) token itself
			tokens = append(tokens[:i], tokens[i+1:]...)
			continue
		}
		i++
	}
	return strings.Join(tokens, " ")
}

func convertHex(content string) string {
	re := regexp.MustCompile(`\b([0-9A-Fa-f]+)\s?\(hex\)`)

	processedContent := re.ReplaceAllStringFunc(content, func(match string) string {
		hexValue := re.FindStringSubmatch(match)[1]

		decimalValue, err := strconv.ParseInt(hexValue, 16, 0)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", decimalValue)
	})
	return processedContent
}

func convertBin(content string) string {
	re := regexp.MustCompile(`\b([01]+)\s?\(bin\)`)

	processedContent := re.ReplaceAllStringFunc(content, func(match string) string {
		binValue := re.FindStringSubmatch(match)[1]

		decimalValue, err := strconv.ParseInt(binValue, 2, 64)
		if err != nil {
			return match
		}
		return fmt.Sprintf("%d", decimalValue)
	})
	return processedContent
}

func convertUp(content string) string {
	return convertWithCount(content, "up", strings.ToUpper)
}

func convertLow(content string) string {
	return convertWithCount(content, "low", strings.ToLower)
}

func convertCap(content string) string {

	capFunc := func(word string) string {
		if len(word) == 0 {
			return word
		}
		if len(word) == 1 {
			return strings.ToUpper(word)
		}
		return strings.ToUpper(word[:1]) + word[1:]
	}
	return convertWithCount(content, "cap", capFunc)
}
