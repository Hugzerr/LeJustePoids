package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/image/draw"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

const PORT = "18206"


type Player struct{
    ID string
    Name string
    Avatar string
    Ready bool
    Guesses[3] float64
    Score int
    _conn *websocket.Conn
}

func (p *Player) resetGuesses(){
    p.Guesses = [3]float64{}
}

type DisconnectedPlayer struct{
    Player *Player
    Round int
}

func (dp *DisconnectedPlayer) canRejoin() bool{
    if roundIndex == 0 || roundIndex == 5 { // Game not started yet or already over
        log.Println("game not started")
        dp.Player.Ready = false
        return  true
    }
    if dp.Round == roundIndex || roundIndex == 1 { // Still in the same round (or first round)
        // Check if player has answered or still can because the round is not finished
        log.Println("left in this round or round 1")
        return dp.Player.Guesses[roundIndex - 1] != 0 || !AllReady()
    }
    
    if dp.Round == roundIndex - 1 { // Already in the next round
        dp.Player.Ready = false 
        log.Println("left in previous round")
        // Check if player had guessed in previous round
        return dp.Player.Guesses[roundIndex - 2] != 0
    }

    return false
}

type GameState int
const(
    Joining GameState = iota
    Guessing
    Weighing
    Over
)

type wsMsg struct{
    Name string 
    Message string 
    Number float64 
    Player *Player
    Bool bool 
    Players map[string]Player
}

// Connected players
var players = make(map[*Player]bool)
var disconnectedPlayers = make(map[string]*DisconnectedPlayer)
var waitingPlayers = make(map[string]*Player)
var hostWs *websocket.Conn

var roundIndex = 0;

var gameState = Joining

var remoteAddr string

func main() {
    c_fs := http.FileServer(http.Dir("./static/common"))
	http.Handle("/common/", http.StripPrefix("/common/", c_fs))

    
    // Player client
	http.Handle("/player/", http.StripPrefix("/player/", c_fs))
    // p_fs := http.FileServer(http.Dir("./static/player"))
	// http.Handle("/", p_fs)
    
    // Host client + Websocket
    h_fs := http.FileServer(http.Dir("./static/host"))
	http.HandleFunc("/host/", func (w http.ResponseWriter, r *http.Request)  {        
        // Same machine only
        if !isLocal(r.RemoteAddr) {
            http.Error(w, "403 Forbidden: Localhost access only", http.StatusForbidden)
            return
        }
        http.StripPrefix("/host/", h_fs).ServeHTTP(w, r)
    })
    http.HandleFunc("/ws", handlePlayerWebSocket)
    http.HandleFunc("/host/ws", handleHostWebSocket)
    
    log.Println("LAN Game Server running on :" + PORT)
    
    remoteAddr = "http://" + GetOutboundIP() + ":" + PORT
    localAddr := "http://localhost:" + PORT
    log.Println("Visit " + localAddr)
    
    // Open host webapp
    go func() {
        time.Sleep(2 * time.Second) // Wait for server ready
        // exec.Command("cmd", "/c", "start", localAddr + "/host").Run()
        }()
    
    generateQR("./static/host/linkQR.jpeg", remoteAddr)
    
    // Start server
    log.Fatal(http.ListenAndServe("0.0.0.0:" + PORT, nil))
}

