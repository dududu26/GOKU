package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUfIX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	TUNNEL_HOST  = "b239a460-9bbe-48e8-9655-d060007ebc08.cfargotunnel.com"
	BASE_DOMAIN  = "lombok26.biz.id"
	ADMIN_SUB    = "dark"
	PORT         = "9111"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

var (
	clients   = make(map[*websocket.Conn]bool)
	clientsMu sync.Mutex
)

type ProjectData struct {
	WA       string `json:"wa"`
	Rekening string `json:"rekening"`
	Updated  int64  `json:"updated"`
}

func main() {
	os.MkdirAll("./sites", 0755)

	http.HandleFunc("/", handleSmartRouting)
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)
	http.HandleFunc("/api/save-settings", handleSaveSettings)
	http.HandleFunc("/api/get-settings", handleGetSettings)
	http.HandleFunc("/ws/logs", handleLogs)

	fmt.Printf("\n")
	fmt.Printf("██╗      ██████╗ ███╗   ███╗      ██████╗  ██████╗ ██╗  ██╗\n")
	fmt.Printf("██║     ██╔═══██╗████╗ ████║      ██╔══██╗██╔═══██╗╚██╗██╔╝\n")
	fmt.Printf("██║     ██║   ██║██╔████╔██║█████╗██████╔╝██║   ██║ ╚███╔╝ \n")
	fmt.Printf("██║     ██║   ██║██║╚██╔╝██║╚════╝██╔══██╗██║   ██║ ██╔██╗ \n")
	fmt.Printf("███████╗╚██████╔╝██║ ╚═╝ ██║      ██████╔╝╚██████╔╝██╔╝ ██╗\n")
	fmt.Printf("╚══════╝ ╚═════╝ ╚═╝     ╚═╝      ╚═════╝  ╚═════╝ ╚═╝  ╚═╝\n")
	fmt.Printf("\n🔥 LOM-BOX ENGINE V12: ELITE ORCHESTRATOR\n")
	fmt.Printf("📡 Running on Port: %s | Admin: https://%s.%s\n", PORT, ADMIN_SUB, BASE_DOMAIN)
	fmt.Printf("----------------------------------------------------------\n")

	server := &http.Server{
		Addr:         ":" + PORT,
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	}
	log.Fatal(server.ListenAndServe())
}

func sendLog(msg string) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	cleanMsg := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg)
	fmt.Println(cleanMsg)
	for client := range clients {
		err := client.WriteMessage(websocket.TextMessage, []byte(cleanMsg))
		if err != nil {
			client.Close()
			delete(clients, client)
		}
	}
}

func handleLogs(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	clientsMu.Lock()
	clients[ws] = true
	clientsMu.Unlock()
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.Split(strings.ToLower(r.Host), ":")[0]
	
	if host == ADMIN_SUB+"."+BASE_DOMAIN || host == "localhost" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML)
		return
	}

	subdomain := strings.Split(host, ".")[0]
	userDir := filepath.Join("./sites", subdomain)

	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		w.WriteHeader(404)
		fmt.Fprintf(w, "Error: Proyek '%s' tidak aktif atau sedang maintenance.", subdomain)
		return
	}

	// Dynamic MIME Type handling
	fs := http.FileServer(http.Dir(userDir))
	w.Header().Set("X-Powered-By", "LOM-BOX-ENGINE-V12")
	fs.ServeHTTP(w, r)
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	r.ParseMultipartForm(500 << 20) // Max 500MB
	sub := strings.ToLower(r.FormValue("subdomain"))
	if sub == "" { return }

	userDir := filepath.Join("./sites", sub)
	sendLog(fmt.Sprintf("🚀 Memulai Deploy: %s", sub))

	// Backup db.json jika ada
	dbPath := filepath.Join(userDir, "db.json")
	var backupDB []byte
	if _, err := os.Stat(dbPath); err == nil {
		backupDB, _ = os.ReadFile(dbPath)
	}

	os.RemoveAll(userDir)
	os.MkdirAll(userDir, 0755)

	if len(backupDB) > 0 {
		os.WriteFile(dbPath, backupDB, 0644)
	}

	files := r.MultipartForm.File["files"]
	for _, header := range files {
		file, _ := header.Open()
		if strings.HasSuffix(strings.ToLower(header.Filename), ".zip") {
			tmpZip := filepath.Join(userDir, "source.zip")
			dst, _ := os.Create(tmpZip)
			io.Copy(dst, file)
			dst.Close()
			
			sendLog("📦 Extracting ZIP Package...")
			extractZip(tmpZip, userDir)
			os.Remove(tmpZip)
		} else {
			targetPath := filepath.Join(userDir, header.Filename)
			os.MkdirAll(filepath.Dir(targetPath), 0755)
			dst, _ := os.Create(targetPath)
			io.Copy(dst, file)
			dst.Close()
		}
		file.Close()
	}

	go runAutoInstaller(userDir)
	go createDNS(sub)
	w.WriteHeader(200)
}

