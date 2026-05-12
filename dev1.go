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
	// Inisialisasi folder utama
	os.MkdirAll("./sites", 0755)

	// Routing API & Web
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
	fmt.Printf("\n🚀 LOM-BOX PaaS ENGINE ONLINE\n")
	fmt.Printf("📂 Storage: ./sites\n")
	fmt.Printf("⚡ Port: %s\n", PORT)
	fmt.Printf("🔐 Admin: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	fmt.Printf("----------------------------------------------------------\n")

	server := &http.Server{
		Addr:         ":" + PORT,
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	}

	log.Fatal(server.ListenAndServe())
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	cleanHost := strings.Split(host, ":")[0]

	// 1. Admin Dashboard Logic
	if cleanHost == ADMIN_SUB+"."+BASE_DOMAIN || cleanHost == "localhost" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML)
		return
	}

	// 2. User Subdomain Logic
	if strings.HasSuffix(cleanHost, "."+BASE_DOMAIN) {
		subdomain := strings.Split(cleanHost, ".")[0]
		if subdomain != ADMIN_SUB {
			userDir := filepath.Join("./sites", subdomain)
			
			// Cek apakah folder user ada
			if _, err := os.Stat(userDir); os.IsNotExist(err) {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "Site %s tidak ditemukan di LOM-BOX.", subdomain)
				return
			}

			// Serving static files dengan deteksi MIME otomatis
			fs := http.FileServer(http.Dir(userDir))
			fs.ServeHTTP(w, r)
			log.Printf("[ACCESS] Subdomain: %s | Path: %s\n", subdomain, r.URL.Path)
			return
		}
	}

	fmt.Fprint(w, "LOM-BOX PaaS: Use your assigned subdomain to access your project.")
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parsing Form
	err := r.ParseMultipartForm(100 << 20) // Max 100MB
	if err != nil {
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	sub := strings.ToLower(r.FormValue("subdomain"))
	if sub == ADMIN_SUB || sub == "" {
		http.Error(w, "Invalid subdomain name", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to get file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	userDir := filepath.Join("./sites", sub)
	log.Printf("[DEPLOY] Project: %s | File: %s\n", sub, header.Filename)

	// Persiapan Folder
	os.RemoveAll(userDir)
	os.MkdirAll(userDir, 0755)

	if strings.HasSuffix(strings.ToLower(header.Filename), ".zip") {
		// Simpan ZIP sementara
		tmpPath := filepath.Join(userDir, "upload_tmp.zip")
		tmpFile, _ := os.Create(tmpPath)
		io.Copy(tmpFile, file)
		tmpFile.Close()

		// Ekstrak ZIP
		err := extractZip(tmpPath, userDir)
		if err != nil {
			log.Printf("[ERROR] Extraction failed for %s: %v\n", sub, err)
			http.Error(w, "Extraction failed", http.StatusInternalServerError)
			return
		}
		os.Remove(tmpPath)
	} else {
		// Jika file tunggal (index.html)
		dstPath := filepath.Join(userDir, "index.html")
		dst, _ := os.Create(dstPath)
		defer dst.Close()
		io.Copy(dst, file)
	}

	// Otomatisasi DNS Cloudflare di latar belakang
	go createDNS(sub)

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Deployment Successful")
}

func extractZip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fpath := filepath.Join(dest, f.Name)

		// Cegah Zip Slip Vulnerability
		if !strings.HasPrefix(fpath, filepath.Clean(dest)+string(os.PathSeparator)) {
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, os.ModePerm)
			continue
		}

		if err = os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()

		if err != nil {
			return err
		}

		// Otomatisasi: Jika file adalah script, berikan izin eksekusi
		if strings.HasSuffix(fpath, ".sh") || strings.HasSuffix(fpath, ".py") {
			os.Chmod(fpath, 0755)
		}
	}
	return nil
}

