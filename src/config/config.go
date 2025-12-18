package config

import (
  "os"
  "besbmailserver/types"
  "gopkg.in/yaml.v3"
)

func LoadConfig(configFile string) (*types.Config, error) {
  data, err := os.ReadFile(configFile)
  if err != nil {
    return nil, err
  }

  var cfg types.Config
  if err := yaml.Unmarshal(data, &cfg); err != nil {
    return nil, err
  }

  return &cfg, nil
}