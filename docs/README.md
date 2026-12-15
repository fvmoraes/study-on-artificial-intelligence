# Study guides — AI to Silicon

Four PDFs, two complementary learning tracks, and the same 18 chapter topics in Portuguese and English.

| Edition | Portuguese | English | Pages per PDF |
|---|---|---|---:|
| Artificial Intelligence — For Dummies | [pt-BR](pt-BR/Artificial-Intelligence-For-Dummies.pdf) | [en-US](en-US/Artificial-Intelligence-For-Dummies.pdf) | 41 |
| Artificial — Advanced | [pt-BR](pt-BR/Artificial-Advanced.pdf) | [en-US](en-US/Artificial-Advanced.pdf) | 61 |

## Recommended order

1. **For Dummies**: theoretical foundations with accessible explanations, everyday analogies, 18 original isometric conceptual illustrations per edition, examples, questions with answers and a cumulative review. No coding or advanced mathematics required. This independent educational guide is not affiliated with other publishing series.
2. **Advanced**: guided foundations, intermediate and advanced mathematics, implementation details and 14 practical labs. The two advanced PDFs retain their previously published bytes; only their filenames changed.

## Editable sources and local generation

- Advanced: `source/course.json` and `source/render.mjs`.
- Beginner: `source/course-beginner.json` and `source/render-beginner.mjs`.

From the repository root, use Node.js:

```bash
node docs/source/render.mjs
node docs/source/render-beginner.mjs
```

No CI pipeline is required. The beginner illustrations are conceptual, not wiring diagrams. The physical ESP32 still requires validation by the learner. Speech recognition, real sensor acquisition and REST integration are extensions, not completed features.

Apache-2.0. See the repository LICENSE.
