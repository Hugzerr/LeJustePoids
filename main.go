package main

import (
	"log"
	"net"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"github.com/yeqown/go-qrcode/v2"
	"github.com/yeqown/go-qrcode/writer/standard"
)

var gameState = map[string]interface{}{"turn": 1, "players": []string{}}

var PORT = "18206"

func main() {
    // Player client
    p_fs := http.FileServer(http.Dir("./static/player"))
	http.Handle("/", p_fs)
    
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

func handlePlayerWebSocket(w http.ResponseWriter, r *http.Request) {
    var upgrader = websocket.Upgrader{}
    conn, _ := upgrader.Upgrade(w, r, nil)
    defer conn.Close()
    
    var message string;
    err := conn.ReadJSON(&message)
    if err != nil {
        log.Println("error:", err)
    }
    
    // Read JSON messages from the client
    // for {
    //     var jsonMsg map[string]interface{}
    //     err := conn.ReadJSON(&jsonMsg)
    //     if err != nil {
    //         log.Printf("Error reading JSON message: %v", err)
    //         break
    //     }
    
    //     log.Println(jsonMsg)
    // }
    
    // Handle player moves, broadcast gameState via conn.WriteJSON()
    conn.WriteJSON("Hello client");
    log.Println("Client from " + conn.RemoteAddr().String() + " connected and says: " + message)
}
        
func handleHostWebSocket(w http.ResponseWriter, r *http.Request) {
    var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return isLocal(r.RemoteAddr)}}
    conn, _ := upgrader.Upgrade(w, r, nil)
    defer conn.Close()

    var message string;
    err := conn.ReadJSON(&message)
    if err != nil {
        log.Println("error:", err)
    }

    conn.WriteJSON("Hello host");
    log.Println("Host from " + conn.RemoteAddr().String() + " connected and says: " + message)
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