func runAutoInstaller(dir string) {
	commands := []struct {
		File string
		Cmd  string
	}{
		{"package.json", "npm install --no-audit --no-fund"},
		{"requirements.txt", "pip install -r requirements.txt"},
		{"go.mod", "go mod tidy"},
		{"composer.json", "composer install --no-dev"},
	}

	for _, cfg := range commands {
		if _, err := os.Stat(filepath.Join(dir, cfg.File)); err == nil {
			sendLog(fmt.Sprintf("🛠 Mendeteksi %s. Menjalankan %s...", cfg.File, cfg.Cmd))
			
			args := strings.Split(cfg.Cmd, " ")
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Dir = dir
			
			stdout, _ := cmd.StdoutPipe()
			stderr, _ := cmd.StderrPipe()
			cmd.Start()

			scanner := bufio.NewScanner(io.MultiReader(stdout, stderr))
			for scanner.Scan() {
				sendLog("  [TERM]: " + scanner.Text())
			}
			cmd.Wait()
			sendLog(fmt.Sprintf("✅ %s Selesai.", cfg.File))
		}
	}
	sendLog("🏁 DEPLOYMENT COMPLETED. Your site is live!")
}

func extractZip(src, dest string) {
	r, err := zip.OpenReader(src)
	if err != nil { return }
	defer r.Close()
	for _, f := range r.File {
		fpath := filepath.Join(dest, f.Name)
		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}
		os.MkdirAll(filepath.Dir(fpath), os.ModePerm)
		outFile, _ := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		rc, _ := f.Open()
		io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()
	}
}

func handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var data ProjectData
	json.NewDecoder(r.Body).Decode(&data)
	sub := r.URL.Query().Get("sub")
	dbPath := filepath.Join("./sites", sub, "db.json")
	fileData, _ := json.Marshal(data)
	os.WriteFile(dbPath, fileData, 0644)
	w.Write([]byte(`{"status":"ok"}`))
}

