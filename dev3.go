package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUfIX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	TUNNEL_HOST  = "b239a460-9bbe-48e8-9655-d060007ebc08.cfargotunnel.com"
	BASE_DOMAIN  = "lombok26.biz.id"
	ADMIN_SUB    = "dark"
	PORT         = "9111"
)

func main() {
	// Menjamin folder penyimpanan tersedia
	os.MkdirAll("./sites", 0755)

	// Inisialisasi Handler
	http.HandleFunc("/", handleSmartRouting)
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)

	fmt.Printf("\n")
	fmt.Printf("██╗      ██████╗ ███╗   ███╗      ██████╗  ██████╗ ██╗  ██╗\n")
	fmt.Printf("██║     ██╔═══██╗████╗ ████║      ██╔══██╗██╔═══██╗╚██╗██╔╝\n")
	fmt.Printf("██║     ██║   ██║██╔████╔██║█████╗██████╔╝██║   ██║ ╚███╔╝ \n")
	fmt.Printf("██║     ██║   ██║██║╚██╔╝██║╚════╝██╔══██╗██║   ██║ ██╔██╗ \n")
	fmt.Printf("███████╗╚██████╔╝██║ ╚═╝ ██║      ██████╔╝╚██████╔╝██╔╝ ██╗\n")
	fmt.Printf("╚══════╝ ╚═════╝ ╚═╝     ╚═╝      ╚═════╝  ╚═════╝ ╚═╝  ╚═╝\n")
	fmt.Printf("\n🔥 LOM-BOX HYBRID ENGINE: SERVER + HTML INTEGRATED\n")
	fmt.Printf("✅ Central Engine Port: %s\n", PORT)
	fmt.Printf("🌐 Admin Panel: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	fmt.Printf("----------------------------------------------------------\n")

	log.Fatal(http.ListenAndServe(":"+PORT, nil))
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	cleanHost := strings.Split(host, ":")[0]

	// 1. Dashboard Admin Control
	if cleanHost == ADMIN_SUB+"."+BASE_DOMAIN || cleanHost == "localhost" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML)
		return
	}

	// 2. Subdomain Dynamic Routing (Penggabung HTML & Server Go)
	if strings.HasSuffix(cleanHost, "."+BASE_DOMAIN) {
		subdomain := strings.Split(cleanHost, ".")[0]
		userDir := filepath.Join("./sites", subdomain)

		// Cek apakah folder proyek ada
		if _, err := os.Stat(userDir); os.IsNotExist(err) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Error 404: Proyek %s belum terdaftar di mesin LOM-BOX.", subdomain)
			return
		}

		// LOGIKA SERVER BUATAN: Jika HTML memanggil endpoint API
		if strings.HasPrefix(r.URL.Path, "/api/server") {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"status":"online", "owner":"%s", "engine":"Go-LomBox", "timestamp":%d}`, subdomain, time.Now().Unix())
			return
		}

		// Serving file HTML/Proyek sebagai satu kesatuan
		fs := http.FileServer(http.Dir(userDir))
		fs.ServeHTTP(w, r)
		return
	}

	fmt.Fprint(w, "LOM-BOX Engine: Access denied or invalid host.")
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	r.ParseMultipartForm(100 << 20) // Mendukung upload besar (100MB)

	sub := strings.ToLower(r.FormValue("subdomain"))
	if sub == "" { return }

	file, header, err := r.FormFile("file")
	if err != nil { return }
	defer file.Close()

	userDir := filepath.Join("./sites", sub)
	os.RemoveAll(userDir) // Bersihkan folder lama
	os.MkdirAll(userDir, 0755)

	// Cek tipe file dan ekstrak jika ZIP
	if strings.HasSuffix(header.Filename, ".zip") {
		tmpPath := filepath.Join(userDir, "package.zip")
		f, _ := os.Create(tmpPath)
		io.Copy(f, file)
		f.Close()
		extractZip(tmpPath, userDir)
		os.Remove(tmpPath)
	} else {
		// Jika file tunggal, jadikan index.html
		dst, _ := os.Create(filepath.Join(userDir, "index.html"))
		io.Copy(dst, file)
		dst.Close()
	}

	// Daftarkan ke Cloudflare secara otomatis
	go createDNS(sub)

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Deployment Berhasil! Proyek dan Server telah digabungkan.")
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

func createDNS(subdomain string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	payload, _ := json.Marshal(map[string]interface{}{
		"type": "CNAME", "name": subdomain, "content": TUNNEL_HOST, "proxied": true, "ttl": 1,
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
	w.Header().Set("Content-Type", "application/json")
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
    <title>LOM-BOX | DARK PANEL</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>
        body { background: #010409; color: #e6edf3; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; }
        .glass { background: #0d1117; border: 1px solid #30363d; border-radius: 1rem; }
    </style>
</head>
<body class="p-6">
    <div class="max-w-2xl mx-auto">
        <header class="flex justify-between items-center mb-8">
            <h1 class="text-2xl font-black italic">LOM-BOX <span class="text-blue-500">DARK</span></h1>
            <div class="bg-green-500/10 text-green-500 border border-green-500/20 px-3 py-1 rounded-full text-[10px] font-bold">HYBRID SERVER ACTIVE</div>
        </header>

        <div class="glass p-6 mb-8">
            <h2 class="text-xs font-bold text-gray-500 mb-4 uppercase tracking-widest">Deploy New Instance</h2>
            <div class="space-y-4">
                <input type="text" id="sub" placeholder="subdomain-name" class="w-full bg-[#010409] border border-[#30363d] p-3 rounded-xl focus:border-blue-500 outline-none transition-all">
                <div class="border-2 border-dashed border-[#30363d] p-8 rounded-xl text-center relative hover:bg-white/5 transition-all">
                    <input type="file" id="file" class="absolute inset-0 opacity-0 cursor-pointer">
                    <i class="fas fa-cloud-upload-alt text-2xl text-gray-600 mb-2"></i>
                    <p class="text-xs text-gray-500" id="fn">Pilih File HTML atau ZIP</p>
                </div>
                <button onclick="deploy()" id="btn" class="w-full bg-blue-600 hover:bg-blue-500 p-4 rounded-xl font-bold text-sm transition-all shadow-lg">LAUNCH PROJECT</button>
            </div>
        </div>

        <div id="list" class="space-y-3"></div>
    </div>

    <script>
        document.getElementById('file').onchange = e => { document.getElementById('fn').innerText = e.target.files[0].name; };
        
        async function load() {
            const res = await fetch('/api/list');
            const data = await res.json();
            const list = document.getElementById('list');
            list.innerHTML = '';
            data.forEach(s => {
                list.innerHTML += ` + "`" + `
                <div class="glass p-4 flex justify-between items-center">
                    <div>
                        <p class="font-bold text-sm text-white">${s}.lombok26.biz.id</p>
                        <p class="text-[9px] text-blue-400 font-mono italic">Backend: /api/server</p>
                    </div>
                    <div class="flex gap-2">
                        <a href="https://${s}.lombok26.biz.id" target="_blank" class="bg-white text-black p-2 px-4 rounded-lg font-bold text-[10px]">OPEN</a>
                        <button onclick="del('${s}')" class="text-red-500 p-2"><i class="fas fa-trash-alt"></i></button>
                    </div>
                </div>` + "`" + `;
            });
        }

        async function deploy() {
            const sub = document.getElementById('sub').value;
            const file = document.getElementById('file').files[0];
            const btn = document.getElementById('btn');
            if(!sub || !file) return alert('Data tidak lengkap!');

            btn.innerText = "PROVISIONING...";
            const fd = new FormData();
            fd.append('subdomain', sub);
            fd.append('file', file);
            await fetch('/api/deploy', { method: 'POST', body: fd });
            btn.innerText = "LAUNCH PROJECT";
            load();
        }

        async function del(s) {
            if(confirm('Hapus Proyek?')) { await fetch('/api/delete?sub=' + s); load(); }
        }
        load();
    </script>
</body>
</html>
`
