package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/MageOf4Names/GoDex/internal"
)

func main() {
	cmd := bufio.NewScanner(os.Stdin)
	loc := config{index: 1, url: "https://pokeapi.co/api/v2/", cache: internal.NewCache(5 * time.Second), dex: make(map[string]Pokemon)}

	for {
		fmt.Print("GoDex > ")
		scan := cmd.Scan()
		if !scan {
			fmt.Printf("Error encountered: %v", cmd.Err().Error())
			return
		}
		input := cleanInput(cmd.Text())
		command, exists := getCommands()[input[0]]
		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}
		if exists {
			err := command.callback(&loc, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Printf("Unknown command: %s\n", input[0])
		}
	}
}
