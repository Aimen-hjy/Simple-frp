package main

import (
	"log"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "20.255.156.175:7000")
	if err != nil {
		log.Fatal("Connect failed:", err)
	}
	defer conn.Close()
	log.Println("Connected to server on port 7000")

	select {} // 保持连接，不退出
}
