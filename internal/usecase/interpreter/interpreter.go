// Package interpreter turns chat messages into the typed requests the usecases take. It owns every AI parsing call and every rule that reads message text, so usecases never see raw text.
package interpreter

import "math/rand/v2"

type Interpreter struct {
	parser Parser

	pickIndex func(n int) int // random source for quip selection; replaced in tests
}

func New(parser Parser) *Interpreter {
	return &Interpreter{
		parser:    parser,
		pickIndex: rand.IntN,
	}
}
