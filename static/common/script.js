// API struct
/* Data {
  Name: type of event
  Message : string value
  Number : float or int value
  Bool : boolean value
  Player : player struct
  Players : player map
} */

function app() {
  const common = {
    state: "lobby",
    round: 0,

    commonInit() {
      // Create WebSocket connection.
      const conn = new WebSocket("ws://" + location.host + this.wsEndpoint);

      conn.onmessage = (evt) => {
        const data = JSON.parse(evt.data);
        console.log("Message from server", data);
        if (data.Name == "next") {
          this.round = parseInt(data.Number);
          if (this.isHost)
            // Reset all ready state
            for (const player of Object.values(this.players)) {
              player.Ready = false;
              if (this.round == 1) {
                // New game
                player.Guesses = [];
              }
            }
          else {
            this.guessed = false;
          }
          if (this.round == 4) this.state = "weighing";
          else this.state = "guessing";
        } else this.handleMessage(data);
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
      return conn;
    },
  };
  if (
    (location.hostname == "localhost" ||
      location.hostname == "127.0.0.1" ||
      location.pathname.includes("/host")) &&
    !location.pathname.includes("/player")
  )
    return Object.assign(host(), common);
  else return Object.assign(player(), common);

  return {
    state: "lobby",
    isHost:
      location.hostname == "localhost" ||
      location.hostname == "127.0.0.1" ||
      location.pathname.includes("/host"),
    // || location.pathname.includes("/common") // For debug

    // Host
    allReady: false,
    players: {},
    leaderboard: [],

    // Common
    round: 0,

    // Player
    avatarID: -1,
    name: "",
    guess: {
      value: "",
      unit: "g",
    },
    openModal: false,
    hasValue: false,

    init() {
      // Create WebSocket connection.
      const conn = new WebSocket(
        "ws://" + location.host + (this.isHost ? "/host" : "") + "/ws",
      );

      conn.onmessage = (evt) => {
        const data = JSON.parse(evt.data);
        console.log("Message from server", data);
        switch (data.Name) {
          // Common
          case "next": // Advanced to next round
            this.round = parseInt(data.Number);
            if (this.isHost)
              // Reset all ready state
              for (const player of Object.values(this.players)) {
                player.Ready = false;
                if (this.round == 1) {
                  // New game
                  player.Guesses = [];
                }
              }
            if (this.round == 4) this.state = "weighing";
            else this.state = "guessing";
            break;

          // Host
          case "open": // Client connected
            this.players[data.Player.ID] = data.Player;
            break;
          case "close": // Client disconnected
            delete this.players[data.Message];
            break;
          case "reveal":
            this.state = "reveal";
            this.players = data.Players;
            break;
          case "score":
            this.state = "score";
            this.round = data.Number;
            this.players = data.Players;
            this.generateLeaderBoard();
            break;
          case "ready": // Client ready or guessed
            if (data.Player) this.players[data.Message] = data.Player;
            else this.players[data.Message].Ready = data.Bool;
            if (this.isHost) this.checkAllReady();
            break;

          case "init": // Get game state
            this.players = data.Players;
            this.round = parseInt(data.Number);
            this.state = GAME_STATES[this.round];
            if (this.isHost) this.checkAllReady();
            if (this.state == "guessing" && this.allReady)
              this.state = "reveal";
            if (this.state == "score") this.generateLeaderBoard();
            break;

          // Player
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

      this.sendReady = () => {
        conn.send(
          JSON.stringify({
            Name: "ready",
            Bool: true,
            Number: parseInt(this.avatarID),
            Message: this.name,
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
        this.guess.value = "";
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
    generateLeaderBoard() {
      this.leaderboard = Object.keys(this.players);
      this.leaderboard.sort(
        // Sort by scores in descending order
        (p1, p2) => this.players[p2].Score - this.players[p1].Score,
      );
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

const GAME_STATES = [
  "lobby",
  "guessing",
  "guessing",
  "guessing",
  "weighing",
  "score",
];

function host() {
  return {
    isHost: true,
    wsEndpoint: "/host/ws",
    allReady: false,
    players: {},
    leaderboard: [],
    input: {
      value: "",
      unit: "g",
    },
    init() {
      const conn = this.commonInit();

      this.sendWeight = () => {
        conn.send(
          JSON.stringify({
            Name: "weigh",
            Number: parseFloat(this.input.value) * unitConv[this.input.unit],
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
    handleMessage(data) {
      switch (data.Name) {
        case "open": // Client connected
          this.players[data.Player.ID] = data.Player;
          break;
        case "close": // Client disconnected
          delete this.players[data.Message];
          break;
        case "next": // Advanced to next round
          this.round = parseInt(data.Number);
          // Reset all ready state
          for (const player of Object.values(this.players)) {
            player.Ready = false;
            if (this.round == 1) {
              // New game
              player.Guesses = [];
            }
          }
          if (this.round == 4) this.state = "weighing";
          else this.state = "guessing";
          break;
        case "reveal": // Reveal guesses
          this.state = "reveal";
          this.players = data.Players;
          break;
        case "score": // Display leaderboard
          this.state = "score";
          this.round = data.Number;
          this.players = data.Players;
          this.generateLeaderBoard();
          break;
        case "ready": // Client ready or guessed
          if (data.Player) this.players[data.Message] = data.Player;
          else this.players[data.Message].Ready = data.Bool;
          if (this.isHost) this.checkAllReady();
          break;

        case "init": // Get game state
          this.players = data.Players;
          this.round = parseInt(data.Number);
          this.state = GAME_STATES[this.round];
          if (this.isHost) this.checkAllReady();
          if (this.state == "guessing" && this.allReady) this.state = "reveal";
          if (this.state == "score") this.generateLeaderBoard();
          break;
      }
    },

    generateLeaderBoard() {
      this.leaderboard = Object.keys(this.players);
      this.leaderboard.sort(
        // Sort by scores in descending order
        (p1, p2) => this.players[p2].Score - this.players[p1].Score,
      );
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

function player() {
  return {
    isHost: false,
    wsEndpoint: "/ws",

    // Profile
    avatarID: -1,
    name: "Michel",

    // Guess form
    guess: {
      value: "",
      unit: "g",
    },
    hasValue: false,
    openModal: false,
    openSelection: false,

    guessed: false,

    init() {
      const conn = this.commonInit();

      this.sendReady = () => {
        conn.send(
          JSON.stringify({
            Name: "ready",
            Bool: true,
            Number: parseInt(this.avatarID),
            Message: this.name,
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
        this.guess.value = "";
        this.hasValue = false;
        this.guessed = true;
      };
    },
    handleMessage(data) {
      switch (data.Name) {
        case "next":
          this.round = parseInt(data.Number);
          this.guessed = false;
          if (this.round == 4) this.state = "weighing";
          else this.state = "guessing";
          break;
      }
    },
  };
}

console.log(app());
