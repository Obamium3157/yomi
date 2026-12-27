# Domain model

This is a conceptual model, not a finalized SQL schema. Names and storage details may change during implementation.

## Entities

| Entity                | Responsibility                                                                                                   |
|-----------------------|------------------------------------------------------------------------------------------------------------------|
| `Language`            | Internal identity, display name, optional BCP 47 tag, direction, analyzer configuration, and display preferences |
| `Document`            | Title, language, source metadata, and reading state                                                              |
| `DocumentSection`     | Ordered source text within a document                                                                            |
| `Analysis`            | Analyzer identity/version, configuration, relevant resource versions, and processing state for a section         |
| `Token`               | Analysis-specific source range and optional reading, dictionary-form candidates, and grammatical metadata        |
| `Term`                | Personal word, fragment, or expression in one language, with learning state and user-owned information           |
| `TermParent`          | Directed relationship from a child term to a parent term                                                         |
| `Occurrence`          | Source range bound to a term, with automatic/manual provenance                                                   |
| `ParentSuggestion`    | Derived candidate parent information; persistence is optional                                                    |
| `Note`                | Unicode text attached to a term or a contextual source range                                                     |
| `DictionarySource`    | Local dataset, URL template, or API adapter configuration and provenance                                         |
| `DictionaryEntry`     | Source-owned structured lexical data, where available                                                            |
| `TermDictionaryEntry` | Optional association between a personal term and dictionary entries                                              |
| `ReadingProgress`     | Position within a document and section                                                                           |

## Key relationships

```text
Language --< Document --< DocumentSection --< Analysis --< Token
    |                         |
    +--< Term                 +--< Occurrence >-- Term
          |
          +--< TermParent >-- Term
          +--< TermDictionaryEntry >-- DictionaryEntry >-- DictionarySource
```

Sources may support multiple language pairs. The diagram does not require each dictionary to belong to exactly one language.

## Terms are not tokens or dictionary entries

- A token is the analyzer's interpretation of a source range.
- A term is part of the user's vocabulary, even if no dictionary recognizes it.
- A dictionary entry belongs to a particular source and version.
- An occurrence connects a term to one concrete place in a text.

Kagome may produce multiple tokens for `食べなかった`; the user can still save the entire span as one term with `食べる` as a parent.

The model must not enforce uniqueness solely on `(language, written text)`: homographs, readings, and distinct lexical identities may require separate terms. The exact disambiguation and duplicate-detection rules are unresolved.

## Parent relationships

Parents are normal terms, not special dictionary-only records. A term can have zero, one, or multiple parents. A parent relationship can express an inflectional connection or another explicit user-defined relationship; it does not assert that every parent is a linguistic lemma.

Invariants:

- No self-parent relationship or directed cycle.
- No duplicate edge between the same child and parent.
- Parent links stay within one language for the initial design; cross-language associations would be a separate feature.
- Automated candidates cannot silently replace user-confirmed relationships.
- Adding a global parent link is distinct from choosing which term applies to a particular occurrence.

Whether a rejected automatic suggestion needs a persisted dismissal record is an implementation question, but reanalysis must not repeatedly restore a relationship the user explicitly removed.

## Learning state

Exact status values and propagation rules are not finalized. The desired behavior is that ordinary inflected forms can share progress through a parent, while manual exceptions remain possible.

The proposed Lute-like policy is documented in [technical decisions](technical-decisions.md). Do not implement ambiguous multi-parent propagation or vocabulary counting before these rules are settled.

## Source ranges

Represent ranges consistently as half-open intervals `[start, end)` within an identified section text revision. The coordinate unit remains to be selected.

Range validity must be checked against the exact source text. An occurrence must not derive its permanent position from token sequence numbers or browser-generated markup.

Section text is proposed to be immutable in MVP. If editing is introduced later, text revisions and annotation migration need explicit behavior rather than silent offset reuse.

Overlapping occurrences are allowed conceptually. Highlighting, click precedence, and conflict resolution belong to the reader policy and remain open.

## Notes and dictionary data

Term notes express general user knowledge. Context notes refer to a particular text range and can exist without a saved term.

Dictionary definitions are not user notes. Related parents' definitions can be displayed without copying records. Personal terms and notes must survive dictionary removal; dangling source references must be handled explicitly.

## Derived and authoritative data

- Original text and explicit user edits are authoritative.
- Tokens and unconfirmed suggestions are reproducible analysis outputs.
- Confirmed term relationships and manual occurrence bindings are user data, even when initially suggested automatically.
- Automatic annotations may be regenerated, but must not overwrite manual bindings.
