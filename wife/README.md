# Track B — Teaching Plan: Zero Background → Programmer

A session-by-session teaching guide. Each session: concept, analogy, live example,
exercise, stretch challenge.

**For the teacher (Alaa): solutions are included so YOU can guide — she should
build them herself. If she's stuck >10 min, give a hint, not the answer.**

---

## Teaching principles — read before session 1

1. **She types everything.** Never copy-paste. Never let AI write her code. Typing
   slowly is where learning happens.
2. **Never touch her keyboard.** Point at the screen. Ask "what do you think happens
   if...?" instead of telling.
3. **Errors are friends.** When the compiler complains, celebrate: "Great, the
   computer is telling us exactly what's wrong. Read it out loud."
4. **One concept per session.** Resist adding "just one more thing."
5. **End every session with a running program**, even a tiny one.
6. **Recap ritual:** every session starts with her explaining the previous program
   from memory. If she can't, re-do it — that's normal, not failure.
7. **Sessions: 45–60 min, 3–4x/week.** Consistency beats intensity.
8. **Pace is hers, not the plan's.** If session 5 takes three sessions, fine.
   The plan is a map, not a train schedule.

---

## PHASE B1 — Thinking Like a Programmer (Weeks 1–2, NO computer)

### Session 0 — "The dumbest robot in the world" (45 min)

**Concept:** computers do EXACTLY what you say, nothing more.

**Activity — the tea/coffee algorithm game:**
- She writes numbered steps for making tea or coffee, on paper
- You execute them LITERALLY, maliciously-compliant:
  - "Put water in the kettle" → you put the water bottle inside the kettle without opening it
  - She'll laugh, then fix step 1: "OPEN the kettle lid"
- Iterate until the algorithm actually works

**What she just learned (tell her at the end):**
- Programs = precise ordered instructions
- Bugs = gaps between what you meant and what you said
- Debugging = finding those gaps

**Homework (5 min/day):** write the algorithm for: brushing teeth, tying shoes,
making a sandwich. You "execute" one per evening, find one bug together.

### Session 1 — Variables: labeled boxes (45 min, paper)

**Analogy:** a variable is a box with a label. It holds exactly one thing at a time.
Putting something new in the box throws away the old thing.

**Paper exercises — trace the boxes:**
```
Box "name" ← "Sara"
Box "age"  ← 30
Box "age"  ← age + 1
```
Ask: what's in each box now? (She must say it out loud.)

Then the tricky one — this is THE most important beginner hurdle:
```
Box "x" ← 5
Box "y" ← x
Box "x" ← 10
```
Ask: what's in y? (Answer: 5, not 10 — copying vs linking confuses EVERYONE.
Don't rush this. Use physical sticky notes and cups if needed.)

**Exercises:**
1. Trace: `a ← 3`, `b ← a + a`, `a ← b` — final values?
2. Write box-steps to swap the contents of two boxes (needs a third box! —
   let her struggle, this puzzle is a classic for a reason)

### Session 2 — Types and true/false (45 min, paper)

**Analogy:** boxes have shapes. A number-shaped box won't hold text. Trying to add
`"hello" + 5` is like adding apples to minutes — the computer refuses.

**Concepts:**
- Numbers: `5`, `3.14` — you can do math
- Text (strings): `"hello"` — you can join them, not multiply them
- Booleans: only `true` or `false` — the computer's yes/no

**Exercises (paper):**
1. Which box-shape fits: `"Sara"`, `42`, `true`, `"42"` ← trick! quotes make it text
2. Is `5 > 3` true or false? Is `"cat" = "dog"`? Is `10 / 2 = 5`?
3. Real-life booleans: write 5 questions about today that answer only yes/no
   ("is it raining?", "did I drink coffee?")

### Session 3 — Conditions: decisions (45 min, paper)

**Analogy:** "IF it's raining, take umbrella, OTHERWISE wear sunglasses."
Programs constantly make decisions — that's all an `if` is.

**Flowchart exercises on paper:**
1. Draw/write the decision logic for: deciding what to wear by temperature
   - below 10° → coat; 10–20° → jacket; above 20° → t-shirt
2. The nested trap: "if weekend AND not raining → park; if weekend AND raining →
   movies; if weekday → work". Show how combining conditions works.

