/*
Copyright 2020 Libu Jacob Varghese

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package jsone

import (
	"log"
	"strconv"
	"strings"

	"bramp.net/antlr4/json"                    // The parser
	"github.com/antlr/antlr4/runtime/Go/antlr" // The antlr library
)

// jsonListener is an event-driven callback for the parser.
type jsonListener struct {
	*json.BaseJSONListener // https://godoc.org/bramp.net/antlr4/json#BaseJSONListener
	jsonObject             O
	jsonArray              *A
	jsonEntryStack         *Stack
}

func (l *jsonListener) EnterJson(ctx *json.JsonContext) {
	l.jsonEntryStack = NewStack()
}

func (l *jsonListener) ExitJson(ctx *json.JsonContext) {
}

func (l *jsonListener) EnterObj(ctx *json.ObjContext) {
	if l.jsonEntryStack.length == 0 {
		l.jsonObject = Object()
		l.jsonEntryStack.Push(l.jsonObject)
	} else {
		l.jsonEntryStack.Push(Object())
	}
}

func (l *jsonListener) ExitObj(ctx *json.ObjContext) {
	// Object can be placed in a pair or on an array itself, so here we handle
	// both the cases
	value := l.jsonEntryStack.Pop()

	// Popping the out the key from the Stack to fill the object
	key := getKeyFromStack(l)
	insertIntoStackTopValue(l, key, value)
}

func (l *jsonListener) EnterPair(ctx *json.PairContext) {
	key := ctx.STRING().GetText()
	l.jsonEntryStack.Push(key[1 : len(key)-1])
}

func (l *jsonListener) ExitPair(ctx *json.PairContext) {
}

func (l *jsonListener) EnterArray(ctx *json.ArrayContext) {
	if l.jsonEntryStack.length == 0 {
		l.jsonArray = Array()
		l.jsonEntryStack.Push(l.jsonArray)
	} else {
		l.jsonEntryStack.Push(Array())
	}
}

func (l *jsonListener) ExitArray(ctx *json.ArrayContext) {
	// Arrays can be in a pair on on another array itself. So here we handle
	// both cases.
	value := l.jsonEntryStack.Pop()

	// Popping the out the key from the Stack to fill the object
	key := getKeyFromStack(l)

	insertIntoStackTopValue(l, key, value)
}

func (l *jsonListener) EnterValue(ctx *json.ValueContext) {
}

func (l *jsonListener) ExitValue(ctx *json.ValueContext) {
	// Popping the out the key from the Stack to fill the object
	key := getKeyFromStack(l)

	if ctx.Array() != nil || ctx.Obj() != nil {
		return
	}

	// Handle only terminal values here
	if nil != ctx.STRING() {
		value := ctx.STRING().GetText()
		value = value[1 : len(value)-1]
		insertIntoStackTopValue(l, key, value)
	} else if nil != ctx.NUMBER() {
		value := ctx.NUMBER().GetText()
		// The lexer has already matched a JSON number. A fraction or
		// exponent requires floating-point conversion, even without a dot.
		if strings.ContainsAny(value, ".eE") {
			numValue, err := strconv.ParseFloat(value, 64)
			if err != nil {
				log.Panicf("Invalid numeric value [%s], parsing failed!", value)
			}
			insertIntoStackTopValue(l, key, numValue)
		} else {
			numValue, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				log.Panicf("Invalid numeric value [%s], parsing failed!", value)
			}
			insertIntoStackTopValue(l, key, numValue)
		}
	} else {
		switch ctx.GetText() {
		case "true":
			{
				insertIntoStackTopValue(l, key, true)
				break
			}
		case "false":
			{
				insertIntoStackTopValue(l, key, false)
				break
			}
		case "null":
			{
				insertIntoStackTopValue(l, key, nil)
				break
			}
		default:
			log.Panic("Invalid json string!")
		}
		return
	}
}

// Get next key from the Stack
func getKeyFromStack(l *jsonListener) string {
	key := ""
	// Popping the out the key from the Stack to fill the object
	switch l.jsonEntryStack.Top().(type) {
	case string:
		last := l.jsonEntryStack.Pop()
		if last == nil {
			log.Panic("No data in Stack!")
		}
		key = last.(string)
	}
	return key
}

// Insert the value in to the next object into the Stack
func insertIntoStackTopValue(l *jsonListener, key string, value interface{}) {
	switch l.jsonEntryStack.Top().(type) {
	case O:
		if key != "" {
			l.jsonEntryStack.Top().(O).Put(key, value)
		} else {
			log.Panic("No key string in Stack to insert the array value!")
		}

	case *A:
		l.jsonEntryStack.Top().(*A).Put(value)

	default:
		// log.Print("Not a proper data type expected here")
	}
}

// ParseJsonObject parse the json object to generate the json map structure
func ParseJsonObject(inData []byte) O {
	// Setup the input
	is := antlr.NewInputStream(string(inData))
	// Create the Lexer
	lexer := json.NewJSONLexer(is)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	// Create the Parser
	p := json.NewJSONParser(stream)
	p.BuildParseTrees = true
	p.AddErrorListener(antlr.NewDiagnosticErrorListener(true))
	// Finally walk the tree
	tree := p.Json()
	listener := jsonListener{}
	antlr.ParseTreeWalkerDefault.Walk(&listener, tree)
	return listener.jsonObject
}

// ParseJsonArray parse an array to generate the json map structure
func ParseJsonArray(inData []byte) *A {
	// Setup the input
	is := antlr.NewInputStream(string(inData))
	// Create the Lexer
	lexer := json.NewJSONLexer(is)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	// Create the Parser
	p := json.NewJSONParser(stream)
	p.BuildParseTrees = true
	p.AddErrorListener(antlr.NewDiagnosticErrorListener(true))
	// Finally walk the tree
	tree := p.Json()
	listener := jsonListener{}
	antlr.ParseTreeWalkerDefault.Walk(&listener, tree)
	return listener.jsonArray
}
