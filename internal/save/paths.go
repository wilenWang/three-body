package save

import (
	"os"
	"path/filepath"
)

// BaseDir 返回 ~/.three-body,可通过 THREE_BODY_HOME 覆盖(测试用)
func BaseDir() (string, error) {
	if v := os.Getenv("THREE_BODY_HOME"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".three-body"), nil
}

func SavesDir() (string, error) {
	b, err := BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(b, "saves"), nil
}

func ExportsDir() (string, error) {
	b, err := BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(b, "exports"), nil
}

func LogsDir() (string, error) {
	b, err := BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(b, "logs"), nil
}

func ConfigPath() (string, error) {
	b, err := BaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(b, "config.yaml"), nil
}

// EnsureDir mkdir -p
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0o755)
}
