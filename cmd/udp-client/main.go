package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("udp4", "127.0.0.1:9000")
	if err!=nil {
		fmt.Println("Client failed to start... ")
		return
	}
	defer conn.Close()

	fmt.Println(conn.LocalAddr())
	fmt.Println(conn.RemoteAddr())

	var msg = "Sup Server"
	n, err := conn.Write([]byte(msg))
	
	if err!=nil {
		fmt.Println("Client failed to send message... " )
	}
	fmt.Println("Sent to Server: ", n, "bytes")

	buf := make([]byte, 1024)
	m, err := conn.Read(buf)

	fmt.Println("Received from Server: ", string(buf[0:m]))
}