**Key insight to deliver:** the computer checks conditions IN ORDER, top to bottom,
and takes the FIRST matching branch.

### Session 4 — Loops: repetition (45 min, paper)

**Analogy:** "stir the sauce UNTIL it's thick" vs "do 10 jumping jacks".
Two kinds: repeat-until-condition and repeat-N-times.

**Exercises:**
1. Act it out: she gives YOU loop instructions ("clap 5 times"), you execute
2. Paper: write instructions to sing "99 bottles" without writing 99 verses —
   she'll invent a loop naturally. THAT moment of invention is the lesson.
3. Trace a counting loop with boxes:
```
counter ← 1
repeat while counter ≤ 3:
    say counter
    counter ← counter + 1
```
What gets said? Trace it line by line on paper.

### Session 5 — Functions: named recipes (45 min, paper)

**Analogy:** a recipe card. "Make tea" is one line that secretly means 8 steps.
You write the recipe once, use it many times. Ingredients going in = inputs
(parameters). What you get back = output (return value).

**Exercises:**
1. Take her tea algorithm from session 0 and wrap it as a recipe card named
   `makeTea`. Now the "main" instructions are just: `makeTea()`, `makeTea()`
2. Add inputs: `makeTea(sugar)` — the recipe behaves differently based on input
3. Functions calling functions: `makeBreakfast()` calls `makeTea()` and `makeToast()`

**End of Phase B1 — mini-test (fun, not scary):** she invents a board-game-style
set of instructions for you involving variables, one condition, and one loop.
If she can do this, she's ready for real code.

---

## PHASE B2 — First Real Go Programs (Weeks 3–5)

**Setup before session 6 (Alaa does this, 15 min):**
- Go installed: `brew install go`
- VS Code + Go extension, format-on-save enabled
- One folder `wife/` in this repo
- Teach her exactly two terminal commands: `cd wife` and `go run main.go`
- Everything else stays invisible. She should NEVER fight tooling at this stage.

### Session 6 — Hello, World: every word explained (60 min)

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
}
```

Explain each piece with analogies:
- `package main` — which drawer this file belongs in
- `import "fmt"` — borrowing a toolbox (fmt = format/printing tools)
- `func main()` — the front door: where the program STARTS
- `fmt.Println` — "print a line"
- `{ }` — the body of a thing, like the steps inside a recipe card

**Exercises:**
1. Run it. Celebrate. Seriously — first program is a big deal.
2. Change the message to her name
3. Print three lines: name, city, favorite food
4. **Deliberate errors exercise** (brilliant pedagogy — do this!): you break the
   program in 3 ways one at a time (remove a quote, remove a brace, misspell
   `Println`), she reads each error message out loud and fixes it. This removes
   the fear of red text forever.

### Session 7 — Variables in real code (60 min)

```go
package main

import "fmt"

func main() {
	name := "Sara"
	age := 30
	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(age + 1)
}
```

**Teach:** `:=` creates the box AND puts the first thing in it. Connect every
line back to the paper box exercises from session 1.

**Exercises:**
1. Print "My name is Sara and I am 30 years old" using variables
   (hint: `fmt.Println` accepts multiple things separated by commas)
2. Birth year calculator: given age, print approximate birth year
3. The swap puzzle in real code: swap two variables, print before/after

**Stretch:** what happens with `fmt.Println("age + 1")` vs `fmt.Println(age + 1)`?
Why? (quotes = literal text)

### Session 8 — Input: programs that listen (60 min)

```go
package main

import "fmt"

func main() {
	var name string
	fmt.Print("What is your name? ")
	fmt.Scanln(&name)
	fmt.Println("Hello,", name, "!")
}
```

**The `&` thing:** don't teach pointers! Just say: "`&name` means 'put the answer
in the box called name' — it's a magic spell for now, you'll understand it later."
It's OK to have 2-3 magic spells early on. Too many is a smell, zero is impossible.

**Exercises:**
1. Greeter: ask name, greet personally
2. Age in days: ask age, print `age * 365` days (approximate)
3. Simple adder: ask two numbers, print their sum
4. Mad Libs game (FUN — highly recommended): ask for a noun, a verb, an adjective;
   print a silly sentence using them. Laughing while learning = retention.

### Session 9 — if/else: programs that decide (60 min)

```go
package main

