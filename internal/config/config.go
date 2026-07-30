package config

type Mode int

const (
	Sequential Mode = iota
	Concurrent
)

type Config struct {
	Mode         Mode
	NumReaders   int
	NumWriters   int
	OpsPerThread int
	EnableTUI    bool
	OutputFile   string
	LogFile      string
}

// Default returns a default configuration
func Default() Config {
	return Config{
		Mode:         Concurrent,
		NumReaders:   5,
		NumWriters:   3,
		OpsPerThread: 10000,
		EnableTUI:    true,
	}
}
