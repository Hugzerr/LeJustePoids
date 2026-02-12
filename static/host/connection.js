// Create WebSocket connection.
const conn = new WebSocket("ws://localhost:" + location.port + "/host/ws");

conn.onmessage = (evt) => console.log("Message from server ", evt.data);

// Connection opened
conn.onopen = (event) => {
  conn.send(JSON.stringify("Hello server from host!"));
};
