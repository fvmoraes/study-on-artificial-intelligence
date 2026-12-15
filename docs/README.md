# Study guides

Two editions of the same foundations-to-advanced handbook, each with 61 pages, 18 chapters and a map of 14 labs.

- [Portuguese (pt-BR)](pt-BR/artificial-intelligence.pdf)
- [English (en-US)](en-US/artificial-intelligence.pdf)

Editable bilingual content: `source/course.json`. Optional local PDF regeneration: `node docs/source/render.mjs` from the repository root. No CI pipeline is needed.

The final lab is a tiny home automation language model with a local text interface, simulator and ESP32 serial firmware. The model runs on the host. Physical board operation, speech recognition and real camera/gesture acquisition are not validated by the simulated exercises. See the individual lab README and handbook references.

Every chapter begins with foundations, an analogy, a guided exercise and a bridge to intermediate and advanced material. All previous technical sections are retained.
