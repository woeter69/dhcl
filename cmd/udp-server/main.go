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

		buf := make([]byte, 1024)
		n, addr, err := conn.ReadFrom(buf)
		fmt.Println(addr)
		fmt.Println(string(buf[0:n]))
		
		msg := string(buf[:n])
		written, err := conn.WriteTo([]byte(msg), addr)
		fmt.Println("Sent", written, "bytes")
}
