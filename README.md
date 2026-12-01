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
| `-plain` | Show only what the book gives. All additions of plotteau are off. |
| `-model ID` | The Claude model for the assistant. The default is `claude-opus-5-5`. `$PLOTTEAU_MODEL` does the same. |

`plotteau story.json` opens a project file. If the file does not exist, the first save makes it.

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
- Press `s` to save the project, and `w` to write the plot as a Markdown file.

When you quit, the tool prints the plot to the terminal.

## From the book to your story

The book says that you must not use a Conflict literally.
A Conflict is a suggestion for an equivalent from your own experience.
The first version of plotteau did the mechanical part of the method and stopped there.
The keys below are for the second part. All of them are on the plot screen.

### A notebook

| Key | What it does |
| --- | --- |
| `i` | Write your own version of the selected beat. The plot shows your text first and the text of the book below it. |
| `a` | Show questions about the selected beat. `enter` puts your answer in the note of the beat. |
| `C` | The cast. Give a character a name, pronouns and a note: `Mara, she, a customs clerk`. The name takes the place of the symbol. |
| `t` | The setting card. Deal a time, a place, a trade and a rule for the telling, or write your own. |
| `T` | Give the story a title. |
| `f` `[` `]` `B` | Branches. `f` copies the plot to a new branch, `[` and `]` go from branch to branch, `B` lists them. |
| `s` `w` | `s` saves the project file. `w` writes a Markdown file, where your version leads each beat. |

The questions come from the beat itself. Some examples:

- `X` is in the beat: "What exactly is X? Who made it, who wants it, and what would its loss cost?"
- A character comes into the plot at beat 4: "Where was he until now, and why does he arrive at this moment?"
- The text has the word "secret": "Who else knows the secret? What does it cost to keep it one more day?"
- The theme changes: "The plot turns from Misfortune to Simulation. What single event makes the turn?"

The first questions show below the plot, in the Ask panel.

### Ideas

| Key | What it does |
| --- | --- |
| `b` | **Bridge.** Find chains of Conflicts from the selected beat to the next beat, to an ending of the C Clause, or to a Conflict that you choose with `/`. `enter` puts the chain in the plot. |
| `U` | **Unmask.** Find two characters who have the same sex and are never in one beat. One can be the other in disguise: the stranger is the father of B. |
| `v` | **Point of view.** Read the beats of one character, with a question for each part of the plot that the character is not in. `tab` shows the whole plot with the character in the place of the protagonist. `enter` finds a Conflict for a subplot of the character. |
| `L` | **Alike.** Show the Conflicts with words most like those of the selected Conflict. The book does not have to link them. |
| `p` | **Claude.** Ask a language model for ideas. See below. |

### Marks on the plot screen

| Mark | Meaning |
| --- | --- |
| `↩` | A reverse link. The book names the selected Conflict in the list of this Conflict, and not the other way. |
| `⇢2` | The number of steps from this Conflict to an ending of your C Clause. |
| `↷ Revenge` | This suggestion turns the plot to a different theme. |
| `Shape` | The themes of the plot in sequence. A theme is a subgroup of the book, such as Misfortune. |
| `✎` | Your own version of a beat. |

The reverse links come from a fact about the data.
The book often says in the list of X that Y can follow X, and does not say in the list of Y that X can come before Y.
plotteau reads each reference from the two ends.
This raises the number of lead-ups from 5,309 to 9,737, and the number of carry-ons from 5,730 to 9,753.

### The assistant

`p` sends the plot to Claude and gives you five things to ask for:

1. Three concrete versions of the selected beat.
2. The beat in plain words of today, with the names of your cast.
3. Five questions that only this plot can raise.
4. Three ways to get from this beat to the next one.
5. A synopsis of the whole plot.

`enter` puts an answer in your note, and the synopsis goes into the project.

A request sends the Masterplot, the setting, the cast and each beat with your notes to the Claude API.
Nothing goes there before you choose a line of the menu.
The assistant needs credentials: set `ANTHROPIC_API_KEY`, or run `ant auth login`.
If a safety classifier of the API declines a request, the API passes it to a second model. A plot with a crime in it can cause this.

### Options

Each addition is an option. Press `O` to turn one off or on:
names, pronouns, questions, reverse links, distance to an ending, shape, and the assistant.
plotteau keeps the options in `plotteau/options.json` in your configuration directory.
`-plain` turns all of them off for one run.

### The project file

`s` writes a JSON file with all branches, the notes, the cast and the setting.
A Conflict is in the file by its id, so the file is small and you can edit it.
The first save makes `plot-DATE-TIME.json` in the current directory, unless you gave a file name when you started plotteau.

### Two rules that the tool adds

The tool applies the symbol changes of a link when you add the Conflict.
It also carries the changes along the chain.
If Conflict 1461a is in the plot with `ch A to B`, a carry-on of 1461a gets the same change.
The tool makes a carried change a transposition, so that a Conflict with A and B does not become "B loves B".

plotteau corrects the pronouns after a change, and for a cast member with pronouns of their own.
The rules are rules of thumb: "he" refers to the subject of the sentence, and "him" to the other man.
They can be wrong when a Conflict has two characters of one sex. Nouns such as "wife" stay as they are.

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
| `internal/plotto` | The data model and the rules: Masterplot, Conflict, link, symbol change, plot. Also the project, the cast, the questions and the network of Conflicts. |
| `internal/importer` | The reader for the XML and the book text. |
| `internal/tui` | The interface. It draws on any ultraviolet screen, so the tests use a buffer. |
| `internal/llm` | The assistant: the requests and the client for the Claude API. |

Run the checks with `make test`.

## Ideas for later

- Add new Conflicts, Clauses and rules in a second data file that extends the Plotto data.
- Correct nouns such as "wife" and "man" for a character with a different sex.
- Let a note of the writer become a Conflict of its own, with links.
- Show two branches side by side.

## The idea

This is the note that started the project.

> The idea: start by importing https://github.com/eykd/plottoxml and using ultraviolet to create a tui tool for exploring plots according to the rules of plotto - see if you can find instructions for using the book online, including a description of 'the masterplot'.
>
> We can change the xml to json or yaml or whatever you think is best. or keep it as xml. Anyhow once we like the finished product we can start thinking about expanding it with new rules, situations, etc.
