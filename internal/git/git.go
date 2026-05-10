package git

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
)

var ErrGitNotFound = errors.New("git binary not found in PATH")

func findGit() (string, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		return "", ErrGitNotFound
	}
	return path, nil
}

func FindGitRoot() (string, error) {
	gitPath, err := findGit()
	if err != nil {
		return "", err
	}

	cmd := exec.Command(gitPath, "rev-parse", "--show-toplevel")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", errors.New("not a git repository (or any of the parent directories)")
	}

	return strings.TrimSpace(out.String()), nil
}

func GetConfigValue(key string) (string, error) {
	gitPath, err := findGit()
	if err != nil {
		return "", err
	}

	cmdLocal := exec.Command(gitPath, "config", "--local", "--get", key)
	var outLocal bytes.Buffer
	cmdLocal.Stdout = &outLocal
	if err := cmdLocal.Run(); err == nil {
		val := strings.TrimSpace(outLocal.String())
		if val != "" {
			return val, nil
		}
	}

	cmdGlobal := exec.Command(gitPath, "config", "--global", "--get", key)
	var outGlobal bytes.Buffer
	cmdGlobal.Stdout = &outGlobal
	if err := cmdGlobal.Run(); err == nil {
		val := strings.TrimSpace(outGlobal.String())
		if val != "" {
			return val, nil
		}
	}

	return "", nil
}

func SetLocalConfigValue(key, value string) error {
	gitPath, err := findGit()
	if err != nil {
		return err
	}
	cmd := exec.Command(gitPath, "config", "--local", key, value)
	return cmd.Run()
}

func UnsetLocalConfigValue(key string) error {
	gitPath, err := findGit()
	if err != nil {
		return err
	}
	cmd := exec.Command(gitPath, "config", "--local", "--unset", key)
	return cmd.Run()
}

func Commit(args []string) error {
	gitPath, err := findGit()
	if err != nil {
		return err
	}

	cmdArgs := append([]string{"commit"}, args...)
	cmd := exec.Command(gitPath, cmdArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
