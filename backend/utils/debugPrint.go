package utils

import (
	"encoding/json"
	"fmt"
	"os"
)

func DebugPrintJSON(v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Println("error marshaling to JSON:", err)
		return
	}
	fmt.Println(string(b))
}

func DebugFileSave(v any, fileName string) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Println("error marshaling to JSON:", err)
		panic(err)
	}

	err = os.WriteFile(fileName, b, 0644)
	if err != nil {
		fmt.Println("error saving to file:", err)
		panic(err)
	}
}
