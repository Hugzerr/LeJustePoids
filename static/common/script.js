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

    colorToClass: {
      red: "bg-red-500",
      green: "bg-green-500",
      blue: "bg-blue-500",
      yellow: "bg-yellow-500",
      black: "bg-black",
    },

    updateRound(round) {
      this.round = parseInt(round);
      this.state = GAME_STATES[this.round];
      console.log("state after round update:", this.state);
    },

    commonInit() {
      // Create WebSocket connection.
      const conn = new WebSocket("ws://" + location.host + this.wsEndpoint);

      conn.onmessage = (evt) => {
        const data = JSON.parse(evt.data);
        console.log("Message from server", data);
        this.handleMessage(data);
        // Debug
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
    splitAvatar(avatar) {
      return avatar.split(":");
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
          this.updateRound(data.Number);
          // Reset all ready state
          for (const player of Object.values(this.players)) {
            player.Ready = false;
            if (this.round == 1) {
              // New game
              player.Guesses = []; // Reset all guesses
            }
          }
          break;
        case "reveal": // Reveal guesses
          this.state = "reveal";
          this.players = data.Players;
          break;
        case "score": // Display leaderboard;
          this.updateRound(data.Number);
          this.players = data.Players;
          this.generateLeaderboard();
          break;
        case "ready": // Client ready or guessed
          if (data.Player) this.players[data.Message] = data.Player;
          else this.players[data.Message].Ready = data.Bool;
          this.checkAllReady();
          break;

        case "init": // Get game state
          this.playerAddr = data.Message;
          this.players = data.Players;
          this.updateRound(data.Number);
          this.checkAllReady();
          if (this.state == "guessing" && this.allReady) this.state = "reveal";
          if (this.state == "score") this.generateLeaderboard();
          break;
      }
    },
    generateLeaderboard() {
      this.leaderboard = Object.keys(this.players).sort(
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
      const revealNext = () => {
        let nextPlayerKey = playerKeys[this.revealIndex];
        this.revealPlayers[nextPlayerKey] = this.players[nextPlayerKey];
        this.revealIndex++;
      };
      revealNext();
      if (this.revealIndex < maxIndex) {
        const revealInt = setInterval(() => {
          revealNext();

          if (this.revealIndex == maxIndex) clearInterval(revealInt);
        }, 2000);
      }
    },
  };
}

function player() {
  return {
    isHost: false,
    wsEndpoint: "/ws",

    // Profile
    avatarID: "balance",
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

    avatarColor: "black",
    colors: ["black", "red", "green", "blue", "yellow"],

    init() {
      const conn = this.commonInit();

      this.sendReady = () => {
        try {
          conn.send(
            JSON.stringify({
              Name: "ready",
              Bool: true,
              Number: parseInt(this.avatarID),
              Message: `${this.name}<>${this.avatarID}:${this.avatarColor}`,
            }),
          );
        } catch (error) {
          this.debug = error;
        }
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
          this.updateRound(data.Number);
          if (this.round == -1) this.state = "lobby";
          this.guessed = false;
          break;

        case "init":
          this.updateRound(data.Number);
          if (this.round == -1) this.state = "lobby";

          this.name = data.Player.Name;
          this.guessed = data.Player.Ready;

          avatar = this.splitAvatar(data.Player.Avatar);
          this.avatarID = avatar[0];
          this.avatarColor = avatar[1];
          break;

        default:
          console.log(data);
      }
    },
  };
}

console.log(app());
