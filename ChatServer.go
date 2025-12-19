package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

var mu sync.Mutex//mutex for data locking

var allClient_conns = make(map[net.Conn]string)
const BUFFERSIZE int = 1024
var newclient = make(chan net.Conn)
var lostclient = make(chan net.Conn)
var allLoggedIn_conns = make(map[net.Conn]interface{})

type User struct {
	Username string
	Password string
}

type Request struct {
	Option	string `json:"option"`
	Recipient string `json:"recipient,omitempty"`
	Message   string `json:"message,omitempty"`
}

func main() {
	if len(os.Args) != 2 {
    	fmt.Println("Usage:", os.Args[0], "<port>")
    	os.Exit(0)
	}
	port := os.Args[1]
	if len(port) > 5 {
    	fmt.Println("Invalid port value. Try again!")
    	os.Exit(1)
	}
	server, err := net.Listen("tcp", ":"+port)
	if err != nil {
    	fmt.Println("Cannot listen on port '" + port + "'!")
    	os.Exit(2)
	}
	fmt.Println("EchoServer in GoLang developed by Dr. Phu Phung, SecAD, revised by Thomas Crossman")
	fmt.Println("EchoServer is listening on port '" + port + "' ...")

	go func() {
    	for {
        	client_conn, _ := server.Accept()
        	newclient <- client_conn
    	}
	}()

	for {
    	select {
    	case client_conn := <-newclient:
        	mu.Lock()//these mu.Lock() and mu.Unlock() are placed around to lock variables, maps, etc that could be suseptible to data races
        	allClient_conns[client_conn] = client_conn.RemoteAddr().String()
        	mu.Unlock()
        	welcomemessage := fmt.Sprintf("A new client '%s' connected!\n# of connected clients: %d\n", client_conn.RemoteAddr().String(), len(allClient_conns))
        	fmt.Println(welcomemessage)
        	sendtoAll([]byte(welcomemessage))
        	go client_goroutine(client_conn)
    	case client_conn := <-lostclient:
        	mu.Lock()
        	addr := allClient_conns[client_conn]
        	delete(allClient_conns, client_conn)
        	if _, exists := allLoggedIn_conns[client_conn]; exists {
            	delete(allLoggedIn_conns, client_conn)
        	}
        	mu.Unlock()
        	byemessage := fmt.Sprintf("Client '%s' is DISCONNECTED!\n# of connected clients: %d\n", addr, len(allClient_conns))
        	fmt.Println(byemessage)
        	sendtoAll([]byte(byemessage))
    	}
	}
}
//beginning of code heavily modified/created my me

func client_goroutine(client_conn net.Conn) {
	var buffer [BUFFERSIZE]byte
	var username, password string //creates the username and password variables

	for {
    	byte_received, read_err := client_conn.Read(buffer[0:])
    	if read_err != nil {
        	fmt.Println("Error in receiving...")
        	lostclient <- client_conn //disconnects client
        	return
    	}

    	clientdata := buffer[0:byte_received]//gets the data from the client
    	var err error
    	username, password, err = checkLogin(clientdata)//takes the username and password and sends it to be verified by checkLogin
    	if err != nil {//if err has something in it, then that means the user is not authentificated
        	failureMessage := fmt.Sprintf("Incorrect Username or Password. Try Again.\n")
        	sendto(client_conn, []byte(failureMessage))
        	continue//sends user back to top of for loop
    	}
    	break // if 'if' condition does not evaluate to true, then the for loop is broken and the user progresses to send and receive messages
	}

	sendto(client_conn, []byte("Authentication Successful. You can now send and receive messages.\n"))
	mu.Lock()
	if _, exists := allLoggedIn_conns[client_conn]; !exists {//checks to see if the user is already connected and exists in the map
    	allLoggedIn_conns[client_conn] = User{Username: username, Password: password}//adds the client connection to the map
    	fmt.Println("DEBUG- user added:", username)
	}
	mu.Unlock()

	for {
    	byte_received, read_err := client_conn.Read(buffer[0:])
    	if read_err != nil {//if there is an error it will disconnect the user
        	fmt.Println("Error in receiving...")
        	lostclient <- client_conn
        	return
    	}

    	data := buffer[0:byte_received]//puts data from the client into a buffer
    	var request Request
    	err := json.Unmarshal(data, &request)//takes data from the client and converts it to JSON formate 
    	if err != nil {
        	sendto(client_conn, []byte("Error: Invalid JSON format.\n"))
        	continue//restarts the loop if the data cannot be formed to JSON
    	}

    	fmt.Println("Received request:", request)

    	switch request.Option {//creates a switch to handle each case: 1, 2, 3, 4
    	case "1":
        	if request.Message == "" {
            	sendto(client_conn, []byte("Error: Message cannot be empty.\n"))
        	} else {
            	sendtoAll([]byte(fmt.Sprintf("%s: %s\n", getUsername(client_conn), request.Message)))//sends the public message to all authentificated users
            	sendto(client_conn, []byte("Message sent successfully.\n"))
        	}
    	case "2":
        	if request.Recipient == "" || request.Message == "" {
            	sendto(client_conn, []byte("Error: Recipient and message cannot be empty.\n"))//ensures the recipient and message is filled
        	} else {
            	var targetConn net.Conn//declares a network interface
            	mu.Lock()
            	for conn, user := range allLoggedIn_conns {//loops through all authentificated cliengs
                	if u, ok := user.(User); ok && u.Username == request.Recipient {//checks for the requested user
                    	targetConn = conn//assigns the recipient to targetConn
                    	break//breaks the for loop
                	}
            	}
            	mu.Unlock()
            	if targetConn == nil {
                	sendto(client_conn, []byte("User not found.\n"))
            	} else {
                	sendto(targetConn, []byte(fmt.Sprintf("Private from %s: %s\n", getUsername(client_conn), request.Message)))//sends the message to the recipient
                	sendto(client_conn, []byte("Message sent successfully.\n"))//informs the sender the message was sent
            	}
        	}
    	case "3":
        	displayConnectedUsers(client_conn)//calls the function to display the connected users. 
    	case "4":
        	sendto(client_conn, []byte("Disconnected from server.\n"))
        	disconnect(client_conn)
        	return
    	default:
        	sendto(client_conn, []byte("Error: Invalid option.\n"))//throws an error if a number 1-4 is not entered
    	}
	}
}

