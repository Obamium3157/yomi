# Requirements

Status: agreed product direction, not implemented functionality. Remaining details are tracked in [open questions](open-questions.md).

## Product goal

Provide a personal reading workspace for learning languages through imported texts. Japanese is the first complete language implementation. The core must accommodate additional languages and writing systems without redesigning terms, notes, or source ranges.

## MVP scope

### Application and access

- One user with a login and password; no registration, sharing, roles, or collaboration.
- English interface and English dictionary definitions.
- Desktop Chrome and Firefox; mobile Safari and responsive mobile layouts are deferred.
- Go modular monolith, React frontend, PostgreSQL, and Docker Compose on Linux.
- Private-network deployment with a configurable local hostname; `yomi.home.arpa` is the recommended alias.
- A persistent user identity for vocabulary, settings, reading activity, and lookup statistics.

### Frontend direction

- Match the supplied LingQ reader screenshot visually and Lute v3's term editor functionally, using a shared customized Mantine theme.
- Provide lookup without saving a term, explicit Save/Cancel, and protection for unsaved edits during navigation/closure.
- Follow [frontend design](frontend-design.md) for panel fields, reference exclusions, and anti-template guidance; [reader behavior](reader.md) defines interactions and [statistics](statistics.md) defines preview/editor counting.

### Library and imports

- Import pasted text, UTF-8 `.txt`, and text-based EPUB without DRM.
- Store titles, language, source metadata, ordered sections, reading state, and reading position.
- Provide document Archive/Unarchive and an Archived library filter under the [archiving and deletion policy](domain-model.md#archiving-and-deletion-policy).
- Extract EPUB text in spine order, retaining chapter and paragraph structure rather than reproducing publisher layout.
- Exclude images from the initial text reader. Image-only publications require later OCR support.
- Provide built-in furigana removal during import, before source ranges are assigned.
- Remove explicitly marked readings such as EPUB ruby annotations and recognized TXT markup. Ambiguous parenthetical readings require optional cleanup with a preview.
- Do not allow editing canonical imported section text in MVP. Editing and annotation relocation belong on the roadmap.

### Reading and selection

- Use Kagome for Japanese analysis behind a language-specific adapter.
- Support token clicks and arbitrary contiguous selections inside or across tokens.
- Allow notes on any selected range, including multiple paragraphs, within one section.
- Do not support selections spanning document sections.
- Support selection beyond the viewport by scrolling; avoid discrete page boundaries in MVP.
- Provide horizontal reading and TBRL (`vertical-rl`): characters flow top to bottom and columns advance right to left.
- Preserve canonical punctuation, whitespace, and line breaks after import cleanup.
- Offer font-size settings, section navigation, and saved position independent of layout.
- Provide configurable estimated reading tracking, manual confirmation, corrections, and independent position saving under the [statistics counting policy](statistics.md#automatic-reading-tracking). Reading actions never change term statuses.
- Do not display furigana in MVP. Reading information may still be available in the dictionary panel.

### Terms, parents, and statuses

- Save words, fragments, and multiword expressions with context.
- Allow mistaken personal entries to be removed to Trash and restored under the [personal-term lifecycle policy](domain-model.md#personal-term-trash-and-restoration).
- Suggest parents automatically, but require confirmation before saving permanent relationships.
- Let the user assign, replace, or remove one or more parents and create new parents inline.
- Connect forms such as `食べたい` and `食べなかった` through `食べる`.
- Preserve manual bindings, parent choices, and rejected suggestions across reanalysis.
- Use New, Learning, Known, and Ignored, with one Learning stage and optional Lute-like bidirectional single-parent status synchronization. [Learning state](domain-model.md#learning-state) defines eligibility, independent forms, and all relationship transitions; preview consequences before saving.

### Ambiguous terms

- Resolve lexical identity per occurrence, not globally by surface string, across languages and homographs. Unresolved ambiguity must not inherit Known from a candidate.
- Follow [Contextual disambiguation](domain-model.md#contextual-disambiguation) for automatic/manual binding and [term identity](domain-model.md#terms-are-not-tokens-or-dictionary-entries) for user-controlled sense separation.

### Dictionaries and notes

- Support local structured dictionary lookup; start with an English JMdict-derived resource.
- Let users install one or more dictionaries from downloaded Yomitan v3 ZIP archives.
- Provide recommended dictionary links and installation guidance rather than bundling all resources in the image.
- Initial Yomitan support covers term entries, readings, definitions, and necessary tags, not every extension or presentation feature.
- Architect dictionary sources for local data, external URL templates, and API integrations; all three need not ship in MVP.
- Keep dictionary data separate from personal terms and learning progress.
- Support Markdown notes in any language on terms and arbitrary contextual ranges; sanitize rendering and do not allow arbitrary HTML.

### Statistics and weekly lookup reports

- Provide per-language reading volume/time, vocabulary state/changes, material progress, and qualified translation-display history.
- Provide an on-demand and completed-week **Most looked-up terms** report ranked by actual display count, not inferred memory difficulty; reports never change statuses.
- [Statistics](statistics.md) is authoritative for metric definitions, filters, settings/defaults, event identity, grouping, weekly delivery, persistence, examples, and acceptance scenarios. These details are required MVP behavior, not deferred scope.

### Backup and restore

- Provide manual backup creation and download to the user's device, plus restoration from a backup.
- Include personal data, documents, settings, reading/lookup history, weekly-report state, and required non-reproducible files.
- Make inclusion of large reinstallable dictionary resources optional and record enough metadata to reinstall excluded resources.
- Preserve personal terms and notes when dictionaries are removed or reinstalled.

## Outside MVP

- Displayed furigana; later support per-word overrides and any combination of status categories.
- Mobile layouts and RTL-script-specific support. TBRL is not deferred.
- User-created language profiles; this is a low-priority extension.
- Audio, text/audio synchronization, spaced repetition, and AI explanations.
- AnkiConnect integration: later allow user-selected export in lookup-count priority order with context, configurable deck/template, and duplicate prevention.
- Gamification, competitive rankings, proficiency levels, and reading-speed metrics.
- Web-page, PDF, video, manga archive, and OCR imports.
- Full EPUB layout fidelity and image-based reading.
- Full Yomitan compatibility, arbitrary dictionary formats, and automatic dictionary updates.
- Editing imported canonical text and migrating existing annotations.
- Permanent deletion of documents or personal terms, emptying/auto-purging term Trash, and term archiving; reversible term removal is included under the [data-lifecycle boundary](domain-model.md#archiving-and-deletion-policy).

## Nonfunctional requirements

- Container replacement must not lose personal data; backup restoration must be tested.
- Dictionary or analysis failure must not block reading, notes, or manual term editing.
- Imports, dictionary archives, Markdown, and external links are untrusted input.
- Unicode code-point offsets and browser UTF-16 offsets require explicit conversion; user selections must not split grapheme clusters.
- Do not hard-code whitespace segmentation, a single script, or a single script direction into the domain model.
- Initial performance targets are approximately one second to open an already-prepared section of 50,000 code points and 200 ms for local lookup on an agreed reference machine. These are prototype targets, not measured guarantees.
