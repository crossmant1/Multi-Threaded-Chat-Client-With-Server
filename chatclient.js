const net = require('net');
const readline = require('readline');
const readlineSync = require('readline-sync'); 
let username;
let password;
let lastServerResponse = null;
let rl;

// if the port number is not the right length on nonexistext, an error is thrown
if (process.argv.length != 4) {
    console.log(`Usage: node ${process.argv[1]} <host> <port>`);
    process.exit(1);
}

const host = process.argv[2];
const port = process.argv[3];

//verifies that the IP address and port length are the right size
if (host.length > 253 || port.length > 5) {
    console.log(`Invalid host or port. Try again!\nUsage: node ${process.argv[1]} <port>`);
    process.exit(1);
}
//creates the socket for the connected user.
const client = new net.Socket();
console.log("Simple telnet.js developed by Thomas Crossman, SecAD");
console.log(`Connecting to: ${host}:${port}`);

rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout,
    prompt: ''
});

client.connect(port, host, connected);

function connected() {
    console.log(`Connected to: ${client.remoteAddress}:${client.remotePort}`);
    loginPrompt();//starts the login process right after connecting to the server
    startMessageListener(); //looks for incoming messages
}

//persistent listener for incoming messages
function startMessageListener() {
    client.on('data', (data) => {
        const message = data.toString().trim();
        //to filter server and chat messages
        if (!message.includes("Authentication Successful") &&
            !message.includes("Incorrect Username or Password") &&
            !message.includes("Message sent successfully") &&
            !message.includes("User not found") &&
            !message.includes("Error") &&
            !message.includes("Disconnected from server") &&
            !message.startsWith("(")) {
            console.log(`\n[Incoming Message] ${message}`);
            rl.prompt();

        } else {
            lastServerResponse = data; // Store response for specific actions
        }
    });
}
// if there is no server response then the user is not authentificated
function checkAuthentification() {
    if (!lastServerResponse) {
        return false;
    }
    const response = lastServerResponse.toString().trim();//converts the response to a string and removes whitespace
    if (response.includes("Incorrect Username or Password")) {//checks what the server response to determine if the user is authentificated
        console.log("Message from Server: Incorrect Username or Password");
        return false;
    }
    if (response.includes("Authentication Successful")) {//if it says this, then the user is authentificated
        return true;
    }
    return false;// if none of these, then there is another issue so the default response is false
}

function loginPrompt() {
    rl.question('Username: ', (inputUsername) => {//uses readline to get username
        if (!inputValidation(inputUsername)) {
            console.log("Username must be at least 5 characters and contain no spaces. Try again.");
            return loginPrompt();
        }
        username = inputUsername;

        
        password = readlineSync.question('Password: ', { hideEchoBack: true });//swtiches to readlineSync for password to mask it
        if (!inputValidation(password)) {
            console.log("Password must be at least 5 characters and contain no spaces. Try again.");
            return loginPrompt();
        }

        const login = `{"username":"${username}","password":"${password}"}`;//creates JSON string
        client.write(login + '\n');

        lastServerResponse = null;
        client.once('data', () => {
            const authenticated = checkAuthentification();//checks if the server has authentificated the credentials
            if (!authenticated) {//if not, then the user is prompted to try again

                rl.close();//closes and reinitalizes readline for it to start taking in responses again, readlineSync was getting in the way
                rl = readline.createInterface({ 
                input: process.stdin,
                output: process.stdout,
                prompt: ''
            });

            loginPrompt();//if authentificated is false, the user is prompted to reenter their credentials

            } else {
                console.log("Logged in successfully!");
                rl.close(); //closes and reinitalizes readline for it to start taking in responses again, readlineSync was getting in the way
                rl = readline.createInterface({ input: process.stdin,
                output: process.stdout, 
                prompt: '' 
            });
                menuPrompt();//sends the user to the options 
            }
        });
    });
}

function inputValidation(credential) {// checks the credentials to ensure they are longer than five and do not include any whitespace
    if (credential.length < 5 || credential.includes(" ") || credential.length > 1000) {
        return false;
    }
    return true;
}

function menuPrompt() {
    console.log("Type 1-4 to select an option:");
    console.log("1. Send a public message");
    console.log("2. Send a private message");
    console.log("3. View a list of connected users");
    console.log("4. Disconnect from the server");
    rl.question('Enter choice (1-4): ', (choice) => {
        choice = choice.trim();//gathers the choice from the user
        if (!["1", "2", "3", "4"].includes(choice)) {//makes sure the choice is 1, 2, 3, or 4
            console.log("Invalid choice. Please enter 1-4.");
            return menuPrompt();//recalls the menu if a invalid response is entered
        }

        switch (choice) {
            case "1":
                sendPublicMessage();
                break;
            case "2":
                sendPrivateMessage();
                break;
            case "3":
                listUsers();
                break;
            case "4":
                disconnect();
                break;
        }
    });
}

function sendPublicMessage() {
    rl.question('Enter public message: ', (message) => {
        message = message.trim();//gathers the message
        if (message.length === 0 || message.length > 1000) {//makes sure the message is reasonable
            console.log("Public message cannot be empty or exceed 1000 characters.");
            return sendPublicMessage();
        }

        const data = JSON.stringify({ option: "1", message: message });//creates the JSON string with the number identifier and message
        client.write(data + '\n');//sends it to the server

        lastServerResponse = null;//resets the server response
        client.once('data', (data) => {//receives the server response
            const response = data.toString().trim();
            console.log(response);//prints server response
            if (response.includes("Error")) {
                console.log("An error occurred. Please try again.");
                sendPublicMessage();//if there is an error, it prompts the user to start over
            } else {
                menuPrompt();//if not, it starts back at the top of the function
            }
        });
    });
}

function sendPrivateMessage() {
    rl.question('Enter recipient username: ', (recipient) => {//gathers the username to send the message to
        recipient = recipient.trim();
        if (!inputValidation(recipient)) {//ensures the username could be valid
            console.log("Recipient username must be at least 5 characters and contain no spaces. Try again.");
            return sendPrivateMessage();
        }

        rl.question('Enter private message: ', (message) => {//gathers the message
            message = message.trim();
            if (message.length === 0 || message.length > 1000) {
                console.log("Private message cannot be empty or exceed 1000 characters.");
                return sendPrivateMessage();
            }

            const data = JSON.stringify({ option: "2", recipient: recipient, message: message });// concatenates the JSON string
            client.write(data + '\n');

            lastServerResponse = null;
            client.once('data', (data) => {
                const response = data.toString().trim();
                console.log(response);
                if (response.includes("User not found") || response.includes("Error")) {
                    console.log("An error occurred. Please try again.");
                    sendPrivateMessage();
                } else {
                    menuPrompt();
                }
            });
        });
    });
}

function listUsers() {
    const data = JSON.stringify({ option: "3" });//no input for this one, immediately creates the JSON format
    client.write(data + '\n');

    lastServerResponse = null;
    client.once('data', (data) => {
        const response = data.toString().trim();
        console.log(response);
        menuPrompt();
    });
}

function disconnect() {
    const data = JSON.stringify({ option: "4" });
    client.write(data + '\n');

    lastServerResponse = null;
    client.once('data', (data) => {
        console.log(data.toString().trim());
        client.destroy();//disconnects the user
        process.exit(0);//terminates the program
    });
}

client.on("error", (err) => {//for any extraneous errors, exits program
    console.log("Error: " + err.message);
    process.exit(2);
});

client.on("close", () => {//checks for close, then disconnects user by terminating program
    console.log("Connection has been disconnected");
    rl.close();
    process.exit(3);
});

