package auth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

type credentialsFile struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type credentials struct {
	username, password, source string
}

func configuredCredentials() credentials {
	for _, key := range []string{"RQDATAC_CONF", "RQDATAC2_CONF"} {
		if u, p, err := parseRqdatacConf(os.Getenv(key)); err == nil {
			return credentials{u, p, key}
		}
	}
	if u, p := os.Getenv("RQDATA_USERNAME"), os.Getenv("RQDATA_PASSWORD"); u != "" && p != "" {
		return credentials{u, p, "RQDATA_USERNAME"}
	}
	if u, p, err := loadFromKeyring(); err == nil && u != "" && p != "" {
		return credentials{u, p, "keyring"}
	}
	if u, p, err := loadFromFile(); err == nil && u != "" && p != "" {
		return credentials{u, p, "file"}
	}
	return credentials{}
}

func parseRqdatacConf(conf string) (string, string, error) {
	if conf == "" {
		return "", "", fmt.Errorf("empty")
	}
	u, err := url.Parse(conf)
	if err != nil || u.User == nil {
		return "", "", fmt.Errorf("invalid")
	}
	username := u.User.Username()
	password, _ := u.User.Password()
	if username == "" || password == "" {
		return "", "", fmt.Errorf("missing credentials")
	}
	return username, password, nil
}

func loadFromKeyring() (string, string, error) {
	username, err := keyring.Get(serviceName, "username")
	if err != nil {
		return "", "", err
	}
	password, err := keyring.Get(serviceName, username)
	if err != nil {
		return "", "", err
	}
	return username, password, nil
}

func saveToKeyring(username, password string) error {
	if err := keyring.Set(serviceName, "username", username); err != nil {
		return err
	}
	return keyring.Set(serviceName, username, password)
}

func deleteFromKeyring() {
	username, err := keyring.Get(serviceName, "username")
	if err == nil {
		keyring.Delete(serviceName, username)
	}
	keyring.Delete(serviceName, "username")
}

func loadFromFile() (string, string, error) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".rqdata", "credentials")

	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}

	var creds credentialsFile
	if err := json.Unmarshal(data, &creds); err != nil {
		return "", "", err
	}

	return creds.Username, creds.Password, nil
}

func saveToFile(username, password string) error {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".rqdata")
	os.MkdirAll(dir, 0700)

	path := filepath.Join(dir, "credentials")
	creds := credentialsFile{Username: username, Password: password}
	data, _ := json.Marshal(creds)
	return os.WriteFile(path, data, 0600)
}

func deleteFromFile() error {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".rqdata", "credentials")
	return os.Remove(path)
}

func promptCredentials() (credentials, error) {
	input := os.Stdin
	if !term.IsTerminal(int(input.Fd())) {
		tty, err := os.Open("/dev/tty")
		if err != nil {
			return credentials{}, fmt.Errorf("无法读取交互式输入: %w", err)
		}
		defer tty.Close()
		input = tty
	}
	fmt.Fprint(os.Stderr, "license: ")
	data, err := term.ReadPassword(int(input.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return credentials{}, fmt.Errorf("读取 license 失败: %w", err)
	}
	license := strings.TrimSpace(string(data))
	if license == "" {
		return credentials{}, fmt.Errorf("license 不能为空")
	}
	return credentials{"license", license, "prompt"}, nil
}
