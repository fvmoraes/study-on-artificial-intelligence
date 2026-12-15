# Lab 14 — Local language assistant

## Goal

Build a small, locally trained language model in Go that interprets natural-language commands in Portuguese and controls an ESP32 over USB serial. This is the final integration exercise, not a general-purpose LLM. No cloud inference, third-party model, external sensors or CI pipeline are required.

## Architecture

```text
Typed prompt -> tokenizer -> causal attention model -> action token
                                                    |
                                             validation layer
                                                    |
                                             USB serial (115200)
                                                    |
                                           ESP32 onboard LED
                                                    |
                                     acknowledged state -> response
```

The Go host trains and runs the model. The microcontroller executes a small, deterministic command protocol and reports its state. The model must never produce arbitrary shell or serial commands.

## Learning sequence

1. Create a labeled Portuguese corpus of paraphrases, negatives and ambiguous requests. Normalize case and accents consistently. Reserve paraphrase families for evaluation before training; never train on the held-out set.
2. Build a vocabulary with unknown, padding and separator tokens and four output tokens: ON, OFF, STATUS, UNKNOWN. Tokenize and pad/truncate prompts with an explicit mask.
3. Extend Lab 10 into a small causal decoder: embeddings, positional information, scaled dot-product attention, residual paths and output projection. Train with cross-entropy for next-token prediction of the action token. Start with a tiny architecture, use numerical gradient checks on a tiny subset, then implement analytic backpropagation or an explicit reverse-mode engine for practical training. Report seed, architecture, parameter count, loss and runtime.
4. Compare with a bag-of-words baseline; report held-out accuracy, per-class precision/recall and a confusion matrix. Reject low-confidence or unknown requests; calibrate thresholds on validation data rather than the final test set. Include negation, unrelated requests and ambiguous or conflicting commands. A toy model cannot guarantee semantic understanding.
5. Save and reload weights, vocabulary and architecture metadata. Verify predictions match after loading. Measure model size and inference latency.
6. Build a serial simulator first, then connect the ESP32 using a USB data cable on Ubuntu. Identify the actual device (e.g. /dev/ttyUSB0 or /dev/ttyACM0); configure 115200 baud, 8N1, and close other serial monitors. Use an allowlist of exact protocol messages and handle timeouts and unexpected responses.
7. Implement an ESP32 sketch accepting only ON, OFF and STATUS followed by a newline, with bounded input and explicit acknowledgements. Configure the onboard LED pin and polarity for the actual board (GPIO2 is common but not guaranteed). Keep external mains-powered devices out of this lab.
8. Present a local CLI and optional loopback-only REST API. Responses about hardware state must be based on the last successful device acknowledgement, not invented by the model. Start with deterministic response templates; optional autoregressive text generation is a separate extension. Voice input is optional and needs a speech recognition component; it is not supplied by the text model itself.

## Example interactions

| Typed input | Expected action |
| --- | --- |
| acenda a luz | ON |
| desligue a lâmpada | OFF |
| a luz está ligada? | STATUS |
| qual é a capital do Brasil? | UNKNOWN |
| não acenda a luz | UNKNOWN (no actuation) |
| ligue e desligue a luz | UNKNOWN (no actuation) |

These are expected behaviors, not measured results. Use different paraphrases in the final test set. A small model may fail, especially on negation or unfamiliar phrasing; the evaluation must report failures honestly.

## Acceptance checklist

- [ ] Training and inference run offline using Go.
- [ ] Model checkpoint reload gives equivalent predictions.
- [ ] Held-out paraphrases and rejection tests are reported against a baseline.
- [ ] Invalid or uncertain predictions do not actuate the device.
- [ ] Serial simulator passes protocol and timeout tests.
- [ ] Physical ESP32 acknowledges all allowed commands; LED pin and polarity verified.
- [ ] CLI returns actual device state or an explicit error.
- [ ] Optional local API and voice extension documented separately.

## Planned deliverables

Training corpus and split, Go trainer and inference CLI, automated local tests, checkpoint format, simulator, ESP32 firmware, and matching Portuguese and English handbook sections. Code and comments will be in English under the repository's Apache-2.0 license.

Status: design specification only. Implementation, tests and both handbook editions are pending.
