package utils

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/joho/godotenv"
)

type SessionCredentials struct {
	Cookie string
	Token  string
}

func GetCookie() error {
	scriptPath := "./scripts/automation_session_handler.py"

	pythonPath := "./venv/bin/python"
	if _, err := os.Stat(pythonPath); os.IsNotExist(err) {
		pythonPath = "python3"
	}

	cmd := exec.Command(pythonPath, scriptPath)
	cmd.Stdout = os.Stdout // let python print to console
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("python script failed: %w", err)
	}

	// reload .env so TOKEN and COOKIE are fresh
	if err := godotenv.Overload(); err != nil {
		return fmt.Errorf("failed to reload .env: %w", err)
	}

	return nil
}
