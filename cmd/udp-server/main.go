package main

import ( 
	"fmt"
	"net"
)

func main() {
	conn, err := net.ListenPacket("udp4", "127.0.0.1:9000")
		if err != nil {
			fmt.Println("Failed to Start the Server")
			return
		}
		fmt.Println("UDP Server listening on:", conn.LocalAddr())
		defer conn.Close()
}
