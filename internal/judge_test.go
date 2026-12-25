package internal

import (
	"reflect"
	"testing"
)

func TestJudge(t *testing.T) {
	tests := []struct {
		name          string
		problem       Problem
		results       []Results
		want          []string
	}{
		{
			name: "accepts matching text with trailing newline and spaces",
			problem: Problem{Testcases: []Testcase{{Output: "hello  world\n"}}},
			results: []Results{{Output: "hello  world\n\n"}},
			want: []string{"AC"},
		},
		{
			name: "ignores trailing whitespace between tokens",
			problem: Problem{Testcases: []Testcase{{Output: "one two   \nthree\t four"}}},
			results: []Results{{Output: "one two\nthree\tfour   "}},
			want: []string{"AC"},
		},
		{
			name: "wrong number of lines",
			problem: Problem{Testcases: []Testcase{{Output: "one\ntwo"}}},
			results: []Results{{Output: "one"}},
			want: []string{"WA"},
		},
		{
			name: "wrong number of tokens",
			problem: Problem{Testcases: []Testcase{{Output: "one two"}}},
			results: []Results{{Output: "one"}},
			want: []string{"WA"},
		},
		{
			name: "wrong string token",
			problem: Problem{Testcases: []Testcase{{Output: "answer"}}},
			results: []Results{{Output: "Answer"}},
			want: []string{"WA"},
		},
		{
			name: "exact numeric comparison when allowable error is zero",
			problem: Problem{AllowableError: 0, Testcases: []Testcase{{Output: "1.0"}}},
			results: []Results{{Output: "1.0000000001"}},
			want: []string{"WA"},
		},
		{
			name: "accepts numeric difference within absolute error",
			problem: Problem{AllowableError: 3, Testcases: []Testcase{{Output: "0"}}},
			results: []Results{{Output: "0.0009"}},
			want: []string{"AC"},
		},
		{
			name: "accepts numeric difference within relative error",
			problem: Problem{AllowableError: 3, Testcases: []Testcase{{Output: "100"}}},
			results: []Results{{Output: "100.09"}},
			want: []string{"AC"},
		},
		{
			name: "rejects numeric difference outside tolerance",
			problem: Problem{AllowableError: 3, Testcases: []Testcase{{Output: "100"}}},
			results: []Results{{Output: "100.2"}},
			want: []string{"WA"},
		},
		{
			name: "returns runtime error for nonzero status",
			problem: Problem{TimeLimit: 1, Testcases: []Testcase{{Output: "ok"}}},
			results: []Results{{StatusCode: 1, Time: 2, Output: "ok"}},
			want: []string{"RE"},
		},
		{
			name: "returns time limit exceeded only above limit",
			problem: Problem{TimeLimit: 1, Testcases: []Testcase{{Output: "ok"}, {Output: "ok"}}},
			results: []Results{{Time: 1, Output: "ok"}, {Time: 1.01, Output: "ok"}},
			want: []string{"AC", "TLE"},
		},
		{
			name: "judges each case independently in input order",
			problem: Problem{Testcases: []Testcase{{Output: "1"}, {Output: "x"}, {Output: "3"}}},
			results: []Results{{Output: "1"}, {Output: "y"}, {Output: "3"}},
			want: []string{"AC", "WA", "AC"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Judge(tt.problem, tt.results); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Judge() = %v, want %v", got, tt.want)
			}
		})
	}
}
