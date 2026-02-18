package main

import (
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/gorilla/websocket"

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

type GameState int
const(
    Joining GameState = iota
    Guessing
    Weighing
    Over
)

// type Game struct{
//     Players map[*Player]bool
//     State GameState
//     Round int
// }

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
var hostWs *websocket.Conn

var roundIndex = 0;

var gameState = Joining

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
    
    remoteAddr := "http://" + GetOutboundIP() + ":" + PORT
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


var names = []string{"John", "Lily", "Amhed", "Tania", "Max", "Tim", "Pitou", "Satia"}
var namesID = 0

func handlePlayerWebSocket(w http.ResponseWriter, r *http.Request) {
    var upgrader = websocket.Upgrader{}
    conn, _ := upgrader.Upgrade(w, r, nil)
    defer conn.Close()

    log.Printf("client local addr = %v, remote addr = %v", conn.LocalAddr(), conn.RemoteAddr())
    
    player := Player{Name:names[namesID], ID:fmt.Sprintf("%d", time.Now().UnixMilli()), _conn:conn, Avatar: "https://api.dicebear.com/9.x/bottts-neutral/svg?seed=" + names[namesID], Guesses: [3]float64{15, 12, 14}}
    namesID++
    players[&player] = true

    sendHost(&wsMsg{Name: "open", Player: &player})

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
            delete(players, &player)
            sendHost(&wsMsg{Name: "close", Message: player.ID})
            break read
        case "ready":
            if gameState != Joining {
                log.Println("Err: nothing to be ready for")
                break
            }
            player.Ready = msg.Bool
            player.Avatar = fmt.Sprintf("https://api.dicebear.com/9.x/bottts-neutral/svg?seed=%f", msg.Number)
            player.Name = msg.Message
            sendHost(&wsMsg{Name: "ready", Message: player.ID, Player: &player})
        
            if AllReady()  {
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

    log.Println("player disconnected")
}
        
func handleHostWebSocket(w http.ResponseWriter, r *http.Request) {
    var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return isLocal(r.RemoteAddr)}}
    conn, _ := upgrader.Upgrade(w, r, nil)
    defer conn.Close()

    log.Println("Host from " + conn.RemoteAddr().String() + " connected")
    
    hostWs = conn


    // Send already connected players to host UI
    playersMap := make(map[string]Player, len(players))
    for player := range players{
        if !AllReady(){
            p := *player
            p.Guesses = [3]float64{} // Don't send guesses
            playersMap[player.ID]=Player(p)
        } else{
            playersMap[player.ID]=Player(*player)
        }
    }
    conn.WriteJSON(wsMsg{Name: "init", Players: playersMap, Number: float64(roundIndex)});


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
            if roundIndex < 4 {
                log.Println("Err: we are not done")
                break
            }
            roundIndex++

            CalculatePoints(msg.Number)
            // Send scores to host
            conn.WriteJSON(wsMsg{Name: "score", Players: sendPlayers(), Number: float64(roundIndex)})
            // TODO broadcast scores
            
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

        w, err := standard.New(name)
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
            websocket.CloseAbnormalClosure) {
            log.Printf("WebSocket error: %v", err)
            return  wsMsg{Name: "websocketError", Message: err.Error()}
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

    // If game over, start new game
    if roundIndex > 5 {
        roundIndex = 1
        // Reset guesses
        for player := range players {
            player.Guesses = [3]float64{}
        }
    }
    
    msg := &wsMsg{Name: "next", Number: float64(roundIndex)}
    sendHost(msg)
    broadcast(msg, nil)

    // Reset all ready state (reused to know who guessed)
    for player := range players {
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