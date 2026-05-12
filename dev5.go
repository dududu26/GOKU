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

	fmt.Printf("\n")
	fmt.Printf("██╗      ██████╗ ███╗   ███╗      ██████╗  ██████╗ ██╗  ██╗\n")
	fmt.Printf("██║     ██╔═══██╗████╗ ████║      ██╔══██╗██╔═══██╗╚██╗██╔╝\n")
	fmt.Printf("██║     ██║   ██║██╔████╔██║█████╗██████╔╝██║   ██║ ╚███╔╝ \n")
	fmt.Printf("██║     ██║   ██║██║╚██╔╝██║╚════╝██╔══██╗██║   ██║ ██╔██╗ \n")
	fmt.Printf("███████╗╚██████╔╝██║ ╚═╝ ██║      ██████╔╝╚██████╔╝██╔╝ ██╗\n")
	fmt.Printf("╚══════╝ ╚═════╝ ╚═╝     ╚═╝      ╚═════╝  ╚═════╝ ╚═╝  ╚═╝\n")
	fmt.Printf("\n🔥 LOM-BOX HYBRID ENGINE V6: ULTIMATE DEPLOYER\n")
	fmt.Printf("🚀 Status: Stable (Multi-File & Folder Support)\n")
	fmt.Printf("📡 Port: %s | Admin: https://%s.%s\n", PORT, ADMIN_SUB, BASE_DOMAIN)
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
			fmt.Fprintf(w, "Proyek '%s' tidak ditemukan.", subdomain)
			return
		}

		// Menjalankan File Server dengan deteksi mime-type otomatis
		fs := http.FileServer(http.Dir(userDir))
		fs.ServeHTTP(w, r)
		return
	}

	fmt.Fprint(w, "LOM-BOX Engine: Access denied.")
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	
	err := r.ParseMultipartForm(150 << 20) // Limit naik ke 150MB
	if err != nil { return }

	sub := strings.ToLower(r.FormValue("subdomain"))
	if sub == "" { return }

	userDir := filepath.Join("./sites", sub)
	
	// Mode: Overwrite Clean (Menghapus lama agar file navigasi tidak bentrok)
	os.RemoveAll(userDir)
	os.MkdirAll(userDir, 0755)

	formdata := r.MultipartForm
	files := formdata.File["files"]

	for _, header := range files {
		file, err := header.Open()
		if err != nil { continue }

		// Deteksi apakah ini ZIP atau file biasa
		if strings.HasSuffix(strings.ToLower(header.Filename), ".zip") {
			tmpPath := filepath.Join(userDir, "upload.zip")
			f, _ := os.Create(tmpPath)
			io.Copy(f, file)
			f.Close()
			extractZip(tmpPath, userDir)
			os.Remove(tmpPath)
		} else {
			// Simpan file dengan mempertahankan struktur folder jika ada
			targetPath := filepath.Join(userDir, header.Filename)
			os.MkdirAll(filepath.Dir(targetPath), 0755)
			
			dst, err := os.Create(targetPath)
			if err == nil {
				io.Copy(dst, file)
				dst.Close()
			}
		}
		file.Close()
	}

	go createDNS(sub)
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Deploy Success")
}

func handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" { return }
	var data ProjectData
	json.NewDecoder(r.Body).Decode(&data)
	data.Updated = time.Now().Unix()
	sub := r.URL.Query().Get("sub")
	dbPath := filepath.Join("./sites", sub, "db_permanen.json")
	fileData, _ := json.MarshalIndent(data, "", "  ")
	os.WriteFile(dbPath, fileData, 0644)
	fmt.Fprint(w, `{"status":"ok"}`)
}

