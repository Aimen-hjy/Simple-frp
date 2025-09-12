package main

import (
	"io"
	"log"
	"net"
	"time"
)

type Client struct {
	serverAddr string
	serverPort string
	localAddr  string
	localPort  string
}

func (client *Client) Start() {
	for {
		err := client.Connect()
		if err != nil {
			log.Printf("Error connecting to server: %v", err)
			log.Println("Retrying in 3 seconds...")
			time.Sleep(3 * time.Second)
			continue
		}
		time.Sleep(1 * time.Second)
	}
}

func (client *Client) Connect() error {
	serverConn, err := net.Dial("tcp", client.serverAddr+":"+client.serverPort)
	if err != nil {
		return err
	}
	defer serverConn.Close()
	log.Printf("Connected to server at %s:%s", client.serverAddr, client.serverPort)

	localConn, err := net.Dial("tcp", client.localAddr+":"+client.localPort)
	if err != nil {
		return err
	}
	defer localConn.Close()
	log.Printf("Connected to local service at %s:%s", client.localAddr, client.localPort)
	log.Println("Forwarding data between server and local service")

	done := make(chan bool, 2)
	go func() {
		defer func() { done <- true }()
		_, err := io.Copy(serverConn, localConn)
		if err != nil {
			log.Println("Error forwarding data from local to server:", err)
		}
	}()
	go func() {
		defer func() { done <- true }()
		_, err := io.Copy(localConn, serverConn)
		if err != nil {
			log.Println("Error forwarding data from server to local:", err)
		}
	}()
	<-done
	return nil
}
func main() {
	client := Client{
		serverAddr: "104.214.184.154",
		serverPort: "7000",
		localAddr:  "127.0.0.1",
		localPort:  "8080",
	}
	log.Println("Starting Frp client...")
	log.Printf("Server address: %s:%s", client.serverAddr, client.serverPort)
	log.Printf("Local address: %s:%s", client.localAddr, client.localPort)
	log.Println("Starting Frp server on port 7000...")
	client.Start()
}
