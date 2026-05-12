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
	// Data dari screenshot terminal Anda
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUfIX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f" 
	TUNNEL_HOST  = "dark-server.u.cloudflare.com"
	BASE_DOMAIN  = "lombok26.biz.id"
)

func init() {
	fmt.Println("🛡️  LOM-BOX SECURITY: Verifying Cloudflare Access...")
	req, _ := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/user/tokens/verify", nil)
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		fmt.Println("[-] Access Denied: Token invalid atau masalah koneksi.")
	} else {
		fmt.Println("[+] Access Granted: Cloudflare API is Ready!")
	}
}

func main() {
	// Buat folder penyimpanan jika belum ada
	os.MkdirAll("./sites", 0755)

	http.HandleFunc("/", serveDashboard)
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/delete", handleDelete)
	http.HandleFunc("/api/list", handleList)

	fmt.Printf("\n🔥 LOM-BOX DEPLOYER PRO IS ONLINE\n")
	fmt.Printf("📂 Storage: ./sites\n")
	fmt.Printf("🌐 Dashboard: http://localhost:9111\n\n")
	
	http.ListenAndServe(":9111", nil)
}

// --- BACKEND LOGIC ---

func serveDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, dashboardHTML)
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	
	subdomain := strings.ToLower(r.FormValue("subdomain"))
	if subdomain == "" { return }

	file, header, err := r.FormFile("file")
	if err != nil { return }
	defer file.Close()

	// 1. Simpan File secara otomatis ke folder yang rapi
	path := filepath.Join("./sites", subdomain)
	os.MkdirAll(path, 0755)
	
	savePath := filepath.Join(path, "index.html")
	dst, _ := os.Create(savePath)
	defer dst.Close()
	io.Copy(dst, file)

	// 2. Automatisasi Cloudflare DNS
	go createDNS(subdomain)

	fmt.Fprintf(w, "Deployment ke %s berhasil!", header.Filename)
}

