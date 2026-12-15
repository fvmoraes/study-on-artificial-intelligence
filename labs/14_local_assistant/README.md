# Lab 14 — Local AI home automation assistant

This is a small trainable causal attention model in Go with analytic backpropagation, learned token and position embeddings, residual connections and a feed-forward network. It predicts one of four action tokens (ON, OFF, STATUS, UNKNOWN), rather than generating free-form answers. The ESP32 runs only the bounded actuator protocol; this lab does not put the language model on the microcontroller.

## Run on Ubuntu

From the repository root, with Go 1.22+ installed:

```bash
go test ./labs/14_local_assistant
go run ./labs/14_local_assistant -mode train -model /tmp/assistant.json
go run ./labs/14_local_assistant -mode eval -model /tmp/assistant.json
go run ./labs/14_local_assistant -mode chat -model /tmp/assistant.json
```

Try:
```text
acenda a luz
a luz esta ligada
apague a luz
nao acenda a luz
```
Expected: ON, STATUS, OFF and UNKNOWN. The default device is a stateful simulator. Ctrl-D exits.

The corpus is synthetic Portuguese text. The ten held-out examples are excluded by normalized exact string; paraphrase templates are shared, so this is only a small smoke test, not an independent benchmark. The rules reject selected negation, conflicting verbs, unrelated targets and low confidence. A high softmax value does not establish correctness. Keep the output limited to a low-voltage onboard LED.

## Real hardware

1. Connect the ESP32 with a USB data cable. Verify the actual board LED pin and polarity. No mains wiring or relay.
2. Upload firmware/14_local_assistant/14_local_assistant.ino using Arduino IDE 2, ESP32 Dev Module if appropriate, then use the serial monitor (115200 baud, newline) to verify ON, STATUS and OFF.
3. Close the serial monitor. Run ls /dev/ttyUSB* /dev/ttyACM* before and after plugging in. If permission is denied, run sudo usermod -aG dialout "$USER", log out and in, and check groups. Replace the example port below with the detected device.
4. Run:
```bash
go run ./labs/14_local_assistant -mode chat -model /tmp/assistant.json -port /dev/ttyUSB0
```

State replies reflect the firmware's logical GPIO state, not independent optical sensing. If the board disconnects or a timeout occurs, exit and reconnect rather than assuming an action succeeded. Real board testing remains pending.

## Mathematics and experiments

With embedding width d=8, feed-forward width h=12 and maximum sequence length 16, each input token receives a learned position vector. The final separator query attends to every preceding token and itself. The residual path passes the final input and attention output to a two-matrix ReLU FFN; the final matrix yields four logits. There are 8V + 608 trainable scalars for vocabulary size V. The softmax-cross-entropy gradient is p minus the one-hot target. The attention softmax gradient for score i is a_i times (da_i minus the weighted sum of da). Every matrix and embedding is updated with SGD; test one gradient per tensor by central finite differences. Save/load verifies identical probabilities. Compare raw predictions with guarded predictions and keep an untouched, independently authored evaluation corpus for any subsequent claims.

## Observed local reference run

Training loss: 1.34256 at epoch 0; 0.00003 at epoch 249. Raw model 9/10 and guarded pipeline 10/10 on the small held-out set. Go tests cover numerical gradients, checkpoint round-trip and simulated device. Results were obtained during development on Go 1.23.2. Re-run locally; firmware was not physically tested.

## Extensions

Add independently authored paraphrases, calibrated validation thresholds and a bag-of-words baseline before claiming generalization. Add a localhost API and a speech-to-text component separately; voice input and free-form autoregressive generation are not implemented in this lab. No CI or external model is required.
