# Roadmap

Future features and improvements for podcast2markdown.

---

## Shipped

- **Multi offline LLM backend support** -- `ollama`, `llama-cpp`, `lmstudio` all working via OpenAI-compatible `/v1/chat/completions`. Parallel cleaning with `--llm-concurrency`. Language-aware prompt (EN, PT-BR, DE).

---

## Planned

### 1. Larger Model Support for Reliable Instruction Following

Small models (3B) hallucinate, inject commentary, and ignore multi-step instructions. Add tested defaults and docs for 7B+ models (e.g. Llama 3.1 8B, Mistral 7B) where instruction fidelity is sufficient. Validate `REMOVE_BLOCK` sentinel and complex prompt rules against these models.

### 2. Commercial and Sponsorship Block Removal

Two-pronged: (1) keyword pre-filter to drop known sponsor segments before LLM (fast, no model dependency); (2) LLM-based detection via `REMOVE_BLOCK` sentinel, validated against 7B+ models. Covers sponsor reads, promo codes, ad spots, intros/outros.

### 3. Multi Skills and Prompts for Text Cleaning

`--llm-skill` flag to select from a prompt library: punctuation-only, filler removal, formality adjustment, verbosity reduction. Also accept a custom prompt file path.

### 4. MLX and Llamafile Backend Support

Extend `--llm-backend` with `mlx` (blocked until macOS 13.5+) and `llamafile`. Both expose OpenAI-compatible endpoints so integration is minimal once unblocked.

### 5. Claude Skill: Transcript to Prose

Convert raw transcript into flowing readable prose. Restructure spoken-word content into written form while preserving meaning and speaker voice.

### 6. Claude Skill: Transcript to Editorialization

Transform transcript into an opinionated editorial. Extract core argument, structure with thesis, supporting points, and conclusion. Suitable for blog posts or essays.

### 7. Claude Skill: Trim Irrelevant Parts and Fillers

Use Claude to identify and remove non-content segments: sponsorship reads, intros/outros, repeated filler phrases, off-topic tangents.

### 8. Deep Technical Claude Skill for Transcript

Specialized skill for technical content (engineering talks, research podcasts, developer interviews). Preserves terminology, formats code-like references, expands acronyms where unambiguous.
