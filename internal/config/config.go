package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const ConfigFileName = ".cam.json"

type Author struct {
	Code     string `json:"code"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type Config struct {
	Authors []Author `json:"authors"`
}

func Load(gitRoot string) (*Config, error) {
	configPath := filepath.Join(gitRoot, ConfigFileName)
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Authors: []Author{}}, nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func Save(gitRoot string, cfg *Config) error {
	configPath := filepath.Join(gitRoot, ConfigFileName)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(configPath, data, 0644)
}

func (c *Config) AddAuthor(author Author) {
	for i, a := range c.Authors {
		if a.Code == author.Code {
			c.Authors[i] = author
			return
		}
	}
	c.Authors = append(c.Authors, author)
}

func (c *Config) RemoveAuthor(code string) bool {
	for i, a := range c.Authors {
		if a.Code == code {
			c.Authors = append(c.Authors[:i], c.Authors[i+1:]...)
			return true
		}
	}
	return false
}

func (c *Config) GetAuthor(code string) (Author, bool) {
	for _, a := range c.Authors {
		if a.Code == code {
			return a, true
		}
	}
	return Author{}, false
}
