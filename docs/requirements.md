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

- Follow the user's supplied LingQ reader screenshot: white workspace, compact header, prominent reading text, inline highlights, restrained decoration, and a right-hand dictionary/editor panel.
- Use Mantine with a shared customized theme and reusable application components, not its default appearance or a generic dashboard template.
- Make the term editor functionally close to Lute v3: lexical interpretation, reading, multiple parents with inline creation/navigation, status linking, four statuses, definitions, term/context notes, and explicit Save/Cancel.
- Protect unsaved edits on word changes, parent navigation, and panel closure. Lookup must remain available without saving a personal term.
- A quick definition preview may expand into the full panel without counting a second translation view for the same lookup.
- Do not carry over Premium, coins, streaks, audio controls, AI mascots, numbered learning stages, or Page Mode from the screenshot. Existing MVP scope takes precedence.
- Use anti-template guidance as a review checklist without suppressing functional parent tags, real statuses, or accessible controls. See [frontend design](frontend-design.md) for references and details.

### Library and imports

- Import pasted text, UTF-8 `.txt`, and text-based EPUB without DRM.
- Store titles, language, source metadata, ordered sections, reading state, and reading position.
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
- Estimate read volume from eligible visibility time and sequential progress, with stable source fragments, no credit for skipped ranges, and no duplicate credit on revisits/reloads/layout changes.
- Make tracking conveniently configurable: enable/disable, Conservative/Balanced/Fast presets, per-language reading pace, minimum visible portion, idle timeout, optional credited/pending indicators, and reset. Exact parameters belong under Advanced.
- Keep manual Mark read up to here and Complete section actions available; add only missing coverage. Save position independently and never change term statuses from scrolling or read confirmation.
- Label automatic volume as estimated. Apply setting changes only to future evaluation, without automatically recalculating history.
- Do not display furigana in MVP. Reading information may still be available in the dictionary panel.

### Terms, parents, and statuses

- Save words, fragments, and multiword expressions with context.
- Suggest parents automatically, but require confirmation before saving permanent relationships.
- Let the user assign, replace, or remove one or more parents and create new parents inline.
- Connect forms such as `食べたい` and `食べなかった` through `食べる`.
- Preserve manual bindings, parent choices, and rejected suggestions across reanalysis.
- Use New, Learning, Known, and Ignored. Learning has one stage initially.
- Initially copy Lute's status-link behavior: optional bidirectional synchronization, enabled by default for a single parent and disabled for zero or multiple parents.
- Keep difficult forms independent by disabling their status link; there is no independent status override while a form remains linked.
- Keep the synchronization policy isolated so it can be revised later.
- When enabling a status link, the child takes the parent's status; when disabling/removing the link or adding a second parent, retain the child's current status. Preview status consequences before saving relationship changes.

### Ambiguous terms

- Separate surface text, lexical identity, candidate matches, and the term chosen for one occurrence.
- Permit contextual selection among `変える`, `買える`, and `替える` for surface text `かえる`; `買える` may additionally connect to `買う`.
- Apply the same mechanism to other languages and homographs.
- Distinct senses are not automatically separate personal terms; allow the user to create a separate entry and select definitions when needed.
- An unresolved occurrence displays New with a separate ambiguity indicator, not Known because one candidate is Known.
- Resolving one occurrence does not globally resolve all equal strings. Automatic binding is allowed only when unambiguous and must not override a manual choice.

### Dictionaries and notes

- Support local structured dictionary lookup; start with an English JMdict-derived resource.
- Let users install one or more dictionaries from downloaded Yomitan v3 ZIP archives.
- Provide recommended dictionary links and installation guidance rather than bundling all resources in the image.
- Initial Yomitan support covers term entries, readings, definitions, and necessary tags, not every extension or presentation feature.
- Architect dictionary sources for local data, external URL templates, and API integrations; all three need not ship in MVP.
- Keep dictionary data separate from personal terms and learning progress.
- Support Markdown notes in any language on terms and arbitrary contextual ranges; sanitize rendering and do not allow arbitrary HTML.

### Statistics and weekly lookup reports

- Provide per-language statistics for Today, Last 7 days, Last 30 days, and All time.
- Track reading volume by day and cumulatively, active reading time excluding idle periods, current Learning/Known/Ignored term counts, added terms, transitions into Known, and document/section completion.
- For Japanese, use non-whitespace character count as the primary reading-volume metric; show word counts only as analyzer-dependent estimates. Distinguish rereading activity from unique text coverage.
- Distinguish explicitly requested status changes from family-synchronized changes; avoid presenting synchronized forms as independent learning achievements.
- Record actual user-requested translation displays in MVP, not just clicks, fetches, or dictionary preloads.
- Show a weekly **Most looked-up terms** ranking sorted by translation-display count, not an inferred memory-difficulty score.
- Show count, distinct lookup days, last lookup, current status, and accessible contexts. Include Known terms; hide Ignored terms by default. Do not automatically lower statuses.
- Count concrete lexical terms separately; do not merge homographs, arbitrary parent links, or unresolved lookups. Initial ranking is per term, not per family.
- Offer the previous calendar week's report on the first application visit after that week ends, using the user's timezone. Reports are also available on demand; no email or scheduler is required.
- Separate external dictionary navigation from verified in-app translation displays.
- Persist events idempotently and include activity history and report state in backups.
- Use Monday-through-Sunday weeks and a saved browser-initialized timezone, 20 report rows per page, latest-lookup tie-breaking, and no automatic history expiry. Distinct days counts local lookup dates and does not change ranking.
- Initially pause after five minutes idle and allow active-time accrual from only one active visible tab. Reading pace and visibility thresholds remain prototype-tuned settings, not claimed measures of comprehension.
- See [statistics](statistics.md) for counting rules, examples, and acceptance scenarios.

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

## Nonfunctional requirements

- Container replacement must not lose personal data; backup restoration must be tested.
- Dictionary or analysis failure must not block reading, notes, or manual term editing.
- Imports, dictionary archives, Markdown, and external links are untrusted input.
- Unicode code-point offsets and browser UTF-16 offsets require explicit conversion; user selections must not split grapheme clusters.
- Do not hard-code whitespace segmentation, a single script, or a single script direction into the domain model.
- Initial performance targets are approximately one second to open an already-prepared section of 50,000 code points and 200 ms for local lookup on an agreed reference machine. These are prototype targets, not measured guarantees.
