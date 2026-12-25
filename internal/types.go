package internal

type Testcase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

type Problem struct {
	Name           string     `json:"name"`
	Author         string     `json:"author"`
	AllowableError int        `json:"allowableError"`
	Testcases      []Testcase `json:"testcases"`
	TimeLimit      float32    `json:"timeLimit"`
}

type Results struct {
	Time       float32
	Output     string
	StatusCode int
}
