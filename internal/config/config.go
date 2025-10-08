package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Db_url            string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

// func SetState(cfg Config) state {
// 	s := state{
// 		config: &cfg,
// 	}
// 	return s
// }

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func getConfigFilePath() string {
	homeDir, err := os.UserHomeDir()
	check(err)

	fileName := fmt.Sprintf("%s/.gatorconfig.json", homeDir)
	return fileName
}

func Read() Config {
	file := getConfigFilePath()
	data, err := os.ReadFile(file)

	check(err)

	cfg := Config{}
	err = json.Unmarshal(data, &cfg)
	check(err)

	return cfg
}

// postgresql://[user[:password]@][host][:port][/dbname][?param1=value1&...]
func (cfg *Config) SetUser(name string) {
	conf := Read()
	var jsConfig []byte
	conf.Current_user_name = name

	fileName := getConfigFilePath()
	jsConfig, err := json.Marshal(conf)
	check(err)

	err = os.WriteFile(fileName, jsConfig, 0666)
	check(err)
}
