Multithreaded Chat Client with Server
- Includes a chat server to handle incoming requests from clients and send messages to the correct places.
- Multiple chat clients can connect to the server without risk of data races.
- Mutex Locks ensure access to critical sections is limited.
- Clients are asynchronous and non-blocking for smooth chatting. 
