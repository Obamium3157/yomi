# Open questions

Items here are unresolved. Suggested defaults are proposals, not accepted requirements.

## Resolve before core persistence and API implementation

| Question                           | Proposed starting point                                                                                                |
|------------------------------------|------------------------------------------------------------------------------------------------------------------------|
| Which database and access tools?   | PostgreSQL, `pgx`, `sqlc`, and SQL migrations                                                                          |
| Which Go toolchain?                | Verify the Go 1.27 declaration in `go.mod` against the available toolchain and choose the supported minimum explicitly |
| Which dictionary dataset?          | Local JMdict with English definitions, after license and attribution review                                            |
| Which learning statuses?           | New, learning, known, ignored; decide whether learning needs multiple levels                                           |
| How do family statuses work?       | Optional linking for a single parent; independent status for multiple parents                                          |
| What happens when links change?    | Define status conflicts, unlinking, and parent-chain behavior before implementation                                    |
| What counts as a known word?       | Report forms and families distinctly or choose one documented counting rule                                            |
| How are homographs identified?     | Allow distinct term identities; do not deduplicate on written text alone                                               |
| What is the canonical offset unit? | Choose after a Go/browser Unicode prototype; use half-open ranges                                                      |
| Can imported text be edited?       | Immutable section text in MVP                                                                                          |
| Which initial import formats?      | Pasted text and UTF-8 `.txt`                                                                                           |

## Resolve before reader UI completion

- Which desktops, mobile devices, and browsers must MVP support?
- Are selections across paragraphs required? What about across document sections?
- When saved expressions overlap, which highlight and click target takes precedence?
- Should automatic suggestions only prefill a form, or can any relationships be saved without confirmation?
- How should repeated written forms be matched to saved terms without overriding contextual distinctions?
- How should rejected parent suggestions be remembered?
- Should readings appear above an entire word, in a side panel, or aligned to individual kanji?
- What keyboard actions and accessibility behavior are required?
- What document sizes and lookup latencies should be used as performance acceptance targets?

## Resolve before deployment

- Is the service reachable only locally, through a private network, or from the public internet?
- What access protection is appropriate? Single-user does not remove authentication needs for exposed deployments.
- Which operating system and CPU architecture will host Docker?
- Where will backups live, how often are they taken, and how is restoration verified?
- Which dictionary resources are distributed with images, downloaded during setup, or supplied separately?

## Future extension decisions

- Should user-added dictionaries mean external websites, imported datasets, APIs, or all three? The architecture accommodates all three, but their delivery order is undecided.
- Which dictionary-file formats matter first? CSV/TSV and Yomitan are candidates, not commitments.
- Should user-managed language creation ship before the second specialized analyzer?
- Which RTL, complex-script, or vertical-layout language should serve as the next validation target?
- Is audio limited to attachments and playback, or will text/time synchronization eventually be required?
- Should user notes support plain text only or sanitized Markdown?

## Already settled; do not reopen by accident

- The application is personal and single-user.
- The interface and dictionary definitions are in English; notes can use any language.
- Backend: Go monolith. Frontend: React. Deployment: Docker.
- Japanese analysis uses Kagome.
- Arbitrary sub-token and multi-token selection belongs in MVP.
- Users can manually assign one or more parents.
- The core must support languages beyond Japanese.
- Audio is not required for MVP.
