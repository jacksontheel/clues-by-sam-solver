package main

import "sort"

func namesFromExpr(e *Expr, add func(string)) {
	namesFromAndExpr(e.Left, add)
	for _, right := range e.Right {
		namesFromAndExpr(right, add)
	}
}

func namesFromAndExpr(e *AndExpr, add func(string)) {
	namesFromPrimary(e.Left, add)
	for _, right := range e.Right {
		namesFromPrimary(right, add)
	}
}

func namesFromPrimary(p *Primary, add func(string)) {
	if p.SubExpr != nil {
		namesFromExpr(p.SubExpr, add)
		return
	}
	if p.CountExpr != nil {
		for _, name := range p.CountExpr.Names {
			add(name)
		}
		return
	}
	add(p.Atom.Name)
}

func collectNames(prog *Program) []string {
	seen := make(map[string]struct{})
	add := func(name string) { seen[name] = struct{}{} }

	for _, stmt := range prog.Statements {
		if stmt.Rule != nil {
			add(stmt.Rule.Condition.Name)
			namesFromExpr(stmt.Rule.Body, add)
		} else {
			namesFromExpr(stmt.Expr, add)
		}
	}

	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func isValid(asgn Assignment, prog *Program) bool {
	for _, stmt := range prog.Statements {
		if stmt.Rule != nil {
			r := stmt.Rule
			if asgn[r.Condition.Name] != atomStatus(r.Condition) {
				continue // condition false; rule vacuously satisfied
			}
			if !evalExpr(asgn, r.Body) {
				return false
			}
		} else {
			if !evalExpr(asgn, stmt.Expr) {
				return false
			}
		}
	}
	return true
}

func verdicts(names []string, valid []Assignment) map[string]string {
	result := make(map[string]string, len(names))
	for _, name := range names {
		allCriminal := true
		allInnocent := true
		for _, asgn := range valid {
			if asgn[name] != Criminal {
				allCriminal = false
			}
			if asgn[name] != Innocent {
				allInnocent = false
			}
		}
		switch {
		case allCriminal:
			result[name] = "criminal"
		case allInnocent:
			result[name] = "innocent"
		default:
			result[name] = "?"
		}
	}
	return result
}