func sendto(client_conn net.Conn, data []byte) {//function to send data to a specific client
	_, write_err := client_conn.Write(data)
	if write_err != nil {
    	fmt.Println("Error in sending...")
    	return
	}
}

func checkLogin(data []byte) (string, string, error) {//function to check the login data is in correct JSON format and calls the function to verify the credentals
	type Account struct {
    	Username string `json:"username"`
    	Password string `json:"password"`
	}
	var account Account
	err := json.Unmarshal(data, &account)
	if err != nil {
    	return "", "", fmt.Errorf("JSON parsing error: %v", err)
	}
	if account.Username == "" || account.Password == "" {//occurs if improper JSON format is passed
    	return "", "", fmt.Errorf(`[Bad Login] Expected: {"Username":"...", "Password":"..."}`)
	}
	if !checkAccount(account.Username, account.Password) {//runs checkAccount to see if the username and pasword match to one hard-coded
    	return "", "", fmt.Errorf("authentication failed")
	}
	return account.Username, account.Password, nil
}

func checkAccount(username string, password string) bool {//contains the hard-coded usernames and passwords. VERY bad for actual programs
	if username == "tester" && password == "easypass" {
    	return true
	}
	if username == "person1" && password == "potato" {
    	return true
	}
	if username == "aClient" && password == "password" {
    	return true
	}
	return false
}

func sendtoAll(data []byte) {//function to send data to all authentificated clients
	mu.Lock()
	connections := make([]net.Conn, 0, len(allClient_conns))
	for conn := range allClient_conns {
    	connections = append(connections, conn)
	}
	mu.Unlock()
	for _, conn := range connections {
    	_, write_err := conn.Write(data)
    	if write_err != nil {
        	fmt.Println("Error in sending to", conn.RemoteAddr().String(), ":", write_err)
    	}
	}
	fmt.Println("Broadcasted data:", string(data))
}

func displayConnectedUsers(client_conn net.Conn) {
	mu.Lock()
	users := make([]string, 0, len(allLoggedIn_conns))//creates a list of users
	for _, user := range allLoggedIn_conns {//runs through all the connected users
    	if u, ok := user.(User); ok {
        	users = append(users, u.Username)//adds them to the list 
    	}
	}
	mu.Unlock()
	var userList strings.Builder//declares the list to be printed
	userList.WriteByte('(')
	if len(users) == 0 {
    	userList.WriteString("none")
	} else {
    	first := true
    	for _, username := range users {
        	if !first {
            	userList.WriteString(", ")
        	}
        	userList.WriteString(username)
        	first = false
    	}
	}
	userList.WriteByte(')')
	userList.WriteByte('\n')
	sendto(client_conn, []byte(userList.String()))//sends it to the client
}

func disconnect(client_conn net.Conn) {//disconnects the user
	lostclient <- client_conn
}

func getUsername(client_conn net.Conn) string {
	mu.Lock()
	defer mu.Unlock()
	if user, exists := allLoggedIn_conns[client_conn]; exists {//looks for the user to see if it exists
    	if u, ok := user.(User); ok {
        	return u.Username
    	}
	}
	return "Unknown username"
}



