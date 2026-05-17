package main

import (
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

// Program is the top-level rule: zero or more statements.
type Program struct {
	Statements []*Statement `@@*`
}

// Statement is either a conditional rule or an unconditional expression.
type Statement struct {
	Rule *Rule `( @@`
	Expr *Expr `| @@ ) "."?`
}

// Rule is "if <atom> : <expr>".
type Rule struct {
	Condition *Atom `"if" @@ ":"`
	Body      *Expr `@@`
}

// Expr is an OR-expression: one or more AndExprs joined by "or".
// Precedence: AND binds tighter than OR.
type Expr struct {
	Left  *AndExpr   `@@`
	Right []*AndExpr `( "or" @@ )*`
}

// AndExpr is an AND-expression: one or more Primaries joined by "and".
type AndExpr struct {
	Left  *Primary   `@@`
	Right []*Primary `( "and" @@ )*`
}

// Primary is a parenthesized expression, a counting constraint, or an atom.
type Primary struct {
	SubExpr   *Expr      `( "(" @@ ")"`
	CountExpr *CountExpr `| @@`
	Atom      *Atom      `| @@ )`
}

// CountExpr is "at least N / at most N / exactly N of (a, b, c) is criminal|innocent".
// Quantifier captures "least", "most", or "exactly".
type CountExpr struct {
	Quantifier string   `( "at" @( "least" | "most" ) | @"exactly" )`
	Count      int      `@Number`
	Names      []string `"of" "(" @Ident ( "," @Ident )* ")"`
	Status     string   `"is" @( "criminal" | "innocent" )`
}

// Atom is "<name> is criminal|innocent".
type Atom struct {
	Name   string `@Ident`
	Status string `"is" @( "criminal" | "innocent" )`
}

var dslLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Number", Pattern: `[0-9]+`},
	{Name: "Ident", Pattern: `[a-zA-Z][a-zA-Z0-9_]*`},
	{Name: "Punct", Pattern: `[().:,]`},
	{Name: "Whitespace", Pattern: `\s+`},
})

var dslParser = participle.MustBuild[Program](
	participle.Lexer(dslLexer),
	participle.Elide("Whitespace"),
)
