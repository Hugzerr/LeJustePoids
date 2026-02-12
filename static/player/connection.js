// Create WebSocket connection.
const url = new URL("./ws", location.href);
url.protocol = url.protocol.replace("http", "ws");
const conn = new WebSocket(url);

conn.onmessage = (evt) => console.log("Message from server ", evt.data);

// Connection opened
conn.onopen = (event) => {
  conn.send(JSON.stringify("Hello Server!"));
};
