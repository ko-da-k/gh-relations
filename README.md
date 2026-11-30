# gh-relations

[English](README.md) | [日本語](README.ja.md)

A [`gh extension`](https://cli.github.com) that draws linked Issues and pull requests as a graph in
the terminal

## Example

```console
$ gh relations https://github.com/ko-da-k/gh-relations/pull/2
◇ #2  【for Test】closes #3, mentions #5 and #7
├▸ ◯ #3  【for Test】closed by #2, sub of #4, blocked by #7
│  ├▴ ◯ #4  【for Test】has 3 sub-issues: #3, #5, fixtures#8
│  │  ├▾ ◯ #5  【for Test】sub of #4, closed by #9
│  │  │  ├▸ ◇ #9  【for Test】closes #5  +
│  │  │  └@ ◇ #2  【for Test】closes #3, mentions #5 and #7  ↱
│  │  ├▾ ◯ gh-relations-fixtures#8  【for Test】sub of gh-relations#4
│  │  └@ ◇ #8  【for Test】duplicate of #11 by comment, mentions #4
│  │     └= ◯ #11  【for Test】#8 is marked a duplicate of this by comment  +
│  ├⊘ ◯ #7  【for Test】blocks #3, blocked by fixtures#7, closed by fixtures#9
│  │  ├▸ ◇ gh-relations-fixtures#9  【for Test】closes gh-relations#7
│  │  ├⊘ ◯ gh-relations-fixtures#7  【for Test】blocks gh-relations#7, mentions gh-relations#2  ↱
│  │  └@ ◇ #2  【for Test】closes #3, mentions #5 and #7  ↱
│  └@ ◯ #6  【for Test】tracked in #10, fixtures#10 and fixtures#11, mentions #3
│     ├▪ ◯ #10  【for Test】tracks #6, relates to fixtures#11
│     │  └~ ◯ gh-relations-fixtures#11  【for Test】tracks gh-relations#6, relates to gh-relations#10  ↱
│     ├▪ ◯ gh-relations-fixtures#10  【for Test】tracks gh-relations#6
│     └▪ ◯ gh-relations-fixtures#11  【for Test】tracks gh-relations#6, relates to gh-relations#10
└@ ◯ gh-relations-fixtures#7  【for Test】blocks gh-relations#7, mentions gh-relations#2

kind   ◯ issue  ◇ pull request
state  open  merged  closed  draft  not planned
link   what this line is to its parent above:
       ▸ closes/closed by  ▴ parent of  ▾ sub of  ⊘ blocks  ~ relates to  = duplicate  ▪ tracks  @ mentions
mark   + not expanded  ↱ drawn above
```

The tree above is real output. The links GitHub supports, whether Issue to Issue, pull request to
pull request, or between the two, are fetched through its API and drawn. References such as `#2`
and `gh-relations-fixtures#8` are OSC 8 hyperlinks, so in a terminal that supports them you can open
them in a browser, usually with cmd+click on a Mac. Terminal.app ignores them.

In a terminal, the state of each Issue and pull request is shown in colour:

![gh relations output in a terminal, in colour](screenshot.png)

## Install

```bash
gh extension install ko-da-k/gh-relations
```

## Usage

```bash
gh relations [<item>] [flags]
```

`<item>` is the Issue or pull request to start from, written in any of these ways:

| form | meaning |
|---|---|
| `14` / `#14` | in the current repository, or in `--repo` |
| `ko-da-k/gh-relations#14` | in another repository |
| `https://github.com/ko-da-k/gh-relations/issues/14` | by URL. `/issues/14` and `/pull/14` name the same item |
| (none) | the pull request of the current branch |

| flag | default | description |
|---|---|---|
| `--repo OWNER/REPO` | current repository | where a bare number is looked up. A URL or `OWNER/REPO#N` wins over it |
| `--depth N` | `4` | how many hops out to expand. Every link kind counts as one hop |
| `--scope repo\|org\|all` | `org` | where expansion may happen. `org` means the same owner. An item outside the scope is still drawn, just not expanded |
| `--max-nodes N` | `50` | stop once this many items are in the graph |
| `--no-color` | off | write the state as a word on every line instead of as a colour. This also happens when the output is not a terminal or `NO_COLOR` is set |

The tree goes to stdout and everything else, such as the note on how many items a limit stopped, to
stderr, so a pipe or a redirect gets the tree on its own.

## Legend

The glyph in front of a line says what that line is to its parent, the line above it. This is the
opposite way round from GitHub's Relationships sidebar, where the headings say what the item being
viewed is. Under the tree, a legend of just the glyphs that appeared is printed.

| | |
|---|---|
| `◯` / `◇` | Issue / pull request |
| green / purple / red / grey | open / merged / closed / draft or closed as not planned |
| `▸` | closes or closed by (the `◇` closes the `◯`) |
| `▴` / `▾` | parent of / sub of |
| `⊘` / `⊚` | blocks / blocked by |
| `~` | relates to |
| `=` | duplicate, either way; the API does not always say which is the copy |
| `▪` / `▫` | tracks / tracked in |
| `@` | mentions |
| `↱` | already drawn higher up; its own links are under that first copy |
| `+` | not expanded, stopped by `--depth`, `--scope` or `--max-nodes` |

Two items joined by several links at once share one line with the glyphs stacked, such as `▾▫`.

## Limitations

GitHub reports a bare `#14` written in prose only from the side that was referred to. A reference the
starting item itself wrote, with no closing keyword, no task-list checkbox and no entry in the
Relationships sidebar, therefore does not appear under it. In the example above, `#2` mentions `#5`
and `#7`, so nothing is drawn under `#2` for those mentions; they appear instead as `@ #2` under `#5`
and `#7`. Walking one more hop usually finds such a reference by another route.
