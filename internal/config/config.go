package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url,omitempty"`
	CurrentUserName string `json:"current_user_name,omitempty"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string,error){
	dir , err := os.UserHomeDir()

	if err != nil {
		return "", fmt.Errorf("Error getting home dir")
	}

	return dir+"/"+configFileName, nil
}

func writeFile(cfg *Config) error {
	byteVal , err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	fileName , err := getConfigFilePath()
	if err != nil {
		return err
	}
	os.WriteFile(fileName,byteVal,0644)
	return nil
}

func Read() (*Config,error){

	configPath,err := getConfigFilePath()

	if err != nil {
		return &Config{}, fmt.Errorf("%v", err)
	}

	jsonFile , err := os.Open(configPath)

	if err != nil {
		return &Config{},fmt.Errorf("failed to open config file: %w", err)
	}
	
	defer jsonFile.Close()
	
	byteVal , err := io.ReadAll(jsonFile)

	jsonData := Config{}

	json.Unmarshal(byteVal,&jsonData)

	return &jsonData,nil
}

func SetUser(userName string, cfg *Config) error {
	//set the user
	cfg.CurrentUserName = userName
	//write the struct back to json file
	return writeFile(cfg)
}
