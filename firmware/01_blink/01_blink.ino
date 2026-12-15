// EN: GPIO2 is a common onboard LED pin; confirm the board schematic.
// PT: GPIO2 é um pino comum do LED integrado; confirme o esquema da placa.
const int LED = 2;
// EN: Initialize UART and configure the LED pin as output once at boot.
// PT: Inicializa a UART e configura o pino do LED como saída uma vez ao ligar.
void setup() {
  Serial.begin(115200);
  pinMode(LED, OUTPUT);
}
// EN: Alternate the output and log its logical level every second; repeat indefinitely.
// PT: Alterna a saída e registra seu nível lógico a cada segundo; repete indefinidamente.
void loop() {
  digitalWrite(LED, HIGH);
  Serial.println("GPIO2 HIGH");
  delay(1000);
  digitalWrite(LED, LOW);
  Serial.println("GPIO2 LOW");
  delay(1000);
}
