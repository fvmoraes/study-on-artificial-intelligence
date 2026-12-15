#include <math.h>
#include "weights.h"
const int LED = 2;
float sigmoid(float z) { return 1.0f / (1.0f + expf(-z)); }
float predict(float x0, float x1) {
  float h0 = sigmoid(W[0][0]*x0 + W[0][1]*x1 + B[0]);
  float h1 = sigmoid(W[1][0]*x0 + W[1][1]*x1 + B[1]);
  return sigmoid(V[0]*h0 + V[1]*h1 + C);
}
void setup() {
  Serial.begin(115200);
  Serial.setTimeout(1000);
  pinMode(LED, OUTPUT);
  digitalWrite(LED, LOW);
  Serial.println("Send 00, 01, 10 or 11 (newline).");
}
void loop() {
  if (!Serial.available()) return;
  String s = Serial.readStringUntil('\n');
  s.trim();
  if (s.length() != 2 ||
      (s[0] != '0' && s[0] != '1') ||
      (s[1] != '0' && s[1] != '1')) {
    Serial.println("Invalid input: use 00, 01, 10 or 11.");
    return;
  }
  float x0 = s[0] - '0', x1 = s[1] - '0';
  unsigned long t = micros();
  float p = predict(x0, x1);
  unsigned long us = micros() - t;
  int classID = p >= 0.5f;
  digitalWrite(LED, classID ? HIGH : LOW);
  Serial.printf("%s -> p=%.6f classID=%d time=%lu us\n",
                s.c_str(), p, classID, us);
}
