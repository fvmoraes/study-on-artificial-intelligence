// Lab 14: bounded USB serial protocol. No external loads or mains wiring.
#include <Arduino.h>
#include <string.h>
constexpr int LED_PIN = 2; // Verify the actual board pin.
constexpr bool ACTIVE_LOW = false; // Adjust for the board if necessary.
bool isOn = false;
char input[24];
size_t used = 0;
bool overflow = false;
void setLED(bool on) {
  isOn = on;
  digitalWrite(LED_PIN, (on != ACTIVE_LOW) ? HIGH : LOW);
}
void reportState() { Serial.println(isOn ? "STATE ON" : "STATE OFF"); }
void setup() {
  pinMode(LED_PIN, OUTPUT);
  setLED(false);
  Serial.begin(115200);
  Serial.println("READY");
}
void loop() {
  while (Serial.available()) {
    int ch = Serial.read();
    if (ch == '\r') continue;
    if (ch == '\n') {
      input[used] = '\0';
      if (overflow) Serial.println("ERR LENGTH");
      else if (strcmp(input, "ON") == 0) { setLED(true); reportState(); }
      else if (strcmp(input, "OFF") == 0) { setLED(false); reportState(); }
      else if (strcmp(input, "STATUS") == 0) reportState();
      else Serial.println("ERR COMMAND");
      used = 0; overflow = false;
    } else if (used < sizeof(input) - 1 && ch >= 32 && ch <= 126 && !overflow) {
      input[used++] = char(ch);
    } else overflow = true;
  }
}
