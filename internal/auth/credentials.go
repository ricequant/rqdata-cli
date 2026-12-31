package auth

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/ricequant/rqdata-cli/internal/configs"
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

func configuredCredentials(base string) credentials {
	// A one-off --base-url must not redirect environment credentials to a different service.
	if current, err := configs.BaseURL(); err == nil && base == current {
		if c := environmentCredentials(); c.source != "" {
			return c
		}
	}
	if u, p, err := loadFromKeyring(base); err == nil && u != "" && p != "" {
		return credentials{u, p, "keyring"}
	}
	if u, p, err := loadFromFile(base); err == nil && u != "" && p != "" {
		return credentials{u, p, "file"}
	}
	return credentials{}
}

func environmentCredentials() credentials {
	for _, key := range []string{"RQDATAC_CONF", "RQDATAC2_CONF"} {
		if u, p, err := parseRqdatacConf(os.Getenv(key)); err == nil {
			return credentials{u, p, key}
		}
	}
	if u, p := os.Getenv("RQDATA_USERNAME"), os.Getenv("RQDATA_PASSWORD"); u != "" && p != "" {
		return credentials{u, p, "RQDATA_USERNAME"}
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

func loadFromKeyring(base string) (string, string, error) {
	service := scopedName(serviceName, base)
	username, err := keyring.Get(service, "username")
	if err != nil {
		return "", "", err
	}
	password, err := keyring.Get(service, username)
	if err != nil {
		return "", "", err
	}
	return username, password, nil
}

func saveToKeyring(base, username, password string) error {
	service := scopedName(serviceName, base)
	if err := keyring.Set(service, "username", username); err != nil {
		return err
	}
	return keyring.Set(service, username, password)
}

func deleteFromKeyring(base string) error {
	service := scopedName(serviceName, base)
	username, err := keyring.Get(service, "username")
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := keyring.Delete(service, username); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return keyring.Delete(service, "username")
}

func loadFromFile(base string) (string, string, error) {
	var creds credentialsFile
	err := readLocal(base, "credentials", &creds)
	return creds.Username, creds.Password, err
}

func promptCredentials(base string) (credentials, error) {
	license, err := promptSecret("license (" + base + ")")
	if err != nil {
		return credentials{}, err
	}
	return credentials{"license", license, "prompt"}, nil
}

func promptSecret(label string) (string, error) {
	input := os.Stdin
	if !term.IsTerminal(int(input.Fd())) {
		tty, err := os.Open("/dev/tty")
		if err != nil {
			return "", fmt.Errorf("无法读取交互式输入: %w", err)
		}
		defer tty.Close()
		input = tty
	}
	fmt.Fprint(os.Stderr, label+": ")
	data, err := term.ReadPassword(int(input.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("读取 %s 失败: %w", label, err)
	}
	value := strings.TrimSpace(string(data))
	if value == "" {
		return "", fmt.Errorf("%s 不能为空", label)
	}
	return value, nil
}
