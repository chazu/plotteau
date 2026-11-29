# Plotteau

Plotteau is a terminal tool that explores plots with the method of Plotto.
Plotto is a book by William Wallace Cook (1928). It holds 1,852 situations,
and each situation suggests the situations that can come before it and after it.

The interface uses [ultraviolet](https://github.com/charmbracelet/ultraviolet).

## Run it

```sh
go run ./cmd/plotteau
```

Or build a binary with `make build`.

| Flag | Effect |
| --- | --- |
| `-seed N` | Make the random choices repeatable. |
| `-gen N` | Print a random plot of N Conflicts and stop. The interface does not start. |
| `-data FILE` | Use a different dataset in place of the embedded Plotto data. |

Press `?` in the tool for the rules and all keys.

## How Plotto works

A **Masterplot** is one sentence with three Clauses.
Any A Clause goes with any B Clause and any C Clause.

- The A Clause is the protagonist ("A Person Swayed by Pretense").
- The B Clause originates and carries on the action ("assuming a fictitious character when embarking upon a certain enterprise").
- The C Clause carries on and terminates the action ("emerges happily from a serious entanglement").

A **Conflict** is one situation: a Purpose that meets an Obstacle.
Each B Clause is the title of a group of Conflicts.

1. Choose a Masterplot.
2. Choose a Conflict from the group of the B Clause. This is the main situation.
3. Add a **lead-up** to put a Conflict before a Conflict. Lead-ups go back toward the A Clause.
4. Add a **carry-on** to put a Conflict after a Conflict. Carry-ons go on toward the C Clause.
5. Stop with a terminal Conflict, which is a Conflict that exemplifies the C Clause.

The simplest plot has three Conflicts: one lead-up, the main Conflict and one carry-on.

The book writes its references in a short notation. Plotteau shows the same notation.

| Notation | Meaning |
| --- | --- |
| `1187; 2f` | A compound suggestion. Use the two Conflicts together, in sequence. |
| `-*` | A broken Conflict has parts. Use the Conflict up to the first star (part 1). |
| `*-**` | Use only the part between the first star and the second star (part 2). |
| `ch A to B` | Change character A to character B. |
| `tr A & B` | Transpose A and B. |
| `add B`, `eliminate X` | Add a character to the situation, or remove something from it. |

The characters are symbols. `A` is the male protagonist and `B` is the female protagonist.
`A-2` is a friend of A, `A-3` is a rival, `F-B` is the father of B, and so on.

The book says that the references are only suggestions.
You can change them, put them in a different sequence, or ignore them.

## What the tool does

The tool has three screens.

1. **Masterplot.** Choose the three Clauses, or press `R` for a random Masterplot.
2. **Conflicts of the B Clause.** Choose the main Conflict.
3. **Plot.** The middle column is the plot. The left column shows the lead-ups of the selected Conflict. The right column shows its carry-ons. Press `enter` on a suggestion to add it to the plot.

On the plot screen you can also do these things.

- Press `1` to `9` to use or drop a part of a broken Conflict.
- Press `c` to change symbols with the notation of the book (`ch A to B`, `tr A & B`).
- Press `e` to find an ending. The search shows the terminal Conflicts of your C Clause. Conflicts with the characters of your plot come first.
- Press `/` to search all Conflicts by words or by id.
- Press `J` and `K` to put the Conflicts in a different sequence, `x` to remove one, and `u` to undo.
- Press `s` to save the plot as a Markdown file.

When you quit, the tool prints the plot to the terminal.

### Two rules that the tool adds

The tool applies the symbol changes of a link when you add the Conflict.
It also carries the changes along the chain.
If Conflict 1461a is in the plot with `ch A to B`, a carry-on of 1461a gets the same change.
The tool makes a carried change a transposition, so that a Conflict with A and B does not become "B loves B".

A change does not correct the pronouns. Read "he" and "she" for the new character.

## The data

The dataset is `data/plotto.json`. The binary embeds it.
JSON was the choice because Go reads it with no dependency, and because the tool can load a second file with `-data`.
Character symbols are in braces in the text: `{A}, poor, is in love with wealthy and aristocratic {B}.`

`make data` builds the file again from two sources.

- [eykd/plottoxml](https://github.com/eykd/plottoxml) (CC0 1.0) gives the characters, the Clauses, the Conflicts and the links.
- The book text of [garykac/plotto](https://github.com/garykac/plotto) gives the B Clause of each Conflict and the terminal Conflicts of each C Clause. The XML does not have these two things.

The terminal Conflicts come from the "Classification by Symbols" at the end of the book.
The importer matched 1,401 of the 1,416 entries. The other 15 have scan errors in the Conflict number.

## Layout

| Path | Contents |
| --- | --- |
| `cmd/plotteau` | The tool. |
| `cmd/plotto-import` | The importer that writes `data/plotto.json`. |
| `internal/plotto` | The data model and the rules: Masterplot, Conflict, link, symbol change, plot. |
| `internal/importer` | The reader for the XML and the book text. |
| `internal/tui` | The interface. It draws on any ultraviolet screen, so the tests use a buffer. |

Run the checks with `make test`.

## Ideas for later

- Correct the pronouns when a change gives a character a different sex.
- Save a plot and load it again.
- Add new Conflicts, Clauses and rules in a second data file that extends the Plotto data.
- Give each character of a plot a name.

## The idea

This is the note that started the project.

> The idea: start by importing https://github.com/eykd/plottoxml and using ultraviolet to create a tui tool for exploring plots according to the rules of plotto - see if you can find instructions for using the book online, including a description of 'the masterplot'.
>
> We can change the xml to json or yaml or whatever you think is best. or keep it as xml. Anyhow once we like the finished product we can start thinking about expanding it with new rules, situations, etc.