import "fmt"

func main() {
	var age int
	fmt.Print("Your age: ")
	fmt.Scanln(&age)

	if age >= 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a minor")
	}
}
```

Connect to the paper flowcharts from session 3 — same logic, new notation.

**Exercises:**
1. Even or odd: ask a number, print which it is (hint: `n % 2 == 0` means even —
   `%` is "remainder after division", explain with sharing cookies among kids)
2. Quiz game: ask "What is the capital of France?", check the answer, print
   correct/wrong. Stretch: 3 questions + score counter
3. Temperature advisor: input temperature, print clothing advice using her own
   flowchart logic from session 3:
   - below 10 → "wear a coat"
   - 10–20 → "light jacket"
   - above 20 → "t-shirt weather"
   (teaches `else if` chains)

**Common beginner bug to watch for:** `=` vs `==`. When it happens (it will),
explain: `=` puts things in boxes, `==` asks a question.

### Session 10 — Loops in Go: the only loop you'll ever need (60 min)

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
}
```

Go has ONE loop keyword (`for`) that does everything — genuinely beginner-friendly.
Teach the three-part form: `start; keep-going-while; after-each-round`.

**Exercises:**
1. Countdown: print 10, 9, 8 ... 1, then "Go!"
2. Multiplication table: ask a number, print its table up to 10:
   ```
   7 x 1 = 7
   7 x 2 = 14
   ...
   ```
3. Sum 1 to 100 without a formula (let the loop do it)
4. Countdown timer with drama: use `time.Sleep(time.Second)` between numbers
   (you give her the import line — it's a magic spell for now)

### Session 11 — The `while` style loop + PROJECT: Guess the Number (90 min, the big one)

```go
// Go's "while" is just a for with only a condition:
for guess != secret {
	// keep asking
}
```

**Project — Guess the Number** (her first REAL program):
```
The computer picks a number 1–100.
She guesses; program says "too high" / "too low" until correct.
End: "You got it in 7 tries!"
```

**Scaffolding for the teacher:**
```go
package main

import (
	"fmt"
	"math/rand"
)

func main() {
	secret := rand.Intn(100) + 1  // magic spell: random 1–100
	guess := 0
	tries := 0

	fmt.Println("I'm thinking of a number between 1 and 100!")

	for guess != secret {
		fmt.Print("Your guess: ")
		fmt.Scanln(&guess)
		tries = tries + 1  // or tries++ — show both

		if guess < secret {
			fmt.Println("Too low!")
		} else if guess > secret {
			fmt.Println("Too high!")
		}
	}

	fmt.Println("Correct! You got it in", tries, "tries!")
}
```

She now combines EVERYTHING: variables, input, conditions, loops. Play it together.
Then SHE plays against it. Then family members. This is a milestone — celebrate it.

**Stretch challenges (next session or homework):**
1. Limit to 7 guesses — lose message if out of tries
2. Reverse game: SHE thinks of a number, the COMPUTER guesses (she answers h/l/c).
   This one is much harder — hint: binary search, track low/high bounds. Even if
   she can't finish it, attempting it teaches decomposition.

### Session 12 — Functions: her own reusable recipes (60 min)

```go
package main

import "fmt"

func greet(name string) {
	fmt.Println("Hello,", name)
}

func add(a int, b int) int {
	return a + b
}

func main() {
	greet("Sara")
	fmt.Println(add(3, 4))
}
```

**Teach:** inputs in parentheses (ingredients), output type after them (the dish),
`return` = serving the dish. Connect to session 5's recipe cards.

**Exercises:**
1. Write `multiply(a, b int) int` — test it from main
2. Write `isEven(n int) bool` — then use it: print even numbers 1–20 using her own function inside a loop (composition!)
3. Write `maxOfTwo(a, b int) int`, then `maxOfThree` that USES maxOfTwo
   (functions calling functions — the key unlock)
4. Refactor the quiz game from session 9 into functions: `askQuestion(question, answer string) bool`

**End of Phase B2 milestone:** she can write multi-function interactive programs.
Big deal. Small celebration ritual recommended :)

---

## PHASE B3 — Collections & Real Programs (Weeks 6–9)

