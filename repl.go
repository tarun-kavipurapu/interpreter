package main

import (
	"bufio"
	"fmt"
	"io"
)

func StartRepl(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	for {
		fmt.Print(">>>")
		scanned := scanner.Scan()
		if !scanned {
			return
		}
		line := scanner.Text()

		lexer := newlexer(line)

		for token := lexer.NextToken(); token.Type != EOF; token = lexer.NextToken() {
			fmt.Printf("%+v\n", token)
		}
	}
}
