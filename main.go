package main

import (
	"flag"
	"log"
	"net"
	"net/http"

	"github.com/gorilla/websocket"
)

var (
	addr    = flag.String("addr", ":8080", "Адрес HTTP сервиса")
	udpAddr = flag.String("udp", "sink:5000", "Адрес UDP приемника (хост:порт)")
	// Конфигурация для апгрейда HTTP соединения до вебсокет
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

const chunkSize = 1400

// Обработчик для вебсокет соединений
func serveWs(w http.ResponseWriter, r *http.Request) {
	// Апгрейдит http соеденение до вебсокета
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Ошибка обновления WebSocket: %v", err)
		return
	}
	//Закрываем соединение с вебсокетом по окончании работы обработчика
	defer conn.Close()

	// Подключается к UDP приемнику
	udpConn, err := net.Dial("udp", *udpAddr)
	if err != nil {
		log.Printf("Ошибка подключения UDP: %v", err)
		return
	}
	//Закрываем соединение с приемником по окончании работы обработчика
	defer udpConn.Close()

	log.Printf("Новый клиент подключен. Пересылаем на %s", *udpAddr)

	// Читает сообщения пришедшие на вебсокет
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				log.Println("WebSocket: соединение закрыто с кодом 1000")
			} else {
				log.Printf("Ошибка чтения WebSocket: %v", err)
			}
			break // в любом случае выходим из цикла при ошибке
		}

		// Обработка message (только если err == nil)
		log.Printf("Принято %d байт, отправляем в UDP...", len(message))

		// Разделяем данные на чанки и отправляем в UDP
		for i := 0; i < len(message); i += chunkSize {
			end := i + chunkSize
			if end > len(message) {
				end = len(message)
			}
			chunk := message[i:end]
			if _, err := udpConn.Write(chunk); err != nil {
				log.Printf("Ошибка записи в UDP: %v", err)
				break
			}
		}
	}
}

func main() {
	flag.Parse()
	http.HandleFunc("/audio", serveWs)
	log.Printf("Сервер запускается на %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
