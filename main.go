package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1720 " + versao)
	case "demo":
		out, _ := json.MarshalIndent(demoResult(), "", "  ")
		fmt.Println(string(out))
	case "score":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: ara1720 score <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in ScoreInput
		if err := json.Unmarshal(data, &in); err != nil {
			fail(err)
		}
		res, err := scoreRecovery(in)
		if err != nil {
			fail(err)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fail(err)
			}
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		port := portaPadrao
		if len(args) > 1 {
			if p, err := strconv.Atoi(args[1]); err == nil {
				port = p
			}
		}
		if err := serve(port); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1720 demo | score <file.json> | grafico | serve | --version")
		os.Exit(2)
	}
}
