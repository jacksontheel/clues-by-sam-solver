# clues-by-sam-solver

A constraint solver for binary logic puzzles. Given a set of clues about a group of people — each of whom is either **criminal** or **innocent** — it determines which characters are definitively one or the other, and which remain ambiguous.

Built to solve the daily puzzle at [cluesbysam.com](https://cluesbysam.com/), but works for any puzzle of this shape.

## Build

```bash
go build -o solver .
```

## Usage

```bash
# read from a file
./solver puzzle.txt

# read from stdin
echo "thor is criminal." | ./solver
```

Each line of input is a constraint. The solver outputs every character in alphabetical order, labeled `criminal`, `innocent`, or `?` (ambiguous).

---

## DSL Reference

### Facts

```
thor is criminal.
betty is innocent.
```

### Conditional rules

```
if ike is criminal: ellie is criminal or pam is criminal.
if pam is criminal: ike is criminal or vince is criminal.
```

### Boolean expressions

`and` binds tighter than `or`. Use parentheses to group:

```
(derek is criminal and habiba is criminal) or (uma is criminal and zoe is criminal).
zoe is criminal and uma is innocent or megan is criminal.
```

### Counting constraints

```
exactly 2 of (alice, bob, carol) is criminal.
at least 1 of (alice, bob, carol) is criminal.
at most 3 of (alice, bob, carol) is innocent.
```

---

## Example

```
betty is innocent.
thor is criminal.
exactly 4 of (megan, laura, thor, xena, zoe) is criminal.
exactly 2 of (derek, habiba, megan, uma, zoe) is criminal.
if ike is criminal: ellie is criminal or pam is criminal.
exactly 2 of (ike, pam, vince) is innocent.
```

```
$ ./solver puzzle.txt
adam: innocent
betty: innocent
carl: criminal
...
```