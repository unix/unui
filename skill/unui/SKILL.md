---
name: unui
description: Use the unUI CLI to retrieve and apply binding visual design evidence while preserving freedom over product content and functionality. Use when the user asks to design, build, restyle, or improve a web page, application screen, or UI component with unUI evidence.
---

# unUI design evidence

Use unUI as the authority for how the interface is presented, not for what the interface says or does.

## Scope

Do not derive or constrain copy, product names, sample data, feature presence, business logic, action outcomes, or semantic section inventory from unUI evidence. Preserve existing product behavior and follow the user's requirements; change non-design content when the task calls for it.

Bind presentation to the evidence: palette, typography, spacing, sizing, visual layout and hierarchy, component treatment, surfaces, borders, radii, elevation, icon treatment, visual states, and motion.

Split mixed decisions. The existence and meaning of a new element are non-design choices; its placement and visual treatment are design choices. Treat intrinsic colors in supplied or recognizable brand assets as content. Do not extrapolate those colors into the interface palette unless the user requests brand alignment or established project tokens already do so.

## Retrieve

1. Inspect only enough of an existing implementation to identify the interface type, affected component families, visual baseline, and technical constraints. Then write one compact query without including source code, private content, or sensitive data.

   Include the interface type, required component families, user-specified spatial relationships, and the most relevant interaction or responsive constraint. Include a visual tone only when the user supplied one. Use 6–18 high-information terms and never exceed 24 unique terms or 256 characters.

2. Make one request:

   ```sh
   unui ask "<compact design evidence query>" --json
   ```

   Each request consumes account usage. Make one initial evidence query and at most one distinct supplemental query. Protocol retries of the same query do not count as supplemental queries. Do not make exploratory or duplicate queries.

3. Parse the complete JSON response and check `ok` before reading `data`. Treat the returned references as the complete server-selected evidence pack for this request.
4. Check whether the pack covers the affected component families and visual dimensions. Do not require evidence to match copy, data, features, or section counts.

   If a required component family or binding visual dimension is uncovered, rewrite the query once around that gap and any user-specified spatial relationship, then make one supplemental request. Evaluate both packs together, but do not make a third evidence request.

5. Handle errors:
   - For `NOT_LOGGED_IN` or `AUTH_REQUIRED`, run `unui auth login`, let the user approve browser authorization, then retry the same request once.
   - For `QUERY_TOO_LONG`, reduce the query to the interface type, component family, explicit tone, and one key constraint, then retry once.
   - For any other error, report its code, message, and recovery hint. Do not retry indefinitely.

Send only a newly authored query. Never send project contents, user data, credentials, secrets, or authentication material. If retrieval fails, do not infer or claim an unUI-backed result.

## Interpret

After retrieval, inspect the relevant local implementation and identify its existing design direction.

Interpret the API semantically, not mechanically:

- Use `anatomy` only to locate visual evidence for component families already selected by the user or product. Do not derive component presence, repetition, or content inventory from it.
- Use `layout` for visual composition, alignment, container scale, spacing, and responsive relationships, not semantic section count.
- Treat `visual` as binding evidence for density, typography, surfaces, colors, radii, and elevation.
- Use `behavior` only for the appearance and motion of existing or user-required states. Do not derive state occurrence, meaning, message content, or action outcomes from it.
- Use representative `htmlEvidence` only for the relationships named by `supports`; re-express them with original local components.
- Use icon evidence only for visual treatment such as size, stroke, color, container, and state. Do not derive the glyph, asset identity, or meaning from it.

Resolve each affected component and visual dimension in this order: applicable `data.rules`; the most specific relevant reference or `htmlEvidence.supports`; a recurring pack-wide signal; then a declared fallback. Within one tier, prefer greater component or state specificity, then recurrence, and use `match.score` only as the final tiebreaker. Record unresolved conflicts; do not cherry-pick or average incompatible values.

Apply `data.rules` only within these presentation constraints. Treat originality as freedom over non-design content and composition, not as permission to introduce an unmapped visual choice.

Treat counts as evidence frequency, never as required element totals. Treat empty or missing signals as uncovered dimensions, not permission to invent a visual direction.

Classify each visual signal before applying it:

