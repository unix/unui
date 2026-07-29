---
name: unui
description: Use the unUI CLI to retrieve and apply evidence-backed design guidance to local interface work. Use when the user asks to design, build, restyle, or improve a web page, application screen, or UI component with unUI evidence.
---

# unUI design evidence

## Retrieve

1. Write one compact query from the interface goal before inspecting project contents.

   Include the interface type, important composition, visual tone, and the most relevant interaction or responsive constraint. Use 6–18 high-information terms. Never exceed 24 unique terms or 256 characters; assume hyphenated and slash-separated text may split into multiple terms.

2. Make one request:

   ```sh
   unui ask "<compact design evidence query>" --json
   ```

   Each request consumes account usage. Do not make exploratory or duplicate requests.

3. Parse the complete JSON response and check `ok` before reading `data`. Treat the returned references as the complete server-selected evidence pack for this request.
4. Handle errors:
   - For `NOT_LOGGED_IN` or `AUTH_REQUIRED`, run `unui auth login`, let the user approve browser authorization, then retry the same request once.
   - For `QUERY_TOO_LONG`, reduce the query to the interface type, layout, tone, and one key constraint, then retry once.
   - For any other error, report its code, message, and recovery hint. Do not retry indefinitely.

Send only a newly authored query. Never send project contents, user data, credentials, secrets, or authentication material.

If retrieval still fails, do not infer or claim an unUI-backed design direction.

## Interpret

After retrieval, inspect the relevant local implementation and identify its existing design direction.

Follow `data.rules`. Review each reference's `category`, `match`, and `styleSignals.overview` to understand its relevance.

Choose the highest-relevance reference that matches the requested interface as the structural anchor. Use recurring signals from the other relevant references to refine it rather than averaging all references equally.

Use `styleSignals` as the primary design evidence:

- Use `anatomy` and `layout` for structure and responsive composition.
- Use `visual` for density, surfaces, typography, and color.
- Use `behavior` for interaction states and transitions.

Most `htmlEvidence` entries intentionally omit `html`. When representative HTML is present, use `supports` to understand the structural relationships it illustrates, then re-express those relationships with original local components.

Before coding, reduce the evidence to one short design direction covering composition, visual treatment, and behavior. Apply that direction consistently instead of adopting isolated motifs.

## Apply

Respect the user's explicit requirements and constraints. If an established local design system exists, adapt the evidence direction to it. If none exists, let the structural anchor establish the primary direction.

Apply only the design dimensions affected by the task. Add major regions only when supported by the task or structural anchor. Create an original, coherent interface that follows `data.rules`.

## Verify

Recheck that composition, visual treatment, and behavior follow the chosen direction and local baseline. Perform visual QA at relevant sizes and interaction states when available. State when the result could not be visually verified.

## Finish

Summarize the evidence direction, applied changes, visual validation, and remaining risks.
