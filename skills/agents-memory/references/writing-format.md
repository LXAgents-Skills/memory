# 5. Writing Format: Markdown Syntax for Agent Files

Section 5 of the agents-memory instruction. Read it before writing or editing any `AGENTS.md` or `.agents/**` file.

## Contents

- 5.1 General writing rules
- 5.2 Internal links (wikilinks) between `.agents/` files
- 5.3 Block IDs
- 5.4 Embeds
- 5.5 Callouts
- 5.6 Tags
- 5.7 Comments
- 5.8 Highlights
- 5.9 Diagrams (Mermaid)
- 5.10 Math (LaTeX)
- 5.11 Footnotes
- 5.12 Task lists
- 5.13 Tables

Agent files use standard Markdown (CommonMark and GitHub Flavored Markdown) plus the extended syntax below. Standard Markdown (headings, bold, italic, lists, quotes, code blocks, tables) is used as normal.

## 5.1 General writing rules

- Start the body with one `# H1` heading matching the `name` value, followed by a one- or two-sentence summary.
- Use `##` and `###` for sections. Keep heading text unique within a file so heading links work.
- Write in short, direct, imperative sentences for rules ("Run migrations before seeding.") and short declarative sentences for facts ("The API layer lives in `src/api/`.").
- Put every file path, directory, command, environment variable, function, class, and config key in inline code: `src/api/router.ts`, `npm run test`, `DATABASE_URL`.
- Put every multi-line command or code sample in a fenced code block with a language tag (`bash`, `ts`, `py`, `yaml`, `json`, `text`, and so on).
- Refer to repository source files by their repository-relative path in inline code. Do not use wikilinks for source files. Wikilinks are only for files inside `.agents/`.
- Keep each file focused: aim for under about 300 lines. If a file grows beyond that or gains a second concern, split it.

## 5.2 Internal links (wikilinks) between `.agents/` files

Use wikilinks to link one `.agents/` file to another:

```markdown
[[file-name]]                              Link to another agent file
[[file-name|Display Text]]                 Link with custom display text
[[file-name#Heading]]                      Link to a heading in that file
[[file-name#Heading|Display Text]]         Heading link with display text
[[file-name#^block-id]]                    Link to a specific block (see 5.3)
[[#Heading in same file]]                  Link to a heading in the same file
```

Rules:

- Write the file name **without** the `.md` extension and **without** folders: `[[run-unit-tests]]`, not `[[skills/testing/run-unit-tests.md]]`. This works because file names are unique across `.agents/` (Section 3.5), so a link resolves to the one file at `.agents/**/{file-name}.md`.
- **Links resolve by file name, not by `name` or `aliases`.** A bare `[[Payment Webhook Handling]]` or `[[Webhooks]]` will not resolve. To show a title or alias, write `[[payment-webhooks|Payment Webhook Handling]]`.
- Every wikilink must point to an existing file, heading, or block. No broken links.
- Use standard Markdown links `[text](https://...)` only for external URLs that this repository depends on or documents (for example, an API this code calls). Do not add external links to generic documentation or tutorials.
- **Exception for `AGENTS.md`:** because `AGENTS.md` sits at the repository root and is read by many tools, it uses standard relative Markdown links into `.agents/`, for example `[Testing Strategy](.agents/testing/testing-strategy.md)`. Do not use wikilinks in `AGENTS.md`.
- **Inside tables**, escape the alias pipe so it is not read as a column separator: `[[file-name\|Display Text]]`.

## 5.3 Block IDs

Give a specific paragraph, rule, or list a stable ID so other files can link to exactly that block instead of copying it:

```markdown
All database writes go through the repository layer in `src/data/repos/`. ^db-write-rule
```

For lists, quotes, and tables, put the block ID on its own line directly after the block, separated by a blank line:

```markdown
- Never import from `src/internal/` outside the `core` package.
- Never call the payment provider directly from route handlers.

^boundary-rules
```

Link to it with `[[file-name#^boundary-rules]]`. Block IDs use lowercase letters, numbers, and hyphens only. Use them to support the no-duplication rule: link to the block that owns a rule instead of restating it.

## 5.4 Embeds

Put `!` before a wikilink to embed (transclude) the target inline:

```markdown
![[file-name]]                             Embed a whole agent file
![[file-name#Heading]]                     Embed one section
![[file-name#^block-id]]                   Embed one block or list
![[diagram.png]]                           Embed an image from .agents/assets/
![[diagram.png|600]]                       Embed an image with a width in pixels
![[diagram.png|640x480]]                   Embed an image with width x height
![[spec.pdf#page=3]]                       Embed a specific PDF page
![[spec.pdf#height=400]]                   Embed a PDF with a viewer height
```

External images use standard syntax, optionally with a width:

```markdown
![Architecture overview](https://example.com/image.png)
![Architecture overview|300](https://example.com/image.png)
```

Rules:

- **Prefer plain links over embeds.** An agent reading raw text sees an embed only as a reference, so an embed must never be the only place the reader learns something essential. Use a sentence plus a link, then embed only if showing the content inline really helps.
- Never use embeds to stitch together a file that would otherwise violate SRP.
- Store images and diagram files in `.agents/assets/{folder}/` with unique file names, and always describe in text what the image shows.
- Prefer Mermaid diagrams (5.9) over image files, because they are readable as text and easy to keep in sync.

