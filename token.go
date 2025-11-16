package main

type TokenType string
type Token struct {
	Type    TokenType
	Literal string
}

func newToken(ttype TokenType, literal string) *Token {
	return &Token{
		Type:    ttype,
		Literal: literal,
	}
}
