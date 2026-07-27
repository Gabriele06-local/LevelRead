package cefrcheck

import (
	"strings"
	"unicode"
)

type Result struct {
	Passed     bool
	AvgWordsPerSentence float64
	Issues     []string
}

var subordinators = map[string]bool{
	"although": true, "though": true, "whereas": true,
	"while": true, "because": true, "since": true,
	"unless": true, "until": true, "which": true,
	"who": true, "whom": true, "whose": true,
	"that": true, "when": true, "where": true,
	"however": true, "therefore": true, "moreover": true,
	"furthermore": true, "nevertheless": true,
}

func Validate(text string, level string) Result {
	var result Result

	sentences := splitSentences(text)
	if len(sentences) == 0 {
		result.Passed = true
		return result
	}

	totalWords := 0
	for _, s := range sentences {
		words := countWords(s)
		totalWords += words
	}
	result.AvgWordsPerSentence = float64(totalWords) / float64(len(sentences))

	sentenceLevels := map[string]float64{
		"A1-A2": 12,
		"B1":    15,
		"B1-B2": 18,
		"C1":    25,
		"C1-C2": 30,
		"C2":    35,
	}

	maxWords, ok := sentenceLevels[level]
	if !ok {
		maxWords = 18
	}

	if result.AvgWordsPerSentence > maxWords {
		result.Issues = append(result.Issues,
			"average sentence too long")
	}

	if level == "A1-A2" || level == "B1" {
		subCount := countSubordinators(text)
		if subCount > 2 {
			result.Issues = append(result.Issues,
				"too many subordinators for level")
		}
	}

	if len(result.Issues) > 0 {
		result.Passed = false
	} else {
		result.Passed = true
	}

	return result
}

func splitSentences(text string) []string {
	var sentences []string
	var current strings.Builder
	for _, r := range text {
		current.WriteRune(r)
		if r == '.' || r == '!' || r == '?' {
			s := strings.TrimSpace(current.String())
			if s != "" {
				sentences = append(sentences, s)
			}
			current.Reset()
		}
	}
	if current.Len() > 0 {
		s := strings.TrimSpace(current.String())
		if s != "" {
			sentences = append(sentences, s)
		}
	}
	return sentences
}

func countWords(s string) int {
	count := 0
	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || r == '\'' {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

func countSubordinators(text string) int {
	lower := strings.ToLower(text)
	words := strings.Fields(lower)
	count := 0
	for _, w := range words {
		w = strings.Trim(w, ".,!?;:\"'()[]")
		if subordinators[w] {
			count++
		}
	}
	return count
}
