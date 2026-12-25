package internal

import (
	"math"
	"strconv"
	"strings"
)

func Judge(problem Problem, results []Results) []string {
	judgements := make([]string, len(problem.Testcases))
	tolerance := math.Pow10(-problem.AllowableError)

	for i, testcase := range problem.Testcases {
		if i >= len(results) {
			judgements[i] = "WA"
			continue
		}

		result := results[i]
		switch {
		case result.StatusCode != 0:
			judgements[i] = "RE"
			continue
		case result.Time > problem.TimeLimit:
			judgements[i] = "TLE"
			continue
		}

		if outputsMatch(testcase.Output, result.Output, problem.AllowableError, tolerance) {
			judgements[i] = "AC"
		} else {
			judgements[i] = "WA"
		}
	}

	return judgements
}

func outputsMatch(expected, actual string, allowableError int, tolerance float64) bool {
	expectedLines := splitOutputLines(expected)
	actualLines := splitOutputLines(actual)
	if len(expectedLines) != len(actualLines) {
		return false
	}

	for i := range expectedLines {
		expectedTokens := strings.Fields(expectedLines[i])
		actualTokens := strings.Fields(actualLines[i])
		if len(expectedTokens) != len(actualTokens) {
			return false
		}
		for j := range expectedTokens {
			if !tokensMatch(expectedTokens[j], actualTokens[j], allowableError, tolerance) {
				return false
			}
		}
	}
	return true
}

func splitOutputLines(output string) []string {
	lines := strings.Split(output, "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func tokensMatch(expected, actual string, allowableError int, tolerance float64) bool {
	expectedNumber, expectedErr := strconv.ParseFloat(expected, 64)
	actualNumber, actualErr := strconv.ParseFloat(actual, 64)
	if expectedErr != nil || actualErr != nil {
		return expected == actual
	}

	if allowableError == 0 {
		return expectedNumber == actualNumber
	}

	absoluteError := math.Abs(expectedNumber - actualNumber)
	if absoluteError <= tolerance {
		return true
	}
	if expectedNumber == 0 {
		return false
	}
	return absoluteError/math.Abs(expectedNumber) <= tolerance
}
