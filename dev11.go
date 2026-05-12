package main

import (
	
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	CF_API_TOKEN = "cfut_jziLA06t7dvQXhQGZpNquLtoPDo3CWBakv6YUFIX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	TUNNEL_HOST  = "b239a460-9bbe-48e8-9655-d060007ebc08.cfargotunnel.com"
	BASE_DOMAIN  = "lombok26.biz.id"
	ADMIN_SUB    = "dark"
	PORT         = "9111"
)

type TunnelRequest struct {
	ID      string              `json:"id"`
	Method  string              `json:"method"`
	URL     string              `json:"url"`
	Headers map[string][]string `json:"headers"`
	Body    []byte              `json:"body"`
}

type TunnelResponse struct {
	ID      string              `json:"id"`
	Status  int                 `json:"status"`
	Headers map[string][]string `json:"headers"`
	Body    []byte              `json:"body"`
}

var (
	upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	tunnels     = make(map[string]*websocket.Conn)
	tunnelsMu   sync.RWMutex
	pendingReqs = sync.Map{}
	clients     = make(map[*websocket.Conn]bool)
	clientsMu   sync.Mutex
)

func main() {
	os.MkdirAll("./sites", 0755)
	http.HandleFunc("/", handleSmartRouting)
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)
	http.HandleFunc("/ws/logs", handleLogs)
	http.HandleFunc("/ws/agent", handleAgentConnect)

	fmt.Printf("\n[+] LOM-BOX HYBRID ENGINE V12 ONLINE\n")
	fmt.Printf("[+] Admin: https://%s.%s\n\n", ADMIN_SUB, BASE_DOMAIN)

	server := &http.Server{Addr: ":" + PORT}
	log.Fatal(server.ListenAndServe())
}

func handleAgentConnect(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	if sub == "" { return }
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil { return }
	tunnelsMu.Lock()
	tunnels[sub] = ws
	tunnelsMu.Unlock()
	sendLog(fmt.Sprintf("AGENT CONNECTED: [%s]", sub))
	defer func() {
		tunnelsMu.Lock()
		delete(tunnels, sub)
		tunnelsMu.Unlock()
		ws.Close()
	}()
	for {
		var resp TunnelResponse
		if err := ws.ReadJSON(&resp); err != nil { break }
		if ch, ok := pendingReqs.Load(resp.ID); ok { ch.(chan TunnelResponse) <- resp }
	}
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.Split(strings.ToLower(r.Host), ":")[0]
	if host == ADMIN_SUB+"."+BASE_DOMAIN || host == "localhost" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML)
		return
	}
	subdomain := strings.Split(host, ".")[0]
	tunnelsMu.RLock()
	agent, isLive := tunnels[subdomain]
	tunnelsMu.RUnlock()
	if isLive {
		proxyToAgent(w, r, agent, subdomain)
		return
	}
	userDir := filepath.Join("./sites", subdomain)
	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		w.WriteHeader(404)
		fmt.Fprintf(w, "Project %s tidak aktif.", subdomain)
		return
	}
	http.FileServer(http.Dir(userDir)).ServeHTTP(w, r)
}

func proxyToAgent(w http.ResponseWriter, r *http.Request, agent *websocket.Conn, sub string) {
	reqID := fmt.Sprintf("%d", time.Now().UnixNano())
	body, _ := io.ReadAll(r.Body)
	treq := TunnelRequest{ID: reqID, Method: r.Method, URL: r.URL.String(), Headers: r.Header, Body: body}
	respChan := make(chan TunnelResponse)
	pendingReqs.Store(reqID, respChan)
	defer pendingReqs.Delete(reqID)
	if err := agent.WriteJSON(treq); err != nil { return }
	select {
	case resp := <-respChan:
		for k, v := range resp.Headers {
			for _, val := range v { w.Header().Add(k, val) }
		}
		w.WriteHeader(resp.Status)
		w.Write(resp.Body)
	case <-time.After(30 * time.Second):
		w.WriteHeader(504)
	}
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(500 << 20)
	sub := strings.ToLower(r.FormValue("subdomain"))
	if sub == "" { return }
	userDir := filepath.Join("./sites", sub)
	os.RemoveAll(userDir)
	os.MkdirAll(userDir, 0755)
	files := r.MultipartForm.File["files"]
	for _, header := range files {
		file, _ := header.Open()
		targetPath := filepath.Join(userDir, header.Filename)
		os.MkdirAll(filepath.Dir(targetPath), 0755)
		dst, _ := os.Create(targetPath)
		io.Copy(dst, file)
		dst.Close()
		file.Close()
	}
	go createDNS(sub)
	w.WriteHeader(200)
}

func createDNS(sub string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	payload, _ := json.Marshal(map[string]interface{}{"type": "CNAME", "name": sub, "content": TUNNEL_HOST, "proxied": true})
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}

func handleList(w http.ResponseWriter, r *http.Request) {
	entries, _ := os.ReadDir("./sites")
	var subs []string
	for _, e := range entries { if e.IsDir() { subs = append(subs, e.Name()) } }
	json.NewEncoder(w).Encode(subs)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	if sub != "" { os.RemoveAll(filepath.Join("./sites", sub)) }
}

func handleLogs(w http.ResponseWriter, r *http.Request) {
	ws, _ := upgrader.Upgrade(w, r, nil)
	clientsMu.Lock()
	clients[ws] = true
	clientsMu.Unlock()
}

func sendLog(msg string) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for client := range clients { client.WriteMessage(websocket.TextMessage, []byte(msg)) }
}

const dashboardHTML = `<!DOCTYPE html><html><head><title>LOMBOX V12</title><script src="https://cdn.tailwindcss.com"></script><style>body { background: #010409; color: #e6edf3; font-family: sans-serif; }</style></head><body class="p-10"><div class="max-w-4xl mx-auto"><h1 class="text-4xl font-bold text-orange-500 mb-10">LOM-BOX DASHBOARD</h1><div class="bg-gray-900 p-6 rounded-xl border border-gray-800"><input type="text" id="sub" placeholder="Subdomain" class="bg-black p-3 rounded w-full mb-4 border border-gray-700 text-white"><button onclick="deploy()" class="bg-orange-600 w-full py-3 rounded font-bold hover:bg-orange-700">DAFTARKAN SUBDOMAIN</button></div><div id="list" class="mt-10 space-y-4"></div></div><script>async function load() { const res = await fetch('/api/list'); const data = await res.json(); document.getElementById('list').innerHTML = data.map(s => '<div class="bg-gray-900 p-4 rounded border border-gray-800 flex justify-between"><span>' + s + '.lombok26.biz.id</span><button onclick="del(\'' + s + '\')" class="text-red-500">Hapus</button></div>').join(''); } async function deploy() { const sub = document.getElementById('sub').value; const fd = new FormData(); fd.append('subdomain', sub); await fetch('/api/deploy', { method: 'POST', body: fd }); load(); } async function del(s) { await fetch('/api/delete?sub='+s); load(); } load();</script></body></html>`