func handleList(w http.ResponseWriter, r *http.Request) {
	entries, _ := os.ReadDir("./sites")
	var subs []string
	for _, e := range entries {
		if e.IsDir() {
			subs = append(subs, e.Name())
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	if sub != "" && sub != ADMIN_SUB {
		path := filepath.Join("./sites", sub)
		os.RemoveAll(path)
		log.Printf("[DELETE] Project %s has been removed.\n", sub)
		fmt.Fprint(w, "Deleted")
	}
}

func createDNS(subdomain string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	
	// Payload untuk Cloudflare
	data := map[string]interface{}{
		"type":    "CNAME",
		"name":    subdomain,
		"content": TUNNEL_HOST,
		"proxied": true,
		"ttl":     1,
	}
	
	payload, _ := json.Marshal(data)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[DNS-ERR] Cloudflare API unreachable for %s\n", subdomain)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
		log.Printf("[DNS-OK] CNAME created for %s.%s\n", subdomain, BASE_DOMAIN)
	} else {
		log.Printf("[DNS-INFO] Record for %s might already exist.\n", subdomain)
	}
}

const dashboardHTML = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>LOM-BOX | DARK PANEL</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <style>
        body { background-color: #0d1117; color: #c9d1d9; }
        .glass { background: rgba(22, 27, 34, 0.8); backdrop-filter: blur(10px); border: 1px solid #30363d; }
        .btn-deploy { background: linear-gradient(90deg, #238636 0%, #2ea043 100%); transition: 0.3s; }
        .btn-deploy:hover { opacity: 0.8; transform: translateY(-1px); }
    </style>
</head>
<body class="p-4 md:p-10 font-sans">
    <div class="max-w-2xl mx-auto">
        <header class="flex justify-between items-center mb-10">
            <div>
                <h1 class="text-3xl font-black tracking-tighter italic text-white">LOM-BOX <span class="text-blue-500">PRO</span></h1>
                <p class="text-xs font-mono text-gray-500">Automated PaaS Engine v2.0</p>
            </div>
            <div class="text-right">
                <span class="bg-green-900 text-green-300 text-[10px] px-2 py-1 rounded-full border border-green-700">ENGINE ACTIVE</span>
            </div>
        </header>

        <section class="glass p-6 rounded-3xl mb-8 shadow-2xl">
            <h2 class="text-sm font-bold mb-4 flex items-center gap-2">
                <i class="fas fa-cloud-upload-alt text-blue-500"></i> QUICK DEPLOY
            </h2>
            <div class="space-y-4">
                <input type="text" id="sub" placeholder="Enter subdomain (e.g., mysite)" 
                    class="w-full bg-[#0d1117] border border-[#30363d] p-4 rounded-2xl outline-none focus:border-blue-500 transition-all text-white">
                
                <div class="relative border-2 border-dashed border-[#30363d] rounded-2xl p-8 text-center hover:border-blue-500 transition-all">
                    <input type="file" id="file" class="absolute inset-0 w-full h-full opacity-0 cursor-pointer">
                    <i class="fas fa-file-archive text-3xl mb-2 text-gray-600"></i>
                    <p class="text-sm text-gray-400">Drop ZIP or HTML file here</p>
                    <p id="file-name" class="text-xs text-blue-400 mt-2 font-mono"></p>
                </div>

                <button onclick="deploy()" id="btn" class="btn-deploy w-full p-4 rounded-2xl font-black uppercase text-sm text-white shadow-lg">
                    Launch Project
                </button>
            </div>
        </section>

        <section>
            <h2 class="text-sm font-bold mb-4 flex items-center gap-2">
                <i class="fas fa-server text-gray-500"></i> ACTIVE INSTANCES
            </h2>
            <div id="list" class="grid gap-3"></div>
        </section>
    </div>

    <script>
        document.getElementById('file').onchange = function() {
            document.getElementById('file-name').innerText = this.files[0].name;
        };

        async function load() {
            const res = await fetch('/api/list');
            const data = await res.json();
            const list = document.getElementById('list');
            list.innerHTML = '';
            if(data.length === 0) {
                list.innerHTML = '<p class="text-center text-gray-600 py-10 text-xs italic">No instances running</p>';
                return;
            }
            data.forEach(s => {
                list.innerHTML += ` + "`" + `
                <div class="glass p-4 rounded-2xl flex justify-between items-center group">
                    <div>
                        <p class="text-sm font-bold text-white">${s}.lombok26.biz.id</p>
                        <p class="text-[10px] text-gray-500 font-mono">Port: 80 (Cloudflare Proxied)</p>
                    </div>
                    <div class="flex gap-2">
                        <a href="https://${s}.lombok26.biz.id" target="_blank" 
                            class="bg-[#21262d] p-2 px-4 rounded-xl text-[10px] font-bold hover:bg-blue-600 transition-all">VISIT</a>
                        <button onclick="del('${s}')" 
                            class="bg-[#21262d] p-2 px-3 rounded-xl text-red-500 hover:bg-red-900 transition-all">
                            <i class="fas fa-trash-alt text-xs"></i>
                        </button>
                    </div>
                </div>` + "`" + `;
            });
        }

        async function deploy() {
            const sub = document.getElementById('sub').value;
            const file = document.getElementById('file').files[0];
            if(!sub || !file) return alert('Subdomain and File required!');

            const fd = new FormData();
            fd.append('subdomain', sub);
            fd.append('file', file);

            const btn = document.getElementById('btn');
            btn.disabled = true;
            btn.innerText = "PROVISIONING...";

            try {
                const res = await fetch('/api/deploy', { method: 'POST', body: fd });
                if(res.ok) {
                    document.getElementById('sub').value = '';
                    document.getElementById('file-name').innerText = '';
                    alert('Success: Site is live!');
                } else {
                    alert('Deployment Failed');
                }
            } catch(e) {
                alert('Error connecting to engine');
            } finally {
                btn.disabled = false;
                btn.innerText = "Launch Project";
                load();
            }
        }

        async function del(s) {
            if(confirm('Terminate instance ' + s + '?')) {
                await fetch('/api/delete?sub=' + s);
                load();
            }
        }
        load();
    </script>
</body>
</html>
`
