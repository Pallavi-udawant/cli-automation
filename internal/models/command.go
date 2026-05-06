package models

type Command struct {
	Name    string   `yaml:"name"`
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
	Timeout int      `yaml:"timeout"`
}

type Result struct {
	Name    string
	Output  string
	Error   string
	Success bool
}