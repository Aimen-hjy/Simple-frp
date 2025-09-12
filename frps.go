package main

import (
	"io"
	"log"
	"net"
)

type Server struct {
	publicPort, frpcPort string
	clientConn           net.Conn
}

func (server *Server) Start() {
	go server.StartClientListener()
	server.StartUserListener()
}
func (server *Server) StartClientListener() {
	listener, err := net.Listen("tcp", ":"+server.frpcPort)
	if err != nil {
		log.Fatal("Client listener start failed:", err)
	}
	defer listener.Close()
	log.Println("Client listener started on port", server.frpcPort)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept client connection:", err)
			continue
		}
		go server.ClientHandler(conn)
	}
}
func (server *Server) StartUserListener() {
	listener, err := net.Listen("tcp", ":"+server.publicPort)
	if err != nil {
		log.Fatal("User listener start failed:", err)
	}
	defer listener.Close()
	log.Println("User listener started on port", server.publicPort)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept user connection:", err)
			continue
		}
		go server.UserHandler(conn)
	}
}
func (server *Server) UserHandler(conn net.Conn) {
	UserAddr := conn.RemoteAddr().String()
	log.Println("User connection from", UserAddr)
	defer conn.Close()
	if server.clientConn == nil {
		log.Println("No client connected to handle user request")
		return
	}
	log.Println("Forwarding data between user and client")
	done := make(chan bool, 2)
	go func() {
		defer func() { done <- true }()
		_, err := io.Copy(server.clientConn, conn)
		if err != nil {
			log.Println("Error forwarding data from user to client:", err)
		}
	}()
	go func() {
		defer func() { done <- true }()
		_, err := io.Copy(conn, server.clientConn)
		if err != nil {
			log.Println("Error forwarding data from client to user:", err)
		}
	}()
	<-done
	log.Println("User connection closed.")
}
func (server *Server) ClientHandler(conn net.Conn) {
	ClientAddr := conn.RemoteAddr().String()
	log.Println("Client connection from", ClientAddr)
	defer conn.Close()
	server.clientConn = conn
	defer func() {
		server.clientConn = nil
		log.Println("Client connection closed.")
	}()

	buffer := make([]byte, 1)
	for {
		_, err := conn.Read(buffer)
		if err != nil {
			log.Println("Error reading from client:", err)
			break
		}
	}
}
func main() {
	server := Server{frpcPort: "7000", publicPort: "8080"}
	server.Start()
}
