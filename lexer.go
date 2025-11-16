package main

type lexer struct {
	input         string //string that we will be reading
	position      int    //current position
	nextPostition int    //next position
	ch            byte   //character that we are reading
}

func newlexer(input string) *lexer {
	lexerObj := &lexer{
		input:         input,
		nextPostition: 0,
	}
	lexerObj.readChar()
	return lexerObj
}

func (l *lexer) readChar() {
	if l.nextPostition >= len(l.input) {
		l.ch = 0 //NULL position
	} else {
		l.ch = l.input[l.nextPostition]
	}
	l.position = l.nextPostition
	l.nextPostition++
}
func (l *lexer) peekChar() byte { //peek without advancing
	if l.nextPostition >= len(l.input) {
		l.ch = 0 //NULL position
	}
	return l.input[l.nextPostition]
}

func (l *lexer) NextToken() *Token {
	var token *Token

	l.skipWhitespace()

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			token = newToken(EQ, string("=="))
		} else {
			token = newToken(ASSIGN, string(l.ch))
		}
	case '+':
		token = newToken(PLUS, string(l.ch))
	case '-':
		token = newToken(MINUS, string(l.ch))
	case '/':
		token = newToken(SLASH, string(l.ch))
	case '*':
		token = newToken(ASTERISK, string(l.ch))
	case '<':
		token = newToken(LT, string(l.ch))
	case '>':
		token = newToken(GT, string(l.ch))
	case '(':
		token = newToken(LPAREN, string(l.ch))
	case ')':
		token = newToken(RPAREN, string(l.ch))
	case '{':
		token = newToken(LBRACE, string(l.ch))
	case '}':
		token = newToken(RBRACE, string(l.ch))
	case ',':
		token = newToken(COMMA, string(l.ch))
	case ';':
		token = newToken(SEMICOLON, string(l.ch))
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			token = newToken(NOT_EQ, string("!="))
		} else {
			token = newToken(BANG, string(l.ch))
		}

	case 0:
		token = newToken(EOF, "")
		token.Type = EOF
	default:
		token = &Token{}
		if isLetter(l.ch) {
			token.Literal = l.readIdentifier()
			token.Type = LookupIdent(token.Literal)
			return token
		} else if isDigit(l.ch) {
			token.Literal = l.readNumber()
			token.Type = INT
			return token
		} else {
			token = newToken(ILLEGAL, string(l.ch))
		}
	}
	l.readChar()
	return token
}
func (l *lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}
func (l *lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
func isLetter(c byte) bool {

	return (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_')
}

func (l *lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}
