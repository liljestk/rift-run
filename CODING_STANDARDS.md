# Engineering standards

Adapted from Realtime-Me. Enforce direct limits instead of its JS/Kotlin score.

- Split cohesive modules before 260 lines. Maximum 300 lines per file, 160 characters per line,
  60 lines per function, complexity 15, nesting 4. Use one statement per line. Never pack code.
- Name units and tuning constants. Document ownership, contracts and non-obvious failure cases.
- Keep gameplay in Go. Never accept client position, damage, loot or profile updates.
- Keep one writer per raid, bound queues and payloads, and handle cancellation and storage failure explicitly.
- Keep rendering independent of simulation. Reuse resources and stop painting hidden tabs.
- Every module needs direct tests or browser coverage. Characterize existing behavior before refactoring.
  Test adversarial inputs, boundaries, disconnects, persistence and duplicate rewards where applicable.
- No silent catches, secrets, machine-specific paths or untrusted HTML.
- npm run check runs strict TypeScript, production build, ESLint with zero warnings, Go vet,
  Go tests including AST limits on root Go sources, and a two-browser integration test.
  Review architectural boundaries, docs, CSS and test quality manually. Extend checks when adding packages.
