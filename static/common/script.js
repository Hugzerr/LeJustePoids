function app() {
  return {
    state: "lobby",
    isHost:
      location.pathname.includes("/host") ||
      location.pathname.includes("/common"), // For debug
    players: {},
    round: 0,
    allReady: false,
    guess: {
      value: "",
      unit: "g",
    },
    openModal: false,
    init() {
      // Create WebSocket connection.
      const conn = new WebSocket(
        "ws://localhost:" + location.port + "/host/ws", //TODO use current path to connect to ws (host ot player)
      );

      conn.onmessage = (evt) => {
        const data = JSON.parse(evt.data);
        console.log("Message from server", data);
        switch (data.Name) {
          case "open": // Client connected
            this.players[data.Player.ID] = data.Player;
            break;

          case "ready": // Client ready or guessed
            this.players[data.Message].Ready = data.Bool;
            if (this.isHost) this.checkAllReady();
            break;

          case "close": // Client disconnected
            delete this.players[data.Message];
            break;

          case "reveal":
            this.state = "reveal";
            this.players = data.Players;
            break;

          case "next": // Advanced to next round
            this.round = parseInt(data.Number);
            // Reset all ready state
            for (const player of Object.values(this.players)) {
              player.Ready = false;
            }
            if (this.round == 4) this.state = "weighing";
            else this.state = "guessing";
            break;

          case "score":
            this.state = "score";
            this.players = data.Players;
            break;

          case "init": // Get game state
            this.players = data.Players;
            this.round = parseInt(data.Number);
            this.state = GAME_STATES[this.round];
            if (this.isHost) this.checkAllReady();
            if (this.state == "guessing" && this.allReady)
              this.state = "reveal";
            break;
        }
        console.log(this);
      };

      // Connection opened
      conn.onopen = (event) => {
        conn.send(
          JSON.stringify({
            Name: "message",
            Message: "Hello server from host !",
          }),
        );
      };

      this.sendGuess = () => {
        this.openModal = false;
        conn.send(
          JSON.stringify({
            Name: "guess",
            Number: parseFloat(this.guess.value) * unitConv[this.guess.unit],
          }),
        );
      };
      this.sendWeight = () => {
        conn.send(
          JSON.stringify({
            Name: "weigh",
            Number: parseFloat(this.guess.value) * unitConv[this.guess.unit],
          }),
        );
      };

      this.nextRound = () => {
        conn.send(
          JSON.stringify({
            Name: "next",
            Number: this.round + 1,
          }),
        );
      };
    },
    checkAllReady() {
      this.allReady = this.hasPlayers;
      for (const player of Object.values(this.players)) {
        if (!player.Ready) {
          this.allReady = false;
          break;
        }
      }
    },
    get hasPlayers() {
      return Object.keys(this.players).length > 0;
    },
    hasValue: false,
    get playerCount() {
      return Object.keys(this.players).length;
    },

    // Reveal
    revealIndex: 0,
    revealPlayers: {},
    // Start timer to show player's answer one at a time
    reveal() {
      if (this.playerCount == 0) return;

      this.revealIndex = 0;
      this.revealPlayers = {};
      const playerKeys = Object.keys(this.players);
      const maxIndex = playerKeys.length;
      const revealInt = setInterval(() => {
        this.revealPlayers[playerKeys[this.revealIndex]] =
          this.players[playerKeys[this.revealIndex]];
        this.revealIndex++;

        if (this.revealIndex == maxIndex) clearInterval(revealInt);
      }, 2000);
    },
  };
}

const unitConv = {
  g: 1,
  kg: 1000,
};

const GAME_STATES = ["lobby", "guessing", "guessing", "guessing", "weighing"];
