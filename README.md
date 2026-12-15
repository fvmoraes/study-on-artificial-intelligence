# AI to Silicon — Go + ESP32 labs

Self-study from guided foundations to advanced engineering. All Go labs use only the standard library. The physical exercises target a classic ESP32 development board with USB-to-UART; verify your own board and pinout.

## Study guides

Start with the illustrated theoretical edition if you are new to AI. Continue with Advanced for mathematics, Go implementations, ESP32 and 14 hands-on labs.

| Edition | Portuguese (pt-BR) | English (en-US) |
|---|---|---|
| AI — For Dummies | [50-page PDF](docs/pt-BR/AI-For-Dummies.pdf) | [50-page PDF](docs/en-US/AI-For-Dummies.pdf) |
| AI — Advanced | [82-page PDF](docs/pt-BR/AI-Advanced.pdf) | [69-page PDF](docs/en-US/AI-Advanced.pdf) |

For Dummies covers 15 chapters on AI fundamentals, mathematics, learning, neural networks, signals, gesture recognition, vision, anomaly detection, speech, language models, inference and quantization. No board-specific content, coding or advanced mathematics is required. Advanced retains 18 chapters and the complete practical track. Both use expanded explanatory prose, analogies, examples and knowledge checks.

## Quick start

Install Go 1.22 or newer from https://go.dev/doc/install (or a suitable distro package). Run `go version`, then `bash scripts/run-all.sh` from this directory. Each Go directory is an independent executable. No internet is needed for the Go labs.

| Lab | Topic | Run from repository root |
|---|---|---|
| 01 | ESP32 Blink and serial | Open `firmware/01_blink/01_blink.ino` in Arduino IDE |
| 02 | Dot product and numerical gradient check | `go run ./labs/02_math` |
| 03 | Linear regression | `go run ./labs/03_regression` |
| 04 | Logistic classification and metrics | `go run ./labs/04_classification` |
| 05 | XOR MLP, SGD, export | `(cd labs/05_xor && go run .)` |
| 06 | SGD, momentum, Adam | `go run ./labs/06_optimization` |
| 07 | Signal features and convolution | `go run ./labs/07_signals` |
| 08 | Synthetic gesture, image, anomaly | `go run ./labs/08_tinyml` |
| 09 | Tokenization and bigram | `go run ./labs/09_language` |
| 10 | 44-parameter causal attention model | `go run ./labs/10_transformer` |
| 11 | Symmetric weight quantization | `go run ./labs/11_quantization` |
| 12 | Embedded XOR inference | Open `firmware/12_inference/12_inference.ino` |
| 13 | Windowed DFT and tone classifier | `go run ./labs/13_audio` |
| 14 | Local home automation assistant | `go run ./labs/14_local_assistant -mode train -model /tmp/assistant.json` |

## Repository layout

- `labs/`: Go experiments, numbered in study order.
- `firmware/`: ESP32 sketches and exported weights.
- `scripts/`: optional local runner; no CI pipeline is required.
- `docs/`: four study guides in Portuguese and English, with editable sources and local PDF renderers.

## ESP32

Use a USB data cable, no external wiring, Arduino IDE 2 and the Espressif board package. Select ESP32 Dev Module and the detected serial port, upload Blink, then open Serial Monitor at 115200 baud. Train lab 05 before uploading lab 12. Send `00`, `01`, `10`, `11` with Newline selected. Expected classes: 0, 1, 1, 0. LED GPIO2 is board-dependent; serial output is authoritative. Close other serial monitors before upload.

## Limits

XOR and the Transformer are tiny demonstrations, not evidence of generalization. Lab 10 uses central finite differences and omits normalization; lab 14 implements analytical backpropagation and learns a small set of home automation action tokens. Lab 14 runs on the host, not on the ESP32. Its text interface and simulator are implemented; voice input and REST integration are extensions. Signals, gestures, images and tones are synthetic; a real sensor pipeline needs collection, calibration, grouped validation and target testing. Quantization lab reconstructs weights rather than implementing a full integer-only inference kernel. Firmware has not been tested on a physical board in this package.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).
