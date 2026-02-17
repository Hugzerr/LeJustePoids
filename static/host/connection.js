// Create WebSocket connection.
const conn = new WebSocket("ws://localhost:" + location.port + "/host/ws");

function players(value) {
  if (value != null) {
    Alpine.store("players", value);
  } else return Alpine.store("players");
}

document.addEventListener("alpine:init", () => {
  conn.onmessage = (evt) => {
    const data = JSON.parse(evt.data);
    console.log("Message from server ", data);
    switch (data.Name) {
      case "open":
        console.log("open received");
        players()[data.Player.ID] = data.Player;
        break;

      case "ready":
        players()[data.Message].Ready = data.Bool;
        break;

      case "close":
        delete players()[data.Message];
        break;

      case "next":
        Alpine.store("round", parseInt(data.Number));
        // Reset all ready state
        for (const player of Object.values(players())) {
          player.Ready = false;
          break;
        }
      case "init":
        players(data.Players);
        Alpine.store("round", parseInt(data.Number));
        break;
    }
  };

  // Connection opened
  conn.onopen = (event) => {
    conn.send(
      JSON.stringify({ Name: "message", Message: "Hello server from host !" }),
    );
  };
});
