# gh-relations

[English](README.md) | [日本語](README.ja.md)

リンクでつながった Issue と pull request を、ターミナルでグラフ形式で表示する [`gh extension`](https://cli.github.com)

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

上記は実際の描画サンプルです。
GitHub 上で Issue/PR の紐づけが可能なものを API で取得し描画しています。
`#2`, `gh-relations-fixtures#8` などは OSC 8 のハイパーリンクとなっているため、対応したターミナルではブラウザで開くことができます (Mac では通常 cmd+click)。Terminal.app は非対応です。

ターミナル上では、Issue/PR の状態が色付きで表示されます。

![ターミナルでの色付きの描画例](screenshot.png)

## インストール

```bash
gh extension install ko-da-k/gh-relations
```

## 使い方

```bash
gh relations [<item>] [flags]
```

`<item>` は起点とする Issue / pull request で、次のいずれかの形で書けます。

| 書き方 | 意味 |
|---|---|
| `14` / `#14` | 現在のリポジトリ、または `--repo` のリポジトリ |
| `ko-da-k/gh-relations#14` | 別のリポジトリ |
| `https://github.com/ko-da-k/gh-relations/issues/14` | URL。`/issues/14` と `/pull/14` は同じものを指す |
| (省略) | 現在のブランチの pull request |

| flag | default | description |
|---|---|---|
| `--repo OWNER/REPO` | current repository | 裸の番号をどのリポジトリで引くか。URL や `OWNER/REPO#N` で指定した場合はそちらが優先される |
| `--depth N` | `4` | 何ホップ先まで展開するか。どの種類のリンクも 1 ホップとして数える |
| `--scope repo\|org\|all` | `org` | 展開してよい範囲。`org` は同じ owner。範囲外の Issue/PR も描かれるが、展開はされない |
| `--max-nodes N` | `50` | グラフの Issue/PR がこの数に達したら打ち切る |
| `--no-color` | off | 状態を色ではなく各行に文字で書く。出力先がターミナルでない場合や `NO_COLOR` が設定されている場合も同様になる |

ツリーは stdout に、それ以外 (制限で展開されなかった件数の注記など) は stderr に出力されるため、パイプやリダイレクトではツリーだけが得られます。

## 凡例

行頭の記号は、その行が親 (すぐ上の行) に対して何であるかを表します。GitHub の Relationships サイドバーは見ている Issue/PR 側から見出しを付けているため、向きが逆になる点に注意してください。ツリーの下には、実際に現れた記号だけの凡例が出力されます。

| | |
|---|---|
| `◯` / `◇` | Issue / pull request |
| 緑・紫・赤・灰 | open・merged・closed・draft または not planned として closed |
| `▸` | closes or closed by (`◇` が `◯` を close する) |
| `▴` / `▾` | parent of / sub of |
| `⊘` / `⊚` | blocks / blocked by |
| `~` | relates to |
| `=` | duplicate (API がどちらが重複元かを返さないことがあるため向きは区別しない) |
| `▪` / `▫` | tracks / tracked in |
| `@` | mentions |
| `↱` | すでに上で描かれている Issue/PR。そのリンクは最初に描かれた方の下にある |
| `+` | `--depth`、`--scope`、`--max-nodes` のいずれかで展開が止まった |

複数のリンクで結ばれた 2 つの Issue/PR は、`▾▫` のように記号を重ねて 1 行で描かれます。

## 制約

本文中に書かれただけの `#14` のような参照は、GitHub が参照された側からしか返しません。そのため、起点の Issue/PR 自身が書いた参照のうち、closing keyword、タスクリストのチェックボックス、Relationships サイドバーのいずれでもないものは、その下に現れません。上の例では `#2` が `#5` と `#7` に言及していますが、`#2` の下には現れず、`#5` と `#7` の下に `@ #2` として現れています。もう 1 ホップ先まで辿ると、別の経路で見つかることがよくあります。
