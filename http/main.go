package main

import (
	"fmt"
	"syscall"
)

func main() {
	socketFileDescriptor, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, syscall.IPPROTO_TCP)
	if err != nil {
		fmt.Printf("Error creating socket: %v\n", err)
		return
	}

	fmt.Printf("Socket created successfully! File descriptor: %d\n", socketFileDescriptor)

	address := syscall.SockaddrInet4{
		Port: 5173,
		Addr: [4]byte{0, 0, 0, 0},
	}
	err = syscall.Bind(socketFileDescriptor, &address)

	if err != nil {
		fmt.Printf("Error while binding the address to the socket")
	}

	err = syscall.Listen(socketFileDescriptor, 128)

	if err != nil {
		fmt.Printf("Error while starting listening session")
	}

	for {
		fmt.Println("Waiting for connection...")
		connectionFileDescriptor, clientAddress, err := syscall.Accept(socketFileDescriptor)
		if err != nil {
			fmt.Printf("Error accepting: %v\n", err)
			continue
		}

		inet4, ok := clientAddress.(*syscall.SockaddrInet4)
		if ok {
			fmt.Printf("Client connected from %d.%d.%d.%d:%d\n",
				inet4.Addr[0], inet4.Addr[1], inet4.Addr[2], inet4.Addr[3], inet4.Port)
		}

		fmt.Printf("Connection accepted! socketFileDescriptor: %d\n", connectionFileDescriptor)

		requestBuffer := make([]byte, 1024)
		readNumberOfBytes, readErr := syscall.Read(connectionFileDescriptor, requestBuffer)

		if readErr != nil {
			fmt.Printf("Error while reading the incoming data")
			syscall.Close(socketFileDescriptor)
			return
		}

		fmt.Printf("Successfully read %v\n", readNumberOfBytes)

		responseBuffer := []byte("Hello !")

		writeNumberOfBytes, writeErr := syscall.Write(connectionFileDescriptor, responseBuffer)

		if writeErr != nil {
			fmt.Printf("Error while writing the date")
			syscall.Close(socketFileDescriptor)
			return
		}

		fmt.Printf("Successfully written %v\n", writeNumberOfBytes)

	}

	// // Log process info before closing
	// pid := os.Getpid()
	// fmt.Printf("Process ID: %d\n", pid)
	// fmt.Printf("Socket file descriptor: %d\n", socketFileDescriptor)
	// fmt.Printf("\nBefore closing, you can inspect with:\n")
	// fmt.Printf("  lsof -p %d\n", pid)

	// // Keep it open for a moment (or wait for input)
	// fmt.Println("\nPress Enter to close the socket...")
	// fmt.Scanln()

	// Close the socket
	syscall.Close(socketFileDescriptor)
}