func handleList(w http.ResponseWriter, r *http.Request) {
	files, _ := os.ReadDir("./sites")
	var sites []string
	for _, f := range files {
		if f.IsDir() {
			sites = append(sites, f.Name())
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sites)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	if sub != "" {
		os.RemoveAll(filepath.Join("./sites", sub))
		fmt.Fprint(w, "Deleted")
	}
}

func createDNS(subdomain string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	data := map[string]interface{}{
		"type":    "CNAME",
		"name":    subdomain,
		"content": TUNNEL_HOST,
		"proxied": true,
	}
	payload, _ := json.Marshal(data)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}

// --- FRONTEND UI (MOBILE OPTIMIZED) ---

const dashboardHTML = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>LOM-BOX PRO</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>
        body { background: #020617; color: #e2e8f0; font-family: 'Segoe UI', sans-serif; }
        .card-glass { background: rgba(15, 23, 42, 0.8); backdrop-filter: blur(12px); border: 1px solid rgba(51, 65, 85, 0.5); }
        .btn-glow:hover { box-shadow: 0 0 15px rgba(59, 130, 246, 0.5); }
    </style>
</head>
<body class="min-h-screen pb-10">
    <div class="max-w-md mx-auto px-4 pt-8">
        <div class="flex justify-between items-center mb-10">
            <div>
                <h1 class="text-3xl font-black text-white tracking-tighter italic">LOM-BOX <span class="text-blue-500">PRO</span></h1>
                <p class="text-slate-500 text-xs uppercase tracking-widest font-bold">Cloud Deployment Engine</p>
            </div>
            <div class="h-10 w-10 bg-blue-500/10 rounded-full flex items-center justify-center border border-blue-500/30">
                <i class="fas fa-bolt text-blue-500"></i>
            </div>
        </div>

        <div class="card-glass p-6 rounded-[2rem] shadow-2xl mb-8">
            <h2 class="text-sm font-bold mb-4 text-slate-400 uppercase tracking-wider">Deploy Baru</h2>
            <div class="space-y-4">
                <div class="relative">
                    <i class="fas fa-at absolute left-4 top-4 text-slate-500"></i>
                    <input type="text" id="subdomain" placeholder="Nama Subdomain" class="w-full bg-slate-900/50 border border-slate-700 rounded-2xl p-4 pl-12 focus:border-blue-500 outline-none transition-all">
                </div>
                
                <label class="block">
                    <div class="w-full h-32 border-2 border-dashed border-slate-700 rounded-2xl flex flex-col items-center justify-center bg-slate-900/30 hover:bg-slate-900/50 transition-all cursor-pointer">
                        <i class="fas fa-file-code text-3xl text-blue-500/50 mb-2"></i>
                        <span id="fileName" class="text-xs text-slate-500 font-medium text-center px-4">Pilih file index.html</span>
                        <input type="file" id="fileInput" class="hidden" onchange="updateFileName()">
                    </div>
                </label>

                <button onclick="upload()" class="btn-glow w-full bg-blue-600 text-white py-4 rounded-2xl font-black uppercase tracking-widest text-sm transition-all flex items-center justify-center gap-2">
                    <i class="fas fa-rocket"></i> Launch Subdomain
                </button>
            </div>
        </div>

        <div class="flex justify-between items-center mb-4">
            <h2 class="text-sm font-bold text-slate-400 uppercase tracking-wider">Situs Aktif</h2>
            <button onclick="loadSites()" class="text-slate-500 text-xs"><i class="fas fa-sync-alt"></i> Refresh</button>
        </div>
        
        <div id="siteList" class="space-y-4">
            </div>
    </div>

    <script>
        function updateFileName() {
            const input = document.getElementById('fileInput');
            document.getElementById('fileName').innerText = input.files[0].name;
        }

        async function loadSites() {
            const res = await fetch('/api/list');
            const sites = await res.json();
            const container = document.getElementById('siteList');
            container.innerHTML = '';
            
            if (sites.length === 0) {
                container.innerHTML = '<div class="text-center py-10 text-slate-600 text-sm italic">Belum ada situs yang dideploy</div>';
            }

            sites.forEach(s => {
                container.innerHTML += ` + "`" + `
                <div class="card-glass p-5 rounded-[1.5rem] flex justify-between items-center group transition-all hover:border-blue-500/50">
                    <div class="flex-1 min-w-0">
                        <h3 class="font-bold text-white text-sm truncate">${s}.lombok26.biz.id</h3>
                        <div class="flex gap-4 mt-3">
                            <a href="https://${s}.lombok26.biz.id" target="_blank" class="text-[10px] font-black uppercase text-blue-400 tracking-tighter hover:text-blue-300">
                                <i class="fas fa-external-link-alt mr-1"></i> Review
                            </a>
                            <button onclick="deleteSite('${s}')" class="text-[10px] font-black uppercase text-red-500 tracking-tighter hover:text-red-400">
                                <i class="fas fa-trash-alt mr-1"></i> Delete
                            </button>
                        </div>
                    </div>
                    <div class="h-8 w-8 bg-slate-900 rounded-full flex items-center justify-center text-slate-700">
                        <i class="fas fa-globe-asia text-xs"></i>
                    </div>
                </div>` + "`" + `;
            });
        }

        async function upload() {
            const sub = document.getElementById('subdomain').value;
            const file = document.getElementById('fileInput').files[0];
            if(!sub || !file) return alert('Isi nama subdomain dan pilih file!');

            const formData = new FormData();
            formData.append('subdomain', sub);
            formData.append('file', file);
            
            const btn = document.querySelector('button[onclick="upload()"]');
            btn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> Deploying...';
            btn.disabled = true;

            try {
                await fetch('/api/deploy', { method: 'POST', body: formData });
                document.getElementById('subdomain').value = '';
                document.getElementById('fileName').innerText = 'Pilih file index.html';
                loadSites();
            } catch (e) {
                alert('Gagal Deploy!');
            } finally {
                btn.innerHTML = '<i class="fas fa-rocket"></i> Launch Subdomain';
                btn.disabled = false;
            }
        }

        async function deleteSite(sub) {
            if(confirm('Hapus permanen ' + sub + '.lombok26.biz.id?')) {
                await fetch('/api/delete?sub=' + sub);
                loadSites();
            }
        }

        loadSites();
    </script>
</body>
</html>
`