func handleGetSettings(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	data, _ := os.ReadFile(filepath.Join("./sites", sub, "db.json"))
	if data == nil { data = []byte(`{"wa":"", "rekening":""}`) }
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func createDNS(sub string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	payload, _ := json.Marshal(map[string]interface{}{
		"type": "CNAME", "name": sub, "content": TUNNEL_HOST, "proxied": true, "ttl": 1,
	})
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}

func handleList(w http.ResponseWriter, r *http.Request) {
	entries, _ := os.ReadDir("./sites")
	var subs []string
	for _, e := range entries {
		if e.IsDir() { subs = append(subs, e.Name()) }
	}
	json.NewEncoder(w).Encode(subs)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	if sub != "" && sub != ADMIN_SUB {
		os.RemoveAll(filepath.Join("./sites", sub))
	}
}

const dashboardHTML = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>LOM-BOX ELITE V12</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>
        @import url('https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;700;800&family=JetBrains+Mono&display=swap');
        body { background: #010409; color: #e6edf3; font-family: 'Plus Jakarta Sans', sans-serif; }
        .card { background: #0d1117; border: 1px solid #30363d; border-radius: 12px; transition: all 0.3s; }
        .card:hover { border-color: #58a6ff; }
        .terminal-bg { background: #010409; font-family: 'JetBrains Mono', monospace; }
        .log-line { border-left: 2px solid #238636; padding-left: 12px; margin-bottom: 4px; font-size: 11px; color: #8bff95; animation: fadeIn 0.2s ease-in; }
        @keyframes fadeIn { from { opacity: 0; transform: translateX(-5px); } to { opacity: 1; transform: translateX(0); } }
        .btn-primary { background: linear-gradient(135deg, #1f6feb 0%, #094cb3 100%); transition: all 0.2s; }
        .btn-primary:active { transform: scale(0.98); }
    </style>
</head>
<body class="p-4 md:p-10">
    <div class="max-w-5xl mx-auto">
        <header class="flex flex-col md:flex-row items-center justify-between mb-10 gap-4">
            <div class="text-center md:text-left">
                <h1 class="text-3xl font-extrabold text-white tracking-tighter">LOM-BOX <span class="text-blue-500 italic">ELITE V12</span></h1>
                <p class="text-[10px] text-gray-500 font-bold uppercase tracking-[0.4em]">Next-Gen Deployment Engine</p>
            </div>
            <div id="status-ws" class="text-[10px] font-black px-5 py-2 rounded-full border border-[#30363d] bg-[#0d1117]">...CONNECTING...</div>
        </header>
        
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-8">
            <div class="lg:col-span-5 space-y-6">
                <div class="card p-6 shadow-2xl">
                    <h3 class="text-xs font-bold text-gray-400 uppercase mb-4 tracking-widest">New Deployment</h3>
                    <div class="space-y-4">
                        <div class="relative">
                            <i class="fas fa-globe absolute left-4 top-4 text-gray-500"></i>
                            <input type="text" id="sub" placeholder="Subdomain Name" class="w-full bg-[#010409] border border-[#30363d] pl-12 p-3.5 rounded-lg text-sm focus:ring-2 focus:ring-blue-500 outline-none">
                        </div>
                        
                        <div class="grid grid-cols-2 gap-3">
                            <label class="flex flex-col items-center justify-center border-2 border-dashed border-[#30363d] p-6 rounded-xl hover:bg-blue-500/5 cursor-pointer group">
                                <i class="fas fa-file-zipper text-2xl text-blue-500 mb-2 group-hover:scale-110 transition-transform"></i>
                                <span class="text-[10px] font-bold uppercase text-gray-400">Upload ZIP</span>
                                <input type="file" id="file" class="hidden" accept=".zip">
                            </label>
                            <label class="flex flex-col items-center justify-center border-2 border-dashed border-[#30363d] p-6 rounded-xl hover:bg-yellow-500/5 cursor-pointer group">
                                <i class="fas fa-folder-tree text-2xl text-yellow-500 mb-2 group-hover:scale-110 transition-transform"></i>
                                <span class="text-[10px] font-bold uppercase text-gray-400">Full Folder</span>
                                <input type="file" id="folder" webkitdirectory mozdirectory directory class="hidden">
                            </label>
                        </div>
                        <button onclick="deploy()" id="btn" class="btn-primary w-full py-4 rounded-lg font-bold text-xs uppercase tracking-widest text-white shadow-xl">Start Engine</button>
                    </div>
                </div>

                <div id="list" class="space-y-3">
                    </div>
            </div>

            <div class="lg:col-span-7">
                <div class="card flex flex-col h-[600px] overflow-hidden shadow-2xl">
                    <div class="p-4 border-b border-[#30363d] flex justify-between items-center bg-[#161b22]">
                        <div class="flex gap-1.5">
                            <div class="w-3 h-3 rounded-full bg-red-500/20 border border-red-500/40"></div>
                            <div class="w-3 h-3 rounded-full bg-yellow-500/20 border border-yellow-500/40"></div>
                            <div class="w-3 h-3 rounded-full bg-green-500/20 border border-green-500/40"></div>
                        </div>
                        <span class="text-[10px] font-bold uppercase text-gray-500 tracking-widest">Live Engine Logs</span>
                        <button onclick="document.getElementById('terminal').innerHTML=''" class="text-gray-500 hover:text-white transition-colors"><i class="fas fa-rotate-right text-xs"></i></button>
                    </div>
                    <div id="terminal" class="flex-1 overflow-y-auto p-5 terminal-bg leading-relaxed">
                        <div class="text-gray-700 italic text-xs">// System ready. Awaiting instructions...</div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        const term = document.getElementById('terminal');
        const statusWs = document.getElementById('status-ws');
        let socket;

        function connectWS() {
            const proto = location.protocol === 'https:' ? 'wss' : 'ws';
            socket = new WebSocket(proto + '://' + location.host + '/ws/logs');
            
            socket.onopen = () => {
                statusWs.innerText = "● SYSTEM ONLINE";
                statusWs.className = "text-[10px] font-black px-5 py-2 rounded-full border border-green-500/30 bg-green-500/5 text-green-500";
            };

            socket.onmessage = (e) => {
                const div = document.createElement('div');
                div.className = 'log-line';
                div.innerHTML = e.data;
                term.appendChild(div);
                term.scrollTop = term.scrollHeight;
            };

            socket.onclose = () => {
                statusWs.innerText = "○ SYSTEM OFFLINE";
                statusWs.className = "text-[10px] font-black px-5 py-2 rounded-full border border-red-500/30 bg-red-500/5 text-red-500";
                setTimeout(connectWS, 2000);
            };
        }

        async function deploy() {
            const sub = document.getElementById('sub').value;
            const files = document.getElementById('file').files.length > 0 ? document.getElementById('file').files : document.getElementById('folder').files;
            
            if(!sub || files.length === 0) return alert('Subdomain and Files are required!');
            
            const btn = document.getElementById('btn');
            btn.disabled = true;
            btn.innerHTML = '<i class="fas fa-cog fa-spin mr-2"></i> INITIALIZING...';
            
            const fd = new FormData();
            fd.append('subdomain', sub);
            for(let f of files) { fd.append('files', f); }

            await fetch('/api/deploy', { method: 'POST', body: fd });
            btn.disabled = false;
            btn.innerHTML = 'Start Engine';
            loadList();
        }

        async function loadList() {
            const res = await fetch('/api/list');
            const data = await res.json();
            const list = document.getElementById('list');
            list.innerHTML = data.length === 0 ? '<div class="text-center p-10 text-gray-600 text-xs italic">No active projects</div>' : '';
            data.forEach(s => {
                list.innerHTML += ` + "`" + `
                <div class="card p-4 flex justify-between items-center group">
                    <div>
                        <p class="text-xs font-bold text-white">${s}.${BASE_DOMAIN}</p>
                        <p class="text-[9px] text-gray-500 uppercase mt-1">Status: Running</p>
                    </div>
                    <div class="flex gap-2 opacity-60 group-hover:opacity-100 transition-opacity">
                        <a href="https://${s}.${BASE_DOMAIN}" target="_blank" class="w-8 h-8 flex items-center justify-center rounded-lg bg-blue-500/10 text-blue-400 hover:bg-blue-500 hover:text-white transition-all"><i class="fas fa-external-link text-[10px]"></i></a>
                        <button onclick="del('${s}')" class="w-8 h-8 flex items-center justify-center rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500 hover:text-white transition-all"><i class="fas fa-trash-can text-[10px]"></i></button>
                    </div>
                </div>` + "`" + `;
            });
        }

        async function del(s) {
            if(confirm('Terminasi project ini?')) { await fetch('/api/delete?sub=' + s); loadList(); }
        }

        connectWS();
        loadList();
    </script>
</body>
</html>
`