### Session 13 — Slices: lists of things (60 min)

**Analogy:** an egg carton — numbered slots, same kind of thing in each.

```go
fruits := []string{"apple", "banana", "cherry"}
fmt.Println(fruits[0])  // first — indexes start at ZERO
fruits = append(fruits, "mango")

for _, fruit := range fruits {
	fmt.Println(fruit)
}
```

**The zero-indexing talk:** "The first item is number 0, not 1. Yes it's weird.
Think of it as 'how many steps from the start' — the first item is zero steps away."
She will hit index errors; normalize them.

**Exercises:**
1. Shopping list: start empty, add 5 items with append, print all numbered:
   ```
   1. milk
   2. eggs
   ```
   (she'll need `i+1` — a satisfying little puzzle)
2. Print the list in reverse order
3. Find the longest word in a list of words
4. Ask user for numbers until they type -1, then print the sum and average
   (combines loop + input + slice — challenging, allow extra time)

### Session 14 — Maps: dictionaries (60 min)

**Analogy:** a real dictionary / phone contact list — you look up a word (key),
get a definition (value).

```go
phonebook := map[string]string{}
phonebook["mom"] = "555-1234"
phonebook["pizza"] = "555-9999"

fmt.Println(phonebook["mom"])
```

**Exercises:**
1. Phonebook: add 3 contacts, look one up, print it
2. Check if a name exists before printing:
   ```go
   if number, ok := phonebook["sara"]; ok {
   	fmt.Println(number)
   } else {
   	fmt.Println("not found")
   }
   ```
   (the `, ok` pattern is a magic spell for now — fine)
3. Word counter: given a hardcoded sentence, count how many times each word appears
   using `strings.Fields` and a `map[string]int` — hint heavily, this is a step up
4. Simple translator: 10 English→her-language words; user types English, gets translation

### Session 15 — Structs: making your own types (60 min)

**Analogy:** a form/template. A "Book" isn't just text or a number — it's a thing
with a title AND an author AND pages. Struct = defining your own form.

```go
type Book struct {
	Title  string
	Author string
	Pages  int
}

func main() {
	b := Book{Title: "The Hobbit", Author: "Tolkien", Pages: 310}
	fmt.Println(b.Title, "by", b.Author)
}
```

**Exercises:**
1. Define `Recipe` struct (name, prepTime, servings); create 2 recipes, print them nicely
2. A slice of structs: `[]Book` library — print all titles
3. Find the longest book in the library (comparison logic over structs)
4. Combine with session 14: contact struct (name, phone, email) instead of just
   phone string in the phonebook

### Sessions 16–17 — PROJECT: Contact Manager CLI (2 sessions, 2 hours total)

Her first real multi-feature program:

```
=== My Contacts ===
1. Add contact
2. List all contacts
3. Search by name
4. Quit
Choose:
```

**Architecture guidance (discuss with her BEFORE coding — teach planning!):**
```go
type Contact struct {
	Name  string
	Phone string
	Email string
}

func main() {
	contacts := []Contact{}
	for {
		printMenu()
		var choice int
		fmt.Scanln(&choice)

		if choice == 1 {
			contacts = addContact(contacts)  // returns new slice — teach why!
		} else if choice == 2 {
			listContacts(contacts)
		} else if choice == 3 {
			searchContacts(contacts)
		} else if choice == 4 {
			fmt.Println("Bye!")
			break
		} else {
			fmt.Println("Unknown option")
		}
	}
}
```

She writes `printMenu`, `addContact`, `listContacts`, `searchContacts` herself.
This exercises EVERYTHING: structs, slices, functions, loops, input, conditions.

**Teaching moment in this project:** `contacts = addContact(contacts)` —
why do we assign the result back? Let her discover the bug herself first
(add contact, list — it's missing!), then explain. Bugs discovered > bugs prevented.

### Session 18 — Files: programs that remember (60 min)

**The problem to motivate it:** "your contacts vanish when the program exits.
Real programs save things." 

File I/O in Go is a bit verbose for beginners — simplify with a helper you write
together, or use the simplest possible form:

```go
// Save (you may scaffold this one):
data := "sara,555-1234,sara@mail.com\n"
os.WriteFile("contacts.txt", []byte(data), 0644)

// Load:
content, _ := os.ReadFile("contacts.txt")
lines := strings.Split(string(content), "\n")
```

**Exercise:** extend the Contact Manager — save on quit, load on start.
CSV format, one contact per line, split on commas. This is REAL software
behavior and she built it. Huge milestone.

**It's OK if you help 30–40% on this session** — file handling is genuinely
the least beginner-friendly part of Go. The concepts matter more than the syntax here.

---

## PHASE B4 — Consolidation & Confidence (Weeks 10–12)

### Debugging skills session (60 min — often skipped, DO NOT SKIP)

Teach deliberately:
1. **Read errors bottom-line-first**, out loud
2. **Print debugging:** "when confused, print everything" — insert Println of
   variable values at each step, compare expectations vs reality
3. **The 4 bug families** (name them, she'll meet them forever):
   - Typo bugs (compiler catches — easy)
   - Logic bugs (runs but wrong — print-debug these)
   - Edge bugs (works for 5, breaks for 0 or negative)
   - Assumption bugs (user typed text where number expected)
4. Exercise: give her 3 pre-broken programs (you write them), she fixes them
   using only error messages + print debugging. NO help. This builds the single
   most important skill: independent problem-solving.

### Challenge exercises (spread across remaining sessions, pick by her interest)

**Level 1 (confidence builders):**
- FizzBuzz (the classic: multiples of 3 → "Fizz", 5 → "Buzz", both → "FizzBuzz")
- Palindrome checker ("madam" reads the same backwards) — hint: loop comparing positions, or reverse the string
- Count vowels in a sentence
- Celsius↔Fahrenheit converter with menu

**Level 2 (real thinking):**
- Rock-paper-scissors vs computer (rand + conditions + loop + score tracking)
- ATM simulator: balance starts at 100, menu for deposit/withdraw/check balance,
  refuse overdrafts
- Caesar cipher: shift letters by 3 ("abc" → "def") — hint: strings are made of
  byte numbers, you can add to them
- Number guessing stats: replay guess-the-number 5 times, track best score

**Level 3 (stretch, only if she's flying):**
- Hangman game
- Tic-tac-toe (two players, same keyboard)
- A tiny web server:
  ```go
  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  	fmt.Fprintf(w, "Hello from Sara's server!")
  })
  http.ListenAndServe(":8080", nil)
  ```
  Opening HER OWN SERVER in a browser is pure magic — great closer even if
  you write half of it together.

### Optional structured practice
- https://exercism.org/tracks/go — free, mentored, graduated difficulty.
  Start with "Lasagna", "Cars Assemble" exercises. She does them HERSELF;
  you're the fallback mentor.

---

## Week 12 decision point

Review together what lit her up:
- **Logic puzzles** → continue Go deeper: Exercism medium exercises, small CLI tools
- **Visible/visual results** → introduce HTML/CSS basics, then Go serving real web pages
  (you'll be perfectly positioned to teach this by then — your Phase A3 ends here too)
- **Data interest** → files, parsing, simple data analysis exercises in Go
- **It's not clicking** → totally fine and common. Options: slow down and re-run
  Phase B3 with different projects, try a more visual language temporarily
  (Python with turtle graphics), or take a break. Learning to program is hard for
  everyone; the timeline here is optimistic-realistic, not guaranteed.

---

## Troubleshooting guide for the teacher

| Symptom | Likely cause | Fix |
|---|---|---|
| Copies code without understanding | Exercises too hard / moving too fast | Drop back one level, smaller steps |
| Fear of breaking things | Errors feel like failure | Do more deliberate-error exercises |
| Memorizes syntax, can't write new logic | Not enough paper/conceptual work | Return to B1-style activities for the concept |
| Frustrated, "I'm just not a programmer" | Normal beginner wall — EVERYONE hits it | Show her git log of her own progress; build something fun she chooses |
| Finishes exercises but can't explain them | Typing without thinking | Add the explain-back ritual if you dropped it |

## Final note for Alaa

She doesn't need you to be a perfect teacher. She needs you to be patient,
consistent, and genuinely delighted when she succeeds. The explain-back ritual,
the never-touch-her-keyboard rule, and ending every session with a running
program will carry you further than any curriculum detail in this file.
