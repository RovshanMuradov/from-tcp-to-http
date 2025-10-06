package main

import (
	"bufio"
	"log"
	"net"
	"os"
)

func main() {

	// Резолвим адресс сервера
	udpAddr, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Fatal("resolve error:", err)
	}

	// Подключаемся (nil = любой локальный адрес)
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		log.Fatal("dial error", err)
	}
	defer conn.Close()

	// Читалка из stdin
	reader := bufio.NewReader(os.Stdin)
	for {
		print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Println("read error:", err)
			continue
		}

		_, err = conn.Write([]byte(line))
		if err != nil {
			log.Println("write error:", err)
		}
	}
}
