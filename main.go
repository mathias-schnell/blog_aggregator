package main

import (
	"encoding/json"
	"fmt"

	"github.com/mathias-schnell/blog_aggregator/internal/config"
)

func main() {
	conf, err := config.Read()
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}

	conf.SetUser("mathias")

	conf, err = config.Read()
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}

	json_data, err := json.MarshalIndent(conf, "", "    ")

	if err != nil {
		fmt.Println("Error marshaling config:", err)
		return
	}

	fmt.Println(string(json_data))
}
