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

// Menambah metadata untuk melacak status "Intelligence" setiap server user
type SiteMeta struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	IsDynamic bool      `json:"is_dynamic"`
}

func main() {
	os.MkdirAll("./sites", 0755)
	os.MkdirAll("./metadata", 0755) // Folder baru untuk menyimpan status server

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
	fmt.Printf("\n🔥 LOM-BOX INTELLIGENT ENGINE ONLINE\n")
	fmt.Printf("🛠  Mode: Automated Subdomain Server Provisioning\n")
	fmt.Printf("🔐 Admin: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	fmt.Printf("----------------------------------------------------------\n")

	log.Fatal(http.ListenAndServe(":"+PORT, nil))
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	cleanHost := strings.Split(host, ":")[0]

	if cleanHost == ADMIN_SUB+"."+BASE_DOMAIN || cleanHost == "localhost" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML)
		return
	}

	if strings.HasSuffix(cleanHost, "."+BASE_DOMAIN) {
		subdomain := strings.Split(cleanHost, ".")[0]
		userDir := filepath.Join("./sites", subdomain)

		if _, err := os.Stat(userDir); os.IsNotExist(err) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, "Subdomain %s belum dideploy.", subdomain)
			return
		}

		// UPGRADE: Jika request diarahkan ke /api/, Go akan bertindak sebagai backend otomatis
		if strings.HasPrefix(r.URL.Path, "/api/") {
			handleAutomatedBackend(w, r, subdomain)
			return
		}

		fs := http.FileServer(http.Dir(userDir))
		fs.ServeHTTP(w, r)
		return
	}
}

// Fitur Baru: Backend Otomatis yang melayani request dari file HTML user
func handleAutomatedBackend(w http.ResponseWriter, r *http.Request, sub string) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"status":    "active",
		"server_id": sub,
		"message":   "Auto-Backend responding for " + sub,
		"time":      time.Now().Format(time.RFC3339),
	}
	json.NewEncoder(w).Encode(response)
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	r.ParseMultipartForm(100 << 20)

	sub := strings.ToLower(r.FormValue("subdomain"))
	file, header, err := r.FormFile("file")
	if err != nil { return }
	defer file.Close()

	userDir := filepath.Join("./sites", sub)
	os.RemoveAll(userDir)
	os.MkdirAll(userDir, 0755)

	content, _ := io.ReadAll(file)
	
	// Analisa Otomatis: Cek apakah HTML butuh server dinamis
	isDynamic := false
	if strings.Contains(string(content), "/api/") || strings.Contains(string(content), "fetch") {
		isDynamic = true
	}

	if strings.HasSuffix(header.Filename, ".zip") {
		tmpPath := filepath.Join(userDir, "pkg.zip")
		os.WriteFile(tmpPath, content, 0644)
		extractZip(tmpPath, userDir)
		os.Remove(tmpPath)
	} else {
		os.WriteFile(filepath.Join(userDir, "index.html"), content, 0644)
	}

	// Simpan Metadata
	meta := SiteMeta{Name: sub, CreatedAt: time.Now(), IsDynamic: isDynamic}
	metaBody, _ := json.Marshal(meta)
	os.WriteFile(filepath.Join("./metadata", sub+".json"), metaBody, 0644)

	go createDNS(sub)
	fmt.Fprint(w, "Launch Success")
}

func extractZip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil { return err }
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
	return nil
}

func handleList(w http.ResponseWriter, r *http.Request) {
	entries, _ := os.ReadDir("./sites")
	var list []SiteMeta
	for _, e := range entries {
		if e.IsDir() {
			metaBody, _ := os.ReadFile(filepath.Join("./metadata", e.Name()+".json"))
			var m SiteMeta
			json.Unmarshal(metaBody, &m)
			list = append(list, m)
		}
	}
	json.NewEncoder(w).Encode(list)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	if sub != "" && sub != ADMIN_SUB {
		os.RemoveAll(filepath.Join("./sites", sub))
		os.Remove(filepath.Join("./metadata", sub+".json"))
		fmt.Fprint(w, "Deleted")
	}
}

func createDNS(subdomain string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	payload, _ := json.Marshal(map[string]interface{}{"type": "CNAME", "name": subdomain, "content": TUNNEL_HOST, "proxied": true})
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}

const dashboardHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>LOM-BOX | PRO PANEL</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style> body { background: #010409; color: #e6edf3; } </style>
</head>
<body class="p-6 md:p-12">
    <div class="max-w-3xl mx-auto">
        <header class="mb-10 flex justify-between items-center">
            <h1 class="text-3xl font-black italic">LOM-BOX <span class="text-blue-500">ENGINE</span></h1>
            <span class="text-[10px] border border-blue-500/50 text-blue-400 px-3 py-1 rounded-full">AUTO-SERVER MODE</span>
        </header>

        <div class="bg-[#0d1117] border border-[#30363d] p-8 rounded-3xl shadow-2xl mb-10">
            <input type="text" id="sub" placeholder="Subdomain Name" class="w-full bg-[#010409] border border-[#30363d] p-4 rounded-2xl mb-4 outline-none focus:border-blue-500 font-bold">
            <div class="border-2 border-dashed border-[#30363d] rounded-2xl p-10 text-center relative mb-6">
                <input type="file" id="file" class="absolute inset-0 opacity-0 cursor-pointer">
                <p class="text-sm font-bold">Drop ZIP or HTML</p>
                <p id="fname" class="text-xs text-gray-500 mt-2 italic font-mono"></p>
            </div>
            <button onclick="deploy()" id="btn" class="w-full bg-blue-600 p-4 rounded-2xl font-black text-white uppercase tracking-widest text-xs">Deploy Now</button>
        </div>

        <div id="list" class="space-y-3"></div>
    </div>

    <script>
        document.getElementById('file').onchange = function() { document.getElementById('fname').innerText = this.files[0].name; };
        async function load() {
            const res = await fetch('/api/list');
            const data = await res.json();
            const list = document.getElementById('list');
            list.innerHTML = '';
            data.forEach(s => {
                list.innerHTML += ` + "`" + `
                <div class="bg-[#0d1117] border border-[#30363d] p-5 rounded-2xl flex justify-between items-center">
                    <div>
                        <h3 class="font-bold text-sm">${s.name}.${BASE_DOMAIN}</h3>
                        ${s.is_dynamic ? '<span class="text-[8px] text-green-400 uppercase font-bold">● Intelligent Server Active</span>' : ''}
                    </div>
                    <div class="flex gap-2">
                        <a href="https://${s.name}.${BASE_DOMAIN}" target="_blank" class="bg-white text-black px-4 py-2 rounded-xl font-bold text-[10px]">OPEN</a>
                        <button onclick="del('${s.name}')" class="text-red-500 p-2"><i class="fas fa-trash"></i></button>
                    </div>
                </div>` + "`" + `;
            });
        }
        async function deploy() {
            const sub = document.getElementById('sub').value;
            const file = document.getElementById('file').files[0];
            if(!sub || !file) return;
            const fd = new FormData();
            fd.append('subdomain', sub);
            fd.append('file', file);
            await fetch('/api/deploy', { method: 'POST', body: fd });
            load();
        }
        async function del(s) { if(confirm('Delete?')) { await fetch('/api/delete?sub=' + s); load(); } }
        load();
    </script>
</body>
</html>
`
