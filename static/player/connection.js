// Create WebSocket connection.
const url = new URL("./ws", location.href);
url.protocol = url.protocol.replace("http", "ws");
const conn = new WebSocket(url);

function round(value) {
  if (value != null) {
    Alpine.store("round", value);
  } else return Alpine.store("round");
}

document.addEventListener("alpine:init", () => {
  conn.onmessage = (evt) => {
    console.log("Message from server ", evt.data);
    const data = JSON.parse(evt.data);
    if (data.Name == "next") {
      round(parseInt(data.Number));
    }
  };

  // Connection opened
  conn.onopen = (event) => {
    conn.send(JSON.stringify({ Name: "message", Message: "Hello server !" }));
  };

  round(0);
});

function join() {
  return {
    isReady: false,
    toggleReady() {
      this.isReady = !this.isReady;
      conn.send(JSON.stringify({ Name: "ready", Bool: this.isReady }));
    },
  };
}

function play() {
  return {
    guess: "",
    sendGuess() {
      conn.send(
        JSON.stringify({ Name: "guess", Number: parseFloat(this.guess) }),
      );
    },
  };
}