func handlePlayerWebSocket(w http.ResponseWriter, r *http.Request) {
    var upgrader = websocket.Upgrader{}
    conn, _ := upgrader.Upgrade(w, r, nil)
    defer conn.Close()

    clientIP, _, _ := net.SplitHostPort(conn.RemoteAddr().String())

    log.Printf("client local addr = %v, remote addr = %v", conn.LocalAddr(), conn.RemoteAddr())

    var player *Player
    // Check if player already joined
    disconnectedPlayer, ok := disconnectedPlayers[clientIP]
    canJoin := false
    if ok { // If player was disconnected
        player = disconnectedPlayer.Player
        player._conn = conn // Replace lost connection with this one
        if disconnectedPlayer.canRejoin() {
            canJoin = true
            log.Printf("Player %s joined mid game", clientIP)
        } else { // Waitlist to join at the end of the game
            log.Printf("Player %s is waiting to join", clientIP)
            waitingPlayers[clientIP] = disconnectedPlayer.Player
        }
        delete(disconnectedPlayers, clientIP)
        log.Printf("Player %s is back", player.Name)

    } else { // New player
        player = &Player{ // Init new player
            Name:"Michel", 
            ID:fmt.Sprintf("%d", time.Now().UnixMilli()), 
            _conn:conn, 
            Avatar: "balance:black",
        }
        if roundIndex == 0 || roundIndex == 5 { // Check if game is already started
            canJoin = true
        } else { // Add to queue
            waitingPlayers[clientIP] = player
        }
    }
    
    if canJoin {
        // Add player
        players[player] = true
        conn.WriteJSON(wsMsg{Name: "init", Player: player, Number: float64(roundIndex)})
        sendHost(&wsMsg{Name: "open", Player: player})
    } else {
        conn.WriteJSON(wsMsg{Name: "init", Player: player, Number: -1}) 
    }

    conn.WriteJSON("Hello player");
    log.Println("Client from " + conn.RemoteAddr().String() + " connected")
    
    read:
    for {
        msg := fromJSON(conn)
        log.Println(msg)
        switch msg.Name{
        case "message":
            log.Printf("Message from player: %v", msg.Message)

        case "close":
            // Remove from player list + notify host
            delete(players, player)
            delete(waitingPlayers, clientIP) // In case player was in queue to come back
            sendHost(&wsMsg{Name: "close", Message: player.ID})
            break read

        case "closeError": // Player disconnected unwantingly (wait for reconnect)
            // Add to disconnected player (indentified by IP)
            disconnectedPlayers[clientIP]=&DisconnectedPlayer{Player: player, Round: roundIndex}
            delete(players, player)
            delete(waitingPlayers, clientIP)
            sendHost(&wsMsg{Name: "close", Message: player.ID})
            break read

        case "ready":
            if gameState != Joining && gameState != Over {
                log.Println("Err: nothing to be ready for")
                break
            }
            player.Ready = msg.Bool
            // TODO this bad
            profile := strings.Split(msg.Message, "<>")
            player.Name = profile[0]
            player.Avatar = profile[1]
            sendHost(&wsMsg{Name: "ready", Message: player.ID, Player: player})
        
            if gameState == Joining && AllReady()  {
                // Start game
                gameState = Guessing
                NextRound()
            }

        case "guess":
            // Check that they can guess
            if roundIndex == 0 {
                log.Println("Err: now is not the time to guess")
                break
            }
            if player.Ready {
                log.Println("Err: player already guessed")
                break
            }
            player.Guesses[roundIndex-1]=msg.Number
            player.Ready = true
            sendHost(&wsMsg{Name: "ready", Message: player.ID, Bool: player.Ready})

            if AllReady() {
                // Send all guesses for reveal
                sendHost(&wsMsg{Name: "reveal", Players: sendPlayers()})
            }
            
        case "serverError":
            log.Printf("Server error: %v", msg)
        default:
            conn.WriteJSON(msg)
        }
    }

    log.Printf("player %s disconnected", player.Name)
}
        
func handleHostWebSocket(w http.ResponseWriter, r *http.Request) {
    var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return isLocal(r.RemoteAddr)}}
    conn, _ := upgrader.Upgrade(w, r, nil)
    defer conn.Close()

    log.Println("Host from " + conn.RemoteAddr().String() + " connected")
    
    hostWs = conn

    // Send already connected players to host UI
    conn.WriteJSON(wsMsg{Name: "init", Players: sendPlayers(), Number: float64(roundIndex), Message: remoteAddr});

    read:
    for {
        msg := fromJSON(conn)
        switch msg.Name{
        case "message":
            log.Printf("Message from host: %v", msg.Message)

        case "close":
            break read

        case "next":
            // Safety check
            if roundIndex != int(msg.Number) - 1 {
                log.Println("Er: Can not proceed to next round : mismatch between client and server round number")
                break
            }
            NextRound()
            if roundIndex == 4 {
                gameState = Weighing
            }
            
        case "weigh":
            if roundIndex != 4 {
                log.Println("Err: was not expecting that")
                break
            }
            roundIndex++
            gameState = Over

            CalculatePoints(msg.Number)
            // Send scores to host (after updating player list)
            // TODO broadcast scores
            
            // Manage disconnected players
            for _, wp := range waitingPlayers {
                // Add players in queue for next game
                wp.resetGuesses()
                wp.Ready = false
                players[wp]=true
            }
            waitingPlayers = make(map[string]*Player)
            for _, dp := range disconnectedPlayers {
                // Won't be able to join mid game if reconnected
                dp.Round = -1
            }
            
            conn.WriteJSON(wsMsg{Name: "score", Players: sendPlayers(), Number: float64(roundIndex)})
            broadcast(&wsMsg{Name: "next", Number: float64(roundIndex)}, nil)

        case "serverError":
            log.Printf("Server error: %v", msg)

        default: // Echo message
            conn.WriteJSON(msg)
        }
    }

    log.Println("Host disconnected")
}


