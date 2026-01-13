package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"strings"
)

const (
	discoveryPort = 30000
	workspaceN    = 5
)

func main() {
	//serverIP := discoverServerIP()
	serverIP := "127.0.0.1"
	fmt.Println("Server IP:", serverIP)

	port := 20000 + workspaceN

	//Create UDP receive socket
	rx, _ := net.ListenUDP("udp4", &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: port,
	})
	defer rx.Close()

	//Create UDP send socket
	tx, _ := net.ListenUDP("udp4", nil)
	defer tx.Close()

	//Define server destination address
	dst := &net.UDPAddr{
		IP:   net.ParseIP(serverIP),
		Port: port,
	}

	//Receive replies
	go func() {
		buf := make([]byte, 2048)
		for {
			n, _, _ := rx.ReadFromUDP(buf)
			fmt.Println(string(buf[:n]))
		}
	}()

	//Send stdin
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) != "" {
			tx.WriteToUDP([]byte(line), dst)
		}
	}
}

func discoverServerIP() string {
	//Create discovery socket
	conn, _ := net.ListenUDP("udp4", &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: discoveryPort,
	})
	defer conn.Close()

	buf := make([]byte, 256)
	for {
		n, _, _ := conn.ReadFromUDP(buf)
		s := strings.TrimSpace(string(bytes.TrimRight(buf[:n], "\x00\r\n")))
		if net.ParseIP(s) != nil {
			return s
		}
	}
}
