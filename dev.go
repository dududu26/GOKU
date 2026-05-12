package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUfIX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	TUNNEL_HOST  = "b239a460-9bbe-48e8-9655-d060007ebc08.cfargotunnel.com"
	BASE_DOMAIN  = "lombok26.biz.id"
	ADMIN_SUB    = "dark" // Subdomain khusus untuk Dashboard Deploy
)

func main() {
	os.MkdirAll("./sites", 0755)

	// Handler Utama
	http.HandleFunc("/", handleSmartRouting)
	
	// API tetap bisa diakses melalui subdomain dark
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)

	fmt.Printf("\n💎 LOM-BOX CLOUD ENGINE v2.0\n")
	fmt.Printf("🔐 Admin Panel: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	fmt.Printf("🌐 Storage: Isolated per Subdomain\n\n")
	
	http.ListenAndServe(":9111", nil)
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)

	// 1. LOGIKA ADMIN: Jika akses dark.lombok26.biz.id
	if host == ADMIN_SUB+"."+BASE_DOMAIN || host == "localhost:9111" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML)
		return
	}

	// 2. LOGIKA DOMAIN UTAMA: Jika akses lombok26.biz.id (Tanpa Subdomain)
	if host == BASE_DOMAIN {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<h1>Welcome to LOM-BOX Node</h1><p>Server is active. Use your subdomain to access your content.</p>")
		return
	}

	// 3. LOGIKA USER SITE: Jika akses subdomain lain (tes.lombok26.biz.id, dll)
	if strings.HasSuffix(host, "."+BASE_DOMAIN) {
		subdomain := strings.Split(host, ".")[0]
		
		// Cegah akses folder 'dark' jika ada yang iseng buat subdomain nama 'dark'
		if subdomain == ADMIN_SUB {
			return 
		}
		
		serveUserContent(subdomain, w, r)
		return
	}

	http.Error(w, "LOM-BOX: Host tidak dikenal", 404)
}

func serveUserContent(subdomain string, w http.ResponseWriter, r *http.Request) {
	userDir := filepath.Join("./sites", subdomain)
	requestedFile := r.URL.Path
	if requestedFile == "/" {
		requestedFile = "index.html"
	}

	fullPath := filepath.Join(userDir, requestedFile)

	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		w.WriteHeader(404)
		fmt.Fprintf(w, "<center><h1>404</h1><p>Server '%s' not found on this node.</p></center>", subdomain)
		return
	}

	http.ServeFile(w, r, fullPath)
}

// --- API AUTOMATION ---

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	sub := strings.ToLower(r.FormValue("subdomain"))
	
	// Larang deploy ke subdomain 'dark' agar tidak menimpa dashboard
	if sub == ADMIN_SUB || sub == "" {
		http.Error(w, "Nama subdomain terlarang", 403)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil { return }
	defer file.Close()

	userDir := filepath.Join("./sites", sub)
	os.MkdirAll(userDir, 0755)
	dst, _ := os.Create(filepath.Join(userDir, "index.html"))
	defer dst.Close()
	io.Copy(dst, file)

	go createDNS(sub)
	fmt.Fprint(w, "Success")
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
		fmt.Fprint(w, "Deleted")
	}
}

func createDNS(subdomain string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	payload, _ := json.Marshal(map[string]interface{}{
		"type": "CNAME", "name": subdomain, "content": TUNNEL_HOST, "proxied": true,
	})
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}

// --- DASHBOARD UI (STAY PRO) ---
const dashboardHTML = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>DARK PANEL | LOM-BOX</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>
        body { background: #010409; color: #c9d1d9; font-family: 'Inter', sans-serif; }
        .glass { background: #0d1117; border: 1px solid #30363d; border-radius: 16px; }
        .glow-blue { box-shadow: 0 0 20px rgba(59, 130, 246, 0.2); }
    </style>
</head>
<body class="p-6">
    <div class="max-w-xl mx-auto">
        <header class="flex items-center justify-between mb-8">
            <div class="flex items-center gap-3">
                <div class="bg-blue-600 p-2 rounded-lg glow-blue"><i class="fas fa-user-shield text-white"></i></div>
                <h1 class="text-2xl font-bold italic tracking-tighter">DARK<span class="text-blue-500">PANEL</span></h1>
            </div>
            <span class="text-[10px] bg-slate-800 px-2 py-1 rounded border border-slate-700 font-mono">ADMIN MODE</span>
        </header>

        <div class="glass p-6 mb-8 glow-blue">
            <h2 class="text-xs font-bold mb-4 text-blue-500 uppercase tracking-widest">Deploy Sub-Instance</h2>
            <div class="space-y-4">
                <input type="text" id="sub" placeholder="nama-subdomain" class="w-full bg-[#010409] border border-[#30363d] p-3 rounded-xl outline-none focus:border-blue-500 transition-all">
                <input type="file" id="file" class="w-full text-xs text-slate-500 file:mr-4 file:py-2 file:px-4 file:rounded-full file:border-0 file:bg-blue-600 file:text-white hover:file:bg-blue-700 cursor-pointer">
                <button onclick="deploy()" id="btn" class="w-full bg-blue-600 text-white font-black py-4 rounded-xl hover:bg-blue-500 transition-all uppercase tracking-widest text-xs">Execute Launch</button>
            </div>
        </div>

        <div id="list" class="space-y-3"></div>
    </div>

    <script>
        async function load() {
            const res = await fetch('/api/list');
            const data = await res.json();
            const list = document.getElementById('list');
            list.innerHTML = '';
            data.forEach(s => {
                if(s === 'dark') return; // Sembunyikan folder admin
                list.innerHTML += ` + "`" + `
                <div class="glass p-4 flex justify-between items-center border-l-4 border-l-blue-600">
                    <div>
                        <p class="font-bold text-white text-sm">${s}.lombok26.biz.id</p>
                        <a href="https://${s}.lombok26.biz.id" target="_blank" class="text-[10px] text-blue-500 font-bold uppercase tracking-tighter">Live Preview <i class="fas fa-external-link-alt ml-1"></i></a>
                    </div>
                    <button onclick="del('${s}')" class="h-8 w-8 rounded-lg bg-red-500/10 text-red-500 hover:bg-red-500 hover:text-white transition-all"><i class="fas fa-times"></i></button>
                </div>` + "`" + `;
            });
        }

        async function deploy() {
            const sub = document.getElementById('sub').value;
            const file = document.getElementById('file').files[0];
            if(!sub || !file) return alert("Data tidak lengkap!");

            const fd = new FormData();
            fd.append('subdomain', sub);
            fd.append('file', file);

            const btn = document.getElementById('btn');
            btn.innerText = "DEPLOYING...";
            btn.disabled = true;

            await fetch('/api/deploy', { method: 'POST', body: fd });
            
            btn.innerText = "EXECUTE LAUNCH";
            btn.disabled = false;
            document.getElementById('sub').value = '';
            load();
        }

        async function del(s) {
            if(confirm('Hapus instance ' + s + '?')) {
                await fetch('/api/delete?sub=' + s);
                load();
            }
        }
        load();
    </script>
</body>
</html>
`
