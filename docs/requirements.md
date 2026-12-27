# Requirements

## Product goal

Provide a personal reading workspace for learning languages through imported texts. The first complete language implementation is Japanese, but the product must accommodate other languages and writing systems over time.

## Confirmed requirements

### Application

- One user; no public registration or multi-user collaboration.
- English interface and English dictionary definitions.
- User notes in any language, preserving Unicode text.
- Go monolith, React frontend, and Docker deployment.
- Multiple languages supported by the core model; Japanese is the MVP focus.

### Reading and selection

- Use Kagome for Japanese tokenization and morphological metadata.
- Allow clicking an automatically identified token or word occurrence.
- Allow selecting arbitrary contiguous text spans regardless of token boundaries.
- Support selections within a token and selections across multiple tokens.
- Preserve original punctuation, whitespace, and line breaks.
- Store a selected term's context and its exact source range.

### Terms and parents

- Save words, word fragments, and multiword expressions as personal terms.
- Connect inflected forms through a parent such as the dictionary form: `食べたい` and `食べなかった` can both have `食べる` as parent.
- Attempt automatic parent identification; do not make manual workflows depend on its success.
- Let the user assign, replace, or remove one or more parents.
- Allow creation of a parent that is not already in the personal vocabulary.
- Preserve explicit manual decisions across reanalysis.
- Distinguish a global term relationship from a context-specific occurrence binding.

### Language extensibility

- Do not assume whitespace separates words.
- Do not assume a language uses only one script or that a script identifies a language.
- Keep tokenization, dictionary lookup, readings, and parent suggestions as separate capabilities.
- Support manual workflows when specialized language processing is unavailable.
- Prepare for user-added dictionary sources and datasets without implementing every format in MVP.

## Proposed MVP functionality

The following details were suggested during planning and still need final review:

- Import by pasted text and UTF-8 `.txt` upload.
- A library with titles, language, source metadata, and reading state.
- Sections for long texts and saved reading position.
- Vocabulary statuses: new, learning, known, and ignored.
- Term-list filtering and basic per-language progress summaries.
- Font-size settings and optional Japanese reading display.
- Local Japanese-to-English lookup using JMdict.
- Linked family statuses following the rules in [technical decisions](technical-decisions.md).

These proposals define the working roadmap but are not implemented features.

## Explicitly outside MVP

- Audio playback, transcription, or text/audio synchronization.
- Spaced-repetition cards.
- AI-generated explanations or translations.
- Web-page, EPUB, PDF, and video imports.
- User-facing arbitrary-language creation and general dictionary-file import tools.
- Vertical text layout and specialized historical writing modes.
- Public accounts, sharing, and collaboration.

Deferring specialized layouts does not remove the requirement for a Unicode-safe, language-aware core.

## Nonfunctional requirements

- Containers must not be the only copy of personal data.
- Dictionary failures must not prevent reading or manual vocabulary editing.
- Reanalysis must preserve manual annotations and parent choices.
- Imported text and dictionary content must be treated as untrusted input.
- Additional languages must not require changing the basic term/parent/occurrence model.
- Deployment access protection and backup restoration must be verified before regular use.

Performance targets, device/browser support, and exact recovery objectives remain [open questions](open-questions.md).