func GetOutboundIP() string {
    // Send mock request
    conn, err := net.Dial("udp", "9.9.9.9:9")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    // Get outbound address:port
    localAddr := conn.LocalAddr().String()
    ip,_,_ := net.SplitHostPort(localAddr)

    return ip
}

func generateQR(name string, content string){
    qrc, err := qrcode.New(content)
        if err != nil {
            panic(err)
        }

        input, _ := os.Open("scale.png")
        defer input.Close()

        // Decode the image (from PNG to image.Image):
        src, _ := png.Decode(input)

        var ratio float64 = float64(src.Bounds().Max.Y) / float64(src.Bounds().Max.X)
        // Set the expected size that you want:
        dst := image.NewRGBA(image.Rect(0, 0, 96, int(math.Round(96 * ratio))))
        // Resize:
        draw.NearestNeighbor.Scale(dst, dst.Rect, src, src.Bounds(), draw.Over, nil)

        options := []standard.ImageOption{
            standard.WithLogoImage(dst),
        }

        w, err := standard.New(name, options...)
        if err = qrc.Save(w); err != nil {
            panic(err)
        }
}

func isLocal(addr string) bool {
        ipStr, _, err := net.SplitHostPort(addr)
        return  err == nil && net.ParseIP(ipStr) != nil && net.ParseIP(ipStr).IsLoopback()
}

func fromJSON(conn *websocket.Conn) wsMsg {
    var msg wsMsg
    err := conn.ReadJSON(&msg)
    if err != nil {
        if websocket.IsCloseError(err, 
            websocket.CloseGoingAway, 
            websocket.CloseNormalClosure) {
            return wsMsg{Name: "close", Message: err.Error()}
        }
        
        if websocket.IsUnexpectedCloseError(err,
            websocket.CloseGoingAway,
            websocket.CloseAbnormalClosure) ||
            // Mobile disconnect
            strings.Contains(err.Error(), "closed by the remote host") {
            log.Printf("WebSocket error: %v", err)
            return  wsMsg{Name: "closeError", Message: err.Error()}
        }
        
        log.Printf("Error reading JSON message: %v", err)
        return  wsMsg{Name: "serverError", Message: err.Error()}
        
    }
    return msg
}

func broadcast( message *wsMsg, ignore *Player){
    for player := range players{
        if ignore == nil || player.ID != ignore.ID{
            player._conn.WriteJSON(*message)
        }
    }
}

func sendHost(message *wsMsg){
    if hostWs != nil {
        hostWs.WriteJSON(message)
    }
}

func AllReady()bool{
    allReady := true
    for player := range players {
        if !player.Ready {
            allReady = false
            break
        }
    }
    return allReady
}

func NextRound(){
    roundIndex++

    newGame := roundIndex > 5

    // If game over, start new game
    if newGame {
        roundIndex = 1
    }
    
    msg := &wsMsg{Name: "next", Number: float64(roundIndex)}
    sendHost(msg)
    broadcast(msg, nil)
    
    // Reset all ready state (reused to know who guessed)
    for player := range players {
        // Reset guesses
        if newGame {
            player.resetGuesses()
        }
        player.Ready = false
    }
}

func CalculatePoints(answer float64){

    // For each round
    for i:=range 3{
        // Copy all players' pointer in a slice
        playerSlice := make([]*Player, 0, len(players))
        for player := range players {
            playerSlice = append(playerSlice, player)
        }
        // Sort based on distance to answer (ascending)
        slices.SortFunc(playerSlice, func(p1, p2 *Player) int {
            return int(math.Abs(p1.Guesses[i] - answer) - math.Abs(p2.Guesses[i] - answer)*1000)
        })
        // Give points based on sorted order (closer = more points)
        point := 0
        for _, player := range playerSlice {
            player.Score += point
            point++
        }
    }
}

func sendPlayers() map[string]Player {
    playersMap := make(map[string]Player, len(players))
    for player := range players{
        playersMap[player.ID]=*player
    }
    return playersMap
}

// func GenerateID(c *websocket.Conn){
//     ID := c.
// }