package main

import (
	"fmt"
	"sync"
)

type Config struct {
	AppName string
	Port    int
}

var (
	configInstance *Config
	once           sync.Once
)

func GetConfig() *Config {
	once.Do(func() {
		configInstance = &Config{
			AppName: "InterviewPrepApp",
			Port:    8080,
		}
	})
	return configInstance
}

func main() {
	c1 := GetConfig()
	c2 := GetConfig()

	fmt.Println(c1 == c2) // true
	fmt.Printf("%+v\n", *c1)
}