## 5.5 Callouts

Use callouts for information that must stand out: invariants, warnings, gotchas, and important context.

```markdown
> [!note]
> Basic callout.

> [!warning] Custom Title
> Callout with a custom title.

> [!tip] Title Only

> [!faq]- Collapsed by default
> Foldable callout. `-` starts collapsed, `+` starts expanded.

> [!faq]+ Expanded by default
> Visible but can be collapsed.

> [!question] Outer callout
> > [!note] Inner callout
> > Nested content.
```

Supported callout types:

| Type | Aliases | Use in agent files for |
|------|---------|------------------------|
| `note` | - | Neutral context worth noticing |
| `abstract` | `summary`, `tldr` | A short summary at the top of a long file |
| `info` | - | Supporting facts |
| `todo` | - | A pending action (prefer `.agents/state/open-work.md` for tracking) |
| `tip` | `hint`, `important` | A shortcut or important fact about this repository |
| `success` | `check`, `done` | A verified result or a passing check |
| `question` | `help`, `faq` | An open question that is evidenced in the repository |
| `warning` | `caution`, `attention` | Something that commonly breaks or must not be done |
| `failure` | `fail`, `missing` | A known failing case or missing piece |
| `danger` | `error` | An action that can destroy data or break production |
| `bug` | - | A known bug (also record it in `.agents/state/known-issues.md`) |
| `example` | - | A short example from this repository |
| `quote` | `cite` | A quote from a repository file, such as a code comment or spec |

Rules:

- The callout type must be one of the types or aliases above, written in lowercase.
- A callout's text must make sense as a plain blockquote, because raw-text readers see it that way.
- Use callouts sparingly. If most of a file is in callouts, the emphasis is lost.

## 5.6 Tags

Inline tags can appear in the body. Frontmatter `tags` (Section 4.3) are preferred for classification.

```markdown
#tag                     Inline tag
#area/payments           Nested tag (hierarchy with /)
#tag-with-dashes
#tag_with_underscores
```

Rules:

- Tags can contain letters (any language), numbers, underscores `_`, hyphens `-`, and forward slashes `/` for nesting.
- A tag must contain at least one non-numeric character: `#2026` is invalid, while `#y2026` and `#release-2026` are valid. Do not use a year or a number alone as a tag, which matters for history entries.
- A space ends a tag: `#my tag` is the tag `#my`. Use hyphens instead.
- In frontmatter, write tags without the `#`: `tags: [area/payments]`.

## 5.7 Comments

```markdown
This text is visible %%but this part is hidden when rendered%% to readers.

%%
This whole block is hidden when rendered.
%%
```

Rules: comments are still visible to agents reading raw text, so **never put important instructions, rules, or facts in comments**. Use them only for short maintenance notes to future editors of the file (for example, `%% keep this table sorted by service name %%`).

## 5.8 Highlights

```markdown
==Highlighted text==
```

Use highlights only for the single most critical phrase in a section. The meaning must not depend on the highlight.

## 5.9 Diagrams (Mermaid)

Use Mermaid for architecture, data flow, request lifecycles, state machines, and dependency relationships:

````markdown
```mermaid
graph TD
    A[Client] --> B[API Gateway]
    B --> C{Authenticated?}
    C -->|Yes| D[Service Layer]
    C -->|No| E[401 Response]
```
````

To make a Mermaid node link to an agent file, name the node after the target file and add `class NodeName internal-link;` (for example, `class request-lifecycle internal-link;`).

Rules: every node and edge must correspond to real components, files, or flows in this repository. Add one sentence before or after the diagram summarizing what it shows, so the diagram is not the only explanation.

## 5.10 Math (LaTeX)

Use math only when the repository implements formulas (pricing, scoring, algorithms, physics, finance):

```markdown
Inline: the score is $s = \frac{w_1 a + w_2 b}{w_1 + w_2}$.

Block:
$$
\text{fee} = \max(\text{min\_fee}, \text{amount} \times r)
$$
```

Always name the source file that implements the formula.

## 5.11 Footnotes

Use footnotes to point to the evidence behind a statement:

```markdown
Retries stop after five attempts.[^1]

[^1]: Defined as `MAX_RETRIES` in `src/payments/retry.ts`.

An inline footnote also works.^[See `config/limits.yaml`.]
```

## 5.12 Task lists

Use task lists for open work and follow-ups:

```markdown
- [x] Completed item
- [ ] Pending item
  - [ ] Nested sub-item
```

Open work is tracked only in `.agents/state/open-work.md`. Other files link to it instead of keeping their own task lists, except the "Follow-ups" section of a history entry, which records what remained at that time.

## 5.13 Tables

- Leave a blank line before a table when it follows a paragraph, otherwise it may render as plain text.
- Escape pipes inside cells, including wikilink aliases: `[[file-name\|Text]]`.
- Keep tables narrow. If a cell needs a paragraph, use a list or subsection instead.
