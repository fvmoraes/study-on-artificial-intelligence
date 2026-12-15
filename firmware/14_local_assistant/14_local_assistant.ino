// EN: Lab 14: bounded USB serial protocol. No external loads or mains wiring.
// PT: Lab 14: protocolo serial USB limitado. Sem cargas externas ou rede elétrica.
#include <Arduino.h>
#include <string.h>
constexpr int LED_PIN = 2; // EN: Verify actual board pin. / PT: Confirme o pino da placa.
constexpr bool ACTIVE_LOW = false; // EN: Adjust for board polarity. / PT: Ajuste à polaridade da placa.
// EN: Track commanded logical state; this is not optical feedback.
// PT: Armazena o estado lógico comandado; não é retorno de sensor óptico.
bool isOn = false;
// EN: Bound the serial line buffer to avoid unbounded accumulation.
// PT: Limita o buffer de linha serial para evitar acúmulo ilimitado.
char input[24];
size_t used = 0;
bool overflow = false;
// EN: Translate logical ON/OFF into the board-specific electrical level.
// PT: Traduz ON/OFF lógico para o nível elétrico específico da placa.
void setLED(bool on) {
  isOn = on;
  digitalWrite(LED_PIN, (on != ACTIVE_LOW) ? HIGH : LOW);
}
// EN: Report the current commanded state to the host.
// PT: Informa ao host o estado lógico comandado.
void reportState() { Serial.println(isOn ? "STATE ON" : "STATE OFF"); }
// EN: Start with LED off and announce readiness over UART.
// PT: Inicia com LED desligado e anuncia prontidão pela UART.
void setup() {
  pinMode(LED_PIN, OUTPUT);
  setLED(false);
  Serial.begin(115200);
  Serial.println("READY");
}
void loop() {
  // EN: Consume available bytes without waiting for a complete line.
  // PT: Consome bytes disponíveis sem esperar uma linha completa.
  while (Serial.available()) {
    int ch = Serial.read();
    // EN: Ignore carriage returns so CRLF and LF are accepted.
    // PT: Ignora retorno de carro para aceitar CRLF e LF.
    if (ch == '\r') continue;
    // EN: Terminate and validate the line before executing an allowed command.
    // PT: Finaliza e valida a linha antes de executar um comando permitido.
    if (ch == '\n') {
      input[used] = '\0';
      // EN: Reject malformed or oversized input; only ON, OFF and STATUS are recognized.
      // PT: Rejeita entrada inválida ou longa; reconhece somente ON, OFF e STATUS.
      if (overflow) Serial.println("ERR LENGTH");
      else if (strcmp(input, "ON") == 0) { setLED(true); reportState(); }
      else if (strcmp(input, "OFF") == 0) { setLED(false); reportState(); }
      else if (strcmp(input, "STATUS") == 0) reportState();
      else Serial.println("ERR COMMAND");
      // EN: Reset parser state after each complete line, including errors.
      // PT: Reinicia o estado do parser após cada linha completa, inclusive erros.
      used = 0; overflow = false;
    // EN: Accept printable ASCII while space remains; otherwise mark overflow.
    // PT: Aceita ASCII imprimível enquanto houver espaço; senão sinaliza excesso.
    } else if (used < sizeof(input) - 1 && ch >= 32 && ch <= 126 && !overflow) {
      input[used++] = char(ch);
    } else overflow = true;
  }
}
