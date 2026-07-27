---
name: unui
description: Use the unUI CLI to retrieve and apply evidence-backed design guidance to local interface work. Use when the user asks to design, build, restyle, or improve a web page, application screen, or UI component with unUI evidence.
---

# unUI design evidence

## Retrieve

1. Write one compact query from the interface goal without inspecting or copying project contents:

   - Use 6–20 high-information terms, normally 40–160 characters and never more than 256 characters.
   - Include the page or component type, key composition, visual tone, and the most important interaction or responsive constraint.
   - Prefer concrete, positive design vocabulary. Keep the complete user task in local context.

2. Make one focused request:

   ```sh
   unui ask "<compact design evidence query>" --json
   ```

   Each request consumes account usage. Do not make exploratory or duplicate requests.

3. Parse the complete JSON response and check `ok` before reading `data`. Do not implement from a truncated or incomplete response.
4. Handle errors:

   - For `NOT_LOGGED_IN` or `AUTH_REQUIRED`, run `unui auth login`, let the user approve browser authorization, then retry the same request once.
   - For any other error, report its code, message, and recovery hint. Do not retry indefinitely.

Send only a newly authored query. Never send project contents, user data, credentials, secrets, or authentication material, and never ask unUI to inspect a repository or implementation.

## Establish direction

After retrieval, inspect the relevant local implementation and identify its baseline across the design dimensions affected by the task.

Read `data.rules` as hard usage boundaries and review every reference at summary level. Treat references as evidence, not templates; do not reproduce their HTML, exact element order, or copy.

Prioritize these `styleSignals` fields:

- `composition`
- `layout`
- `spacing`
- `typography`
- `surface`
- `colorSystem`
- `responsive`
- `interaction`

Use `componentPatterns`, `copyShape`, style briefs, and match metadata as supporting evidence. Treat raw DOM counts, tag counts, element counts, and `tokenEvidence.frequentClassTokens` as low-priority diagnostic evidence; consult them only when core signals are insufficient or a specific implementation question requires them.

Rate confidence:

- **High:** top references match the requested component type and at least two independent references agree on the dominant direction.
- **Medium:** references are relevant but consensus covers only some design dimensions.
- **Low:** most references target another component type or conflict on dominant composition, density, typography, or surfaces.

Missing match metadata alone does not make the evidence low confidence. When confidence is low, preserve the local direction and apply only clear, high-consensus signals. If the evidence cannot support the requested redesign, report that limitation instead of inventing an unUI-backed direction.

## Synthesize and implement

Use this priority order:

1. the user's explicit scope, content, and non-negotiable constraints
2. the established local design system when the user asks to preserve it
3. consensus across relevant references
4. a highly relevant top-ranked reference when peers do not contradict it

Scale the analysis to the task:

- For a page or application redesign, cover hierarchy, layout, density, typography, surfaces, color, interaction, and responsive behavior.
- For a local component or polish task, cover only the materially affected dimensions.

For each included dimension, identify the evidence consensus, material conflicts, local baseline, and intended application.

Support every dominant visual decision with at least one of:

1. consensus across two independent relevant references
2. one highly relevant top-ranked reference with no peer contradiction
3. an established local pattern consistent with the user request

Otherwise omit it. Dominant decisions include decorative backgrounds, strong contrast surfaces, illustrations or product mockups, new sections, navigation changes, prominent typography changes, and additional primary actions.

When the user asks to preserve a clean, minimal, or existing style, prefer subtractive changes and keep information density near the local baseline unless strong evidence supports expansion.

Implement the direction as a coherent system. Matching isolated tokens such as color or radius is not sufficient when hierarchy, density, or composition diverges.

## Verify

1. Recheck dominant visual decisions and affected dimensions against the evidence and local baseline; remove unsupported deviations.
2. For page redesigns, perform visual QA at relevant desktop and mobile breakpoints when the project permits it. For local changes, verify affected sizes and interaction states.
3. If required visual QA is unavailable, mark the result as visually unverified and do not claim full conformance.

## Finish

Summarize the query, evidence confidence, applied direction, visual validation, and remaining risks.