- **Explicit:** Preserve concrete values, Tailwind core scale utilities, concrete palette tokens, component relationships, and named treatments. Tailwind-shaped syntax alone does not make a semantic token explicit evidence.
- **Semantic:** Preserve named roles and relationships. Treat semantic Tailwind utilities as instructions for the active theme, never as permission for the agent to choose a hue, surface, scale, or component treatment. Use an established project theme when present; otherwise let Tailwind resolve them through the active local unUI theme. If another semantic relationship cannot be resolved, classify it as uncovered.
- **Uncovered:** First reuse a compatible project value for the same role. Otherwise use the nearest recurring pack-wide signal. If neither exists, use the platform or inherited default without decorative styling, record the exact fallback, and mark that dimension as not unUI-backed.

Before coding, record a compact Visual Contract:

- **Theme source:** The established project Tailwind theme, the active local unUI theme returned by `unui theme show --json`, or a declared non-Tailwind fallback. Record the Tailwind version and active theme source.
- **Scale:** Spacing, sizing, font family, size, weight, line height, tracking, containers, alignment, and breakpoints.
- **Surfaces:** Backgrounds, borders, radii, and elevation.
- **Component recipes:** The relevant container, control, repeated-item, and icon treatments.
- **States:** Hover, focus, invalid, disabled, feedback, and motion.
- **Fallbacks and deviations:** Their source, scope, and reason.

Record the source reference and actual value, utility, or semantic relationship for every contract item; do not replace evidence with aesthetic adjectives. Do not code until every affected design dimension maps to this contract.

## Apply

Do not use unUI evidence to limit content, features, or semantic structure. Style every existing or new element through the Visual Contract.

Preserve evidence-provided Tailwind utilities instead of replacing them with preferred literals. Let the selected Tailwind runtime and theme resolve core scales, palette tokens, semantic colors, modifiers, variants, and states. Do not manually resolve those utilities into color or scale values during implementation.

If the target is a Tailwind project with an established theme, use its runtime and theme unchanged. Otherwise, run `unui theme show --json` once, check `ok`, and load `data.css` into the official Tailwind Play CDN processing context during development or preview. Record `data.name` as the effective theme source; when `data.missing` is true, also record `data.configuredName` and the automatic fallback to `default`. The returned CSS contains Tailwind directives, so use it as Tailwind input, such as inside `style[type="text/tailwindcss"]`; do not treat it as already compiled ordinary CSS. Do not add the active unUI theme over an established project theme or enable its `.dark` definitions unless the user, project, or evidence requires dark mode.

Only when the user requires ordinary or local CSS, first finish and visually validate the Tailwind implementation. Then derive local CSS mechanically from Tailwind's generated stylesheet, preserving required variables, source order, media queries, pseudo-classes, attribute variants, keyframes, and motion rules. A computed-style snapshot alone is insufficient because it loses inactive states and responsive rules. Remove Tailwind directives, the CDN or Tailwind dependency, and utility classes only after equivalent local rules exist; then repeat the same visual-conformance gate with no Tailwind runtime. Do not reinterpret the design or hand-pick replacement values while converting it.

Reuse a local component or token only when its rendered output conforms to the Visual Contract; otherwise adapt or extend it minimally. Deviate only when an explicit user presentation requirement, accessibility requirement, or documented technical or design-system constraint makes conformance infeasible. Existing style, convenience, and personal preference are not constraints. Keep each deviation minimal and record it.

## Verify

Before functional QA, run a visual-conformance gate against source and rendered states. For each Visual Contract field, compare its recorded source value with the implemented or computed value and assign a pass or fail. Cover palette, spacing, sizing, typography, visual layout, component recipes, surfaces, borders, radii, elevation, icon treatment, states, and motion.

Ignore copy, data, feature count, business logic, and semantic section inventory during this gate. For mixed decisions, evaluate only presentation.

Any governed visual value that is unmapped, contradicts the contract, or introduces an undeclared direction is a conformance failure and must be revised. Functional correctness, responsive behavior, and a clean console do not substitute for visual conformance.

Render and inspect representative viewport sizes and required states whenever a usable preview or test path exists. If rendering is impossible, state the exact blocker and limit the conformance claim to source inspection.

## Finish

Summarize the Visual Contract, fallbacks, deliberate deviations, and visual validation. Claim unUI backing only for component families and visual dimensions mapped to evidence. Label fallback dimensions explicitly; if a primary visual dimension or affected component family remains uncovered, describe the result as partially evidence-backed rather than unUI-backed overall.
