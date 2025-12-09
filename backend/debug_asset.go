package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	resp, err := http.Get("http://localhost:8080/assets/5")
	if err != nil {
		fmt.Println("Error fetching asset:", err)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading body:", err)
		return
	}

	var asset map[string]interface{}
	if err := json.Unmarshal(body, &asset); err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return
	}

	fmt.Println("Asset Name:", asset["name"])
	fmt.Println("Documents:", asset["documents"])
}
