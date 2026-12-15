# AI study guides

Two complementary bilingual editions, with localized titles and distinct visual identities.

| Edition | Portuguese | English | Chapters |
|---|---|---|---:|
| AI — For Dummies | [50 pages](pt-BR/AI-For-Dummies.pdf) | [50 pages](en-US/AI-For-Dummies.pdf) | 15 |
| AI — Advanced | [82 pages](pt-BR/AI-Advanced.pdf) | [69 pages](en-US/AI-Advanced.pdf) | 18 |

## For Dummies — navy and yellow

Independent theory-first introduction, without ESP32 or programming requirements. Starts with computational mathematics, then covers machine learning, classification, neural networks, optimization, signals, gesture recognition, vision, anomaly detection, audio, NLP, tokenization, embeddings, Transformers, training, inference and quantization. Includes 15 conceptual isometric illustrations per edition, examples, analogies, knowledge checks and integrated review.

## Advanced — navy and green

The full engineering track: 18 chapters, 14 practical labs, mathematical derivations, expanded context, experiment interpretation and verification exercises. Retains the ESP32 projects and the specialized local home assistant. The two languages have identical chapter structure but different page counts due to text layout.

## Regeneration

```bash
node docs/source/render.mjs
node docs/source/render-beginner.mjs
```

Editable bilingual sources: `source/course.json` and `source/course-beginner.json`. No CI pipeline is required. The new PDFs were checked across all pages for text bounding-box overlaps and text crossing large callout boundaries, using estimated standard-font metrics. This geometric check is not a full visual inspection of each rasterized page. Illustrations are conceptual. Physical firmware validation and real sensor acquisition remain outside the verified lab results.

Apache-2.0; see LICENSE.
