package ui

import (
	"encoding/json"
	"fmt"
	"os"
)

type OutputMode int

const (
	ModeStyled OutputMode = iota
	ModeJSON
)

func Output(data interface{}, mode OutputMode, styledRenderer func() string) error {
	if mode == ModeJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	}

	fmt.Println(styledRenderer())
	return nil
}
