#include <math.h>
// EN: Import the nine trained parameters exported by Go.
// PT: Importa os nove parâmetros treinados e exportados pelo Go.
#include "weights.h"
// EN: GPIO for the onboard LED; verify pin and polarity.
// PT: GPIO do LED integrado; verifique pino e polaridade.
const int LED = 2;
// EN: Map an affine score to a probability using the logistic activation.
// PT: Converte um escore afim em probabilidade pela ativação logística.
float sigmoid(float z) { return 1.0f / (1.0f + expf(-z)); }
// EN: Forward pass: two hidden neurons followed by one sigmoid output.
// PT: Passagem direta: dois neurônios ocultos seguidos de uma saída sigmoide.
float predict(float x0, float x1) {
  float h0 = sigmoid(W[0][0]*x0 + W[0][1]*x1 + B[0]);
  float h1 = sigmoid(W[1][0]*x0 + W[1][1]*x1 + B[1]);
  // EN: Combine hidden activations with output weights and bias.
  // PT: Combina ativações ocultas com pesos e bias da saída.
  return sigmoid(V[0]*h0 + V[1]*h1 + C);
}
// EN: Configure UART, read timeout and a known initial output state.
// PT: Configura UART, timeout de leitura e estado inicial conhecido da saída.
void setup() {
  Serial.begin(115200);
  Serial.setTimeout(1000);
  pinMode(LED, OUTPUT);
  digitalWrite(LED, LOW);
  Serial.println("Send 00, 01, 10 or 11 (newline).");
}
void loop() {
  // EN: Do not read until at least one byte is available.
  // PT: Não lê até que pelo menos um byte esteja disponível.
  if (!Serial.available()) return;
  // EN: Read one line and remove surrounding whitespace.
  // PT: Lê uma linha e remove espaços nas extremidades.
  String s = Serial.readStringUntil('\n');
  s.trim();
  // EN: Reject anything except exactly two binary digits before indexing.
  // PT: Rejeita qualquer entrada que não tenha exatamente dois dígitos binários antes de indexar.
  if (s.length() != 2 ||
      (s[0] != '0' && s[0] != '1') ||
      (s[1] != '0' && s[1] != '1')) {
    Serial.println("Invalid input: use 00, 01, 10 or 11.");
    return;
  }
  // EN: Convert ASCII digits into numeric features 0 or 1.
  // PT: Converte dígitos ASCII em características numéricas 0 ou 1.
  float x0 = s[0] - '0', x1 = s[1] - '0';
  // EN: Measure only the forward pass, excluding serial output.
  // PT: Mede apenas a passagem direta, excluindo a saída serial.
  unsigned long t = micros();
  float p = predict(x0, x1);
  unsigned long us = micros() - t;
  // EN: Apply a 0.5 threshold and display the logical result.
  // PT: Aplica limiar de 0,5 e exibe o resultado lógico.
  int classID = p >= 0.5f;
  digitalWrite(LED, classID ? HIGH : LOW);
  // EN: Report probability, predicted class and measured inference time.
  // PT: Informa probabilidade, classe prevista e tempo de inferência medido.
  Serial.printf("%s -> p=%.6f classID=%d time=%lu us\n",
                s.c_str(), p, classID, us);
}