func handleGetSettings(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	data, err := os.ReadFile(filepath.Join("./sites", sub, "db_permanen.json"))
	if err != nil {
		fmt.Fprint(w, `{"wa":"", "rekening":""}`)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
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
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <title>LOM-BOX V6 | MASTER ENGINE</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>
        body { background: #010409; color: #c9d1d9; font-family: sans-serif; }
        .glass { background: #0d1117; border: 1px solid #30363d; border-radius: 12px; }
        input[type="file"]::file-selector-button { display: none; }
    </style>
</head>
<body class="p-4">
    <div class="max-w-xl mx-auto">
        <div class="flex justify-between items-center mb-6">
            <h1 class="text-xl font-bold tracking-tight">LOM-BOX <span class="text-blue-500 underline">V6</span></h1>
            <span class="text-[10px] bg-green-500/20 text-green-500 px-2 py-1 rounded border border-green-500/30">ENGINE ACTIVE</span>
        </div>

        <div class="glass p-5 mb-6 shadow-xl">
            <p class="text-[10px] text-gray-500 font-bold mb-4 uppercase tracking-widest">Global Deployer</p>
            
            <div class="space-y-4">
                <input type="text" id="sub" placeholder="Subdomain (contoh: panel-v1)" class="w-full bg-[#0d1117] border border-[#30363d] p-3 rounded-lg text-sm outline-none focus:border-blue-500">
                
                <div id="drop-area" class="border-2 border-dashed border-[#30363d] rounded-lg p-10 text-center relative hover:bg-blue-500/5 transition-all">
                    <input type="file" id="file" multiple class="absolute inset-0 opacity-0 cursor-pointer">
                    <i class="fas fa-file-export text-2xl text-gray-600 mb-2"></i>
                    <p class="text-xs text-gray-400" id="fn">Klik untuk pilih banyak file sekaligus</p>
                    <p class="text-[9px] text-gray-600 mt-1 italic">Atau masukkan ZIP jika banyak folder</p>
                </div>

                <button onclick="deploy()" id="btn" class="w-full bg-blue-600 hover:bg-blue-500 text-white p-3 rounded-lg font-bold text-sm transition-all shadow-lg">PUSH TO SERVER</button>
            </div>
        </div>

        <div id="list" class="space-y-2"></div>
    </div>

    <script>
        const fileInput = document.getElementById('file');
        fileInput.onchange = e => {
            const count = e.target.files.length;
            document.getElementById('fn').innerHTML = "<span class='text-blue-500 font-bold'>" + count + " File Terpilih</span><br><span class='text-[10px] text-gray-500'>" + e.target.files[0].name + "...</span>";
        };

        async function load() {
            const res = await fetch('/api/list');
            const data = await res.json();
            const list = document.getElementById('list');
            list.innerHTML = '';
            data.forEach(s => {
                list.innerHTML += ` + "`" + `
                <div class="glass p-3 flex justify-between items-center border-l-4 border-l-blue-500">
                    <div class="overflow-hidden">
                        <p class="text-xs font-bold text-white truncate">${s}.${BASE_DOMAIN}</p>
                        <p class="text-[9px] text-gray-500">Path: /sites/${s}</p>
                    </div>
                    <div class="flex gap-2">
                        <a href="https://${s}.${BASE_DOMAIN}" target="_blank" class="bg-white text-black text-[10px] px-3 py-1 rounded font-bold">OPEN</a>
                        <button onclick="del('${s}')" class="text-red-500 px-2 text-xs"><i class="fas fa-trash"></i></button>
                    </div>
                </div>` + "`" + `;
            });
        }

        async function deploy() {
            const sub = document.getElementById('sub').value;
            const files = fileInput.files;
            const btn = document.getElementById('btn');

            if(!sub || files.length === 0) return alert('Subdomain dan File tidak boleh kosong!');

            btn.disabled = true;
            btn.innerHTML = "<i class='fas fa-spinner animate-spin'></i> UPLOADING...";

            const fd = new FormData();
            fd.append('subdomain', sub);
            for(let i=0; i<files.length; i++) {
                fd.append('files', files[i]);
            }

            try {
                const res = await fetch('/api/deploy', { method: 'POST', body: fd });
                if(res.ok) {
                    alert('Sukses Deploy!');
                    document.getElementById('sub').value = '';
                    fileInput.value = '';
                    document.getElementById('fn').innerText = 'Klik untuk pilih banyak file sekaligus';
                    load();
                }
            } catch(e) { alert('Error Connection'); }
            
            btn.disabled = false;
            btn.innerHTML = "PUSH TO SERVER";
        }

        async function del(s) {
            if(confirm('Hapus ' + s + '?')) { await fetch('/api/delete?sub=' + s); load(); }
        }
        load();
    </script>
</body>
</html>
`
