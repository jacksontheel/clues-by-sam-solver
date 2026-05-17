package main

// Status represents whether a character is innocent or criminal.
type Status int

const (
	Innocent Status = iota
	Criminal
)

// Assignment maps character name -> Status.
type Assignment map[string]Status

func atomStatus(a *Atom) Status {
	if a.Status == "criminal" {
		return Criminal
	}
	return Innocent
}

func evalExpr(asgn Assignment, e *Expr) bool {
	if evalAndExpr(asgn, e.Left) {
		return true
	}
	for _, right := range e.Right {
		if evalAndExpr(asgn, right) {
			return true
		}
	}
	return false
}

func evalAndExpr(asgn Assignment, e *AndExpr) bool {
	if !evalPrimary(asgn, e.Left) {
		return false
	}
	for _, right := range e.Right {
		if !evalPrimary(asgn, right) {
			return false
		}
	}
	return true
}

func evalPrimary(asgn Assignment, p *Primary) bool {
	if p.SubExpr != nil {
		return evalExpr(asgn, p.SubExpr)
	}
	if p.CountExpr != nil {
		return evalCountExpr(asgn, p.CountExpr)
	}
	return asgn[p.Atom.Name] == atomStatus(p.Atom)
}

func evalCountExpr(asgn Assignment, e *CountExpr) bool {
	status := Innocent
	if e.Status == "criminal" {
		status = Criminal
	}
	count := 0
	for _, name := range e.Names {
		if asgn[name] == status {
			count++
		}
	}
	switch e.Quantifier {
	case "least":
		return count >= e.Count
	case "most":
		return count <= e.Count
	case "exactly":
		return count == e.Count
	}
	return false
}
