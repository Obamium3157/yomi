---
name: anti-slop-frontend
description: Use before frontend implementation or review in Yomi. Follow the project specifications and visual reference; verify functionality, security, accessibility, dependencies, and rendered behavior without adding decorative effects or expanding MVP scope.
---

# Anti-Slop Frontend for Yomi

Read this before implementing or reviewing Yomi's frontend. This is a project-specific checklist, not a router to other skills.

## Project authority and preparation

Yomi's requirements, agreed visual direction, and the user's current instructions take precedence over generic Anti-Slop advice. Functionality, security, and accessibility are mandatory; aesthetics never justify weakening them or redesigning the project without permission.

- Read [frontend design](../docs/frontend-design.md), [reader behavior](../docs/reader.md), and the relevant [requirements](../docs/requirements.md) before changing UI. The canonical visual reference is [the repository screenshot](../docs/images/visual-reference.png); do not require trend research, a new design source, or another skill.
- Yomi already has a design direction even before frontend code exists. When code is available, inspect its theme and representative components; reuse tokens, controls, fonts, and directory conventions. Do not silently replace the palette, typography, or libraries.
- Use React/TypeScript/Vite and the shared Mantine theme. Confirm libraries, tokens, and fonts/assets exist in actual package/configuration files before referencing them. Do not invent imports, CSS variables, or framework-specific APIs. Explain new dependencies and ask before changing the agreed stack or adding major infrastructure; do not automatically install tools or libraries.

## Visual and layout checks

- Follow the [visual language](../docs/frontend-design.md#visual-language): calm white/neutral surfaces, restrained functional accents, deliberate readable typography, and minimal motion. There is no required hue count, decorative background, font ban, or animation library.
- Use animation only for necessary interaction feedback, keep it minimal, and honor `prefers-reduced-motion`. Prefer transform/opacity over layout-property animation when appropriate; never disturb text selection or reading-position stability.
- Keep the custom text renderer/range mapping separate from library controls. Avoid heavy components per token and selection-breaking DOM remounts.
- Verify Chrome and Firefox at relevant desktop sizes and zoom, in horizontal and TBRL modes. Mobile layouts and Safari are outside MVP; do not add them to satisfy generic responsive advice.
- Intentional horizontal scrolling inside the TBRL reader is required. Fix accidental page-level overflow at supported sizes instead of concealing it with body `overflow-x: hidden`; keep surrounding controls usable and horizontal.

## Functional, security, and accessibility checklist

These requirements apply to all frontend work.

### Functionality

- Forms have working handlers/actions; intended buttons, links, and routes perform real actions. Do not ship links to `#`, broken navigation, dead CTAs, or dummy/disabled controls for deferred features.
- Async operations expose loading, visible error, and empty states, not frozen UI or console-only failures.
- Validate forms client-side for UX and server-side for safety. Preserve entered state across navigation/refresh where reasonable.
- Support Tab order, Enter/Space activation, Escape dismissal, and modal focus trapping.

### Security

- Inspect the diff for secrets and key patterns (`sk_`, `pk_live`, `api_key`, `AKIA`, `AIza`, `Bearer `, `password =`, `SECRET_`). Never commit real credentials; use server-side environment configuration. Ensure `.env*` files are ignored.
- Never expose server secrets through `NEXT_PUBLIC_`, `VITE_`, or `REACT_APP_` variables, client bundles, debug logs, or URLs. Avoid personal/sensitive data and identifiers in URL parameters that leak through logs, history, analytics, or referrers.
- Do not store session tokens in localStorage; prefer httpOnly cookies. Authorization must actually gate access, not rely on hidden CSS/client UI.
- Escape untrusted content; raw-HTML rendering requires a sanitizer such as DOMPurify. Check user-supplied URLs for unsafe schemes such as `javascript:`. Avoid `eval`, dynamic function constructors, and string-based timer execution.
- External new-tab links use `rel="noopener noreferrer"`. Third-party scripts must be trusted and version-pinned, with SRI where practical.
- Validate uploads server-side for type, size, and ownership. Protect cookie-authenticated mutations against CSRF through appropriate SameSite settings or explicit tokens; rate-limit public endpoints such as login/search/contact.
- Confirm destructive actions: a basic confirmation is the minimum, with stronger typed-name confirmation when appropriate.
- Errors must not disclose SQL, stack traces, internal paths, or secrets. Remove logs of user data/tokens before shipping. Client-provided values are never authoritative merely because a component displays them.

### Accessibility

- Give interactive elements accessible names, inputs associated labels rather than placeholder-only labels, and images appropriate alt text (empty for decoration).
- Maintain contrast of at least 4.5:1 for body text and 3:1 for large text/UI components.
- Retain visible keyboard focus; never remove outlines without a replacement. Use semantic heading order, buttons for actions, and anchors for navigation, not clickable divs.
- Respect reduced motion. Accessibility is functionality, not optional visual polish.

## Anti-template review

In addition to the concrete rules above, reject:

- Generic marketing/bento grids, decorative cards, glass effects, gradient headings, or empty marketing copy that displace the reading workspace; unthemed library defaults that ignore the reference.
- Unnecessary effects or animation, decorative badges, and controls without a real product purpose. Thin dividers, simple hover/focus feedback, parent tags, statuses, and progress indicators are valid when functional and accessible.
- Unauthorized font/palette/motion swaps, ignored existing component libraries, or an aesthetic overhaul disguised as a small feature.

Small components, prototypes, presumed good taste, or a claim that the user will prefer modernization are not exemptions. Do not waive security/accessibility as somebody else's responsibility. Fix violations before presenting the result rather than rationalizing them.

## Verification and completion

Check actual package scripts and dependency/token sources, then run relevant static checks and tests. Verify real browser rendering and behavior with available tools: console errors, missing mounts, accidental overflow, reference fidelity, and supported desktop sizes/zoom in both writing modes. Exercise selection, preview/editor transitions, Save/Cancel, dirty-edit protection, and failure/accessibility states; screenshots alone do not prove these interactions.

No particular browser integration or additional skill is required. If browser checks cannot run, report that gap explicitly; user-provided screenshots/console reports can help review but do not replace unperformed interaction tests. Do not install a toolchain or claim checks passed merely to satisfy this checklist. Documentation-only changes require link/consistency checks, not a claimed UI pass.

Review spacing, copy, and theme consistency directly. Report checks actually run, their outcomes, and remaining gaps. Workflow: read project specifications/reference → inspect existing code/dependencies → implement within scope → check functionality/security/accessibility → verify supported browser behavior → report evidence.
