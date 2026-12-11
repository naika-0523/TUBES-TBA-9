package main
type token string

const (
	VAR token = "VAR"
	INT_LIT token = "INT_LIT"
	ASSIGN token = "ASSIGN"
	ARITH_OP token = "ARITH_OP"
	LPAREN token = "LPAREN"
	RPAREN token = "RPAREN"
	SEMI token = "SEMI"
	rejected token = "rejected"
)
type State int
const (
	q0 State = 0
	q1 State = 1
	q2 State = 2
	q3 State = 3
	qDead State = 4
)

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isDigit(r rune) bool { return r >= '0' && r <=  '9' }

func run (input string, delta func(State, rune) State ) State {
	state := q0
	for _, r := range input {
		state = delta(state, r)
	}
	return state
}
func dfaVariable(s string) token {
	end := run(s, func(q State, r rune) State {
		switch {
		case q == q0 && (isLetter(r) || r == '_'):
			return q1
		case q == q1 && (isLetter(r) || isDigit(r) || r == '_'):
			return q1
		}
		return qDead
	})
	if end == q1 {
		return VAR
	}
	return rejected
}

func dfaInteger(s string) token {
	end := run(s, func(q State, r rune) State {
		if (q == q0 || q == q1) && isDigit(r) {
			return q1
		} 
		return qDead
	})
	if end == q1 {
		return INT_LIT
	}
	return rejected
}

func dfaAssignOp(s string) token {
	end := run(s, func(q State, r rune) State {
		if q == q0 && r == '=' {
			return q1
		}
		return qDead
	})
	if end == q1 {
		return ASSIGN
	}
	return rejected
}
func dfaArithOp(s string) token {
	end := run(s, func(q State, r rune) State {
		if q == q0 && (r == '+' || r == '-' || r == '*' || r == '/') {
			return q1
		}
		return qDead
	 })
	 if end == q1 {
		return ARITH_OP
	 }
	 return rejected
}

func dfaDelimiter(s string) token {
	end := run(s, func(q State, r rune) State {
		if q == q0 {
			switch r {
			case '(':
				return q1
			case ')':
				return q2
			case ';':
				return q3
			}
		}
		return qDead
	})
	switch end {
	case q1:
		return LPAREN
	case q2:
		return RPAREN
	case q3:
		return SEMI
	}
	return rejected
}

var dfalist = []func(string) token {
	dfaVariable,
	dfaInteger,
	dfaAssignOp,
	dfaArithOp,
	dfaDelimiter,
}
func classify(s string) token {
	for _, f := range dfalist {
		if t := f(s); t != rejected {
			return t
		}
	}
	return rejected
}

func multidfa(parts []string) ([]token, bool) {
	tokens := make([]token, 0, len(parts))
	for _, s := range parts {
		t := classify(s)
		if t == rejected {
			return nil, false
		}
		tokens = append(tokens, t)
	}
	return tokens, true;
}