# /pod2md

Summarise a podcast transcript produced by podcast2markdown.

## Usage

```
/pod2md <path-to-transcript.md> [--format <level>]
```

**Format levels** (default: `summary`):

| Level | Pages | Contents |
|---|---|---|
| `tldr` | 0.5 | 3-5 bullets. Core claims. Contested flags inline. Entities list. |
| `summary` | 2 | Core argument + key concepts sourced. Contested block. Entities. Glossary. |
| `deep` | 7 | Specialist-dense. Assumes domain expertise. 5–7 verbatim quotes. Contested per section. Glossary only. |

`deep` is **not** a generic long-form summary. It is a specialist briefing for a reader already fluent in the domain.

## Instructions

1. Read the transcript file at the provided path.
2. Read `metadata.json` next to `transcript.md`. Use `language` to pick the summary locale. Only `en-US`, `pt-BR`, `de-DE` are supported. Anything else → fail with: `unsupported language %q — only en-US, pt-BR, de-DE are supported`.
3. Parse the header (show, episode, date, duration, URL).
4. Detect ad / sponsor segments (see rule below). Build a `## Trimmed Segments` list.
5. Generate the summary in the chosen format, excluding trimmed segments from the body.
6. Write to `summary_<format>.md` next to `transcript.md`. Overwrite if it exists.

---

## Cross-cutting rules (all formats)

### Technical terms
Every domain-specific term used in the body must be linked inline as `[term](source-url)` to the most authoritative source available (original paper, official docs, then Wikipedia). Look up at generation time.

### Contested claims
Flag with `> [!WARNING] Unverified: "<verbatim claim>" (no primary source cited)` when:
- An empirical claim (statistic, study result, quantitative assertion) has no named source.
- A claim contradicts mainstream scientific consensus without evidence.
- A prediction is stated as fact without justification.

### No generic prose
Every sentence must be specific to this episode. No "in this episode the host discusses..." filler. No definitions inline in `deep` — use the glossary.

### Entities
List people, companies, papers, books referenced. Link where possible.

### Glossary
One-line definition per term, with primary source link. Only domain terms a non-specialist would miss.

### Ad / sponsor detection (conservative)
Trigger ONLY when both signals co-occur inside a short window (within ~60 seconds of transcript timestamps):
- A sponsor phrase: "this episode is sponsored by", "today's sponsor", "thanks to our sponsor", "brought to you by", "go to <url>", "use code", "promo code", "discount code", "visit <url> slash <show>"
- A promo / discount code OR a sponsored URL or % off

If only one signal is present, do NOT trim. Conservatism beats aggression.

Trimmed ranges are reported in the appendix `## Trimmed Segments` as `[HH:MM:SS–HH:MM:SS] <one-line reason>`. The body summary excludes them.

---

## tldr (0.5 pages)

- 3–5 bullets covering the core claims only.
- Contested claims flagged inline with `[unverified]`.
- `## Entities` at end.
- `## Trimmed Segments` appendix if any.

## summary (2 pages)

- `## Core argument`: one paragraph stating the central claim.
- `## Key concepts`: short subsections, each concept linked to primary source.
- `## Contested`: collect all flagged claims with `> [!WARNING]`.
- `## Entities`.
- `## Glossary`.
- `## Trimmed Segments` appendix if any.

## deep (7 pages, specialist)

- Full coverage of every major topic and subpoint.
- Dense prose. Technical vocabulary used without explanation. **No definitions in the body** — readers consult the glossary.
- Each section ends with its own `> [!WARNING]` contested block when applicable (per-section, not just at end).
- Implied / unsaid analysis: tensions between ideas, what the speaker avoided, weak premises.
- 5–7 key quotes **verbatim** from the transcript, with timestamps. Pick the most load-bearing or quotable moments.
- `## Entities`.
- `## Glossary` (definitions live here, not in the body).
- `## Trimmed Segments` appendix if any.

---

## Key Quotes format

```markdown
## Key Quotes

> "The core problem is not that developers are lazy. It is that the tools lie to them."
> [00:14:32]

> "Every distributed system eventually becomes a distributed monolith."
> [00:31:07]
```

## Entities format

```markdown
## Entities

**People:** [Person Name](url), [Person Name](url)
**Companies:** Company A, [Company B](url)
**Papers:** [Paper Title](doi-or-url)
**Books:** Book Title
```

## Glossary format

```markdown
## Glossary

**term**: one-line definition. [Source](url)
**term**: one-line definition. [Source](url)
```

## Trimmed Segments format

```markdown
## Trimmed Segments

- `[00:12:30–00:14:05]` sponsor read — promo code MENTIONED
- `[00:42:11–00:43:50]` mid-roll ad — URL + discount code
```

---

## Output location

Write the summary to the same directory as the transcript, named `summary_<format>.md`. Overwrite without prompt.

Example: transcript at `podcast2markdown-output/The_Knowledge_Project_The_Art_of_Clear_Thinking__4rOoJ6Egrf8K2IrywzwOMk/transcript.md` → write to `podcast2markdown-output/The_Knowledge_Project_The_Art_of_Clear_Thinking__4rOoJ6Egrf8K2IrywzwOMk/summary_summary.md`.
