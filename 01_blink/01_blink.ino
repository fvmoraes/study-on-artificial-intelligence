const int LED = 2;
void setup() {
  Serial.begin(115200);
  pinMode(LED, OUTPUT);
}
void loop() {
  digitalWrite(LED, HIGH);
  Serial.println("GPIO2 HIGH");
  delay(1000);
  digitalWrite(LED, LOW);
  Serial.println("GPIO2 LOW");
  delay(1000);
}
