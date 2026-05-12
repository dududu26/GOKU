package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUFiX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	TUNNEL_HOST  = "b239a460-9bbe-48e8-9655-d060007ebc08.cfargotunnel.com"
	BASE_DOMAIN  = "lombok26.biz.id"
	ADMIN_SUB    = "dark"
	PORT         = "9111"
	DB_FILE      = "db.json"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Order struct {
	Subdomain string `json:"sub"`
	LocalPort string `json:"port"`
	Rekening  string `json:"rek"`
	Bank      string `json:"bank"`
	Nama      string `json:"nama"`
}

type Database struct {
	Users  []User  `json:"users"`
	Orders []Order `json:"orders"`
}

var db Database

func init() {
	b, err := os.ReadFile(DB_FILE)
	if err == nil {
		json.Unmarshal(b, &db)
	}
}

func saveDB() {
	b, _ := json.MarshalIndent(db, "", "  ")
	os.WriteFile(DB_FILE, b, 0644)
}

func main() {
	http.HandleFunc("/", handleSmartRouting)
	http.HandleFunc("/api/register", handleRegister)
	http.HandleFunc("/api/login", handleLogin)
	http.HandleFunc("/api/buy", handleBuy)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)
	http.HandleFunc("/api/script", handleGetScript) // API DOWNLOAD AGEN

	fmt.Printf("\n[ LOM-BOX ENGINE V9.6 - READY TO DEPLOY ]\n")
	fmt.Printf("Admin: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	http.ListenAndServe(":"+PORT, nil)
}

func getSession(r *http.Request) string {
	c, err := r.Cookie("session")
	if err != nil { return "" }
	for _, u := range db.Users {
		if u.Username == c.Value { return u.Username }
	}
	return ""
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	u, p := r.FormValue("user"), r.FormValue("pass")
	if u == "" || p == "" { return }
	db.Users = append(db.Users, User{u, p})
	saveDB()
	fmt.Fprint(w, "SUCCESS")
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	u, p := r.FormValue("user"), r.FormValue("pass")
	for _, user := range db.Users {
		if user.Username == u && user.Password == p {
			http.SetCookie(w, &http.Cookie{
				Name: "session", Value: u, Path: "/", 
				Expires: time.Now().Add(24 * time.Hour), HttpOnly: true,
			})
			fmt.Fprint(w, "SUCCESS"); return
		}
	}
	http.Error(w, "Fail", 401)
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	if strings.HasPrefix(host, ADMIN_SUB+".") || host == "localhost:"+PORT {
		if getSession(r) == "" {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, authHTML); return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, dashboardHTML); return
	}
	fmt.Fprint(w, "LOM-BOX Cloud Engine Active.")
}

func handleBuy(w http.ResponseWriter, r *http.Request) {
	if getSession(r) == "" { http.Error(w, "Unauthorized", 401); return }
	sub := strings.ToLower(r.FormValue("sub"))
	port := r.FormValue("port")
	if sub == "" || port == "" { return }

	newOrder := Order{
		Subdomain: sub, LocalPort: port,
		Rekening: r.FormValue("rek"), Bank: r.FormValue("bank"), Nama: r.FormValue("nama"),
	}
	db.Orders = append(db.Orders, newOrder)
	saveDB()
	go createDNS(sub)
	fmt.Fprint(w, "Success")
}

func handleList(w http.ResponseWriter, r *http.Request) {
	if getSession(r) == "" { return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.Orders)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	if getSession(r) == "" { return }
	sub := r.URL.Query().Get("subdomain")
	for i, o := range db.Orders {
		if o.Subdomain == sub {
			db.Orders = append(db.Orders[:i], db.Orders[i+1:]...)
			saveDB()
			fmt.Fprint(w, "Deleted"); return
		}
	}
}

// FUNGSI PEMANGGIL AGEN.SH
func handleGetScript(w http.ResponseWriter, r *http.Request) {
	if getSession(r) == "" { return }
	sub := r.URL.Query().Get("sub")
	port := r.URL.Query().Get("port")

	script := fmt.Sprintf(`#!/bin/bash
# LOM-BOX AUTO-AGENT
# Subdomain: %s.%s
# Local Port: %s

if ! command -v cloudflared &> /dev/null; then
    echo "Installing Cloudflared..."
    pkg update && pkg upgrade -y
    pkg install cloudflared -y
fi

clear
echo "------------------------------------------------"
echo "  LOM-BOX TUNNEL CONNECTED                      "
echo "  URL: https://%s.%s                     "
echo "------------------------------------------------"
cloudflared tunnel --url http://localhost:%s`, sub, BASE_DOMAIN, port, sub, BASE_DOMAIN, port)

	w.Header().Set("Content-Disposition", "attachment; filename=connect_"+sub+".sh")
	w.Header().Set("Content-Type", "application/x-sh")
	fmt.Fprint(w, script)
}

func createDNS(sub string) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
	payload, _ := json.Marshal(map[string]interface{}{
		"type": "CNAME", "name": sub, "content": TUNNEL_HOST, "proxied": true,
	})
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)
}

const authHTML = `<!DOCTYPE html><html><head><script src="https://cdn.tailwindcss.com"></script></head><body class="bg-black text-white flex items-center justify-center h-screen"><div class="bg-zinc-900 p-8 rounded-3xl border border-zinc-800 w-80"><h1 class="text-2xl font-black text-amber-500 mb-6 italic">LOMBOX LOGIN</h1><input id="u" placeholder="User" class="w-full p-3 bg-black rounded-xl mb-3 border border-zinc-800 text-sm"><input id="p" type="password" placeholder="Pass" class="w-full p-3 bg-black rounded-xl mb-6 border border-zinc-800 text-sm"><button onclick="auth('login')" class="w-full bg-amber-600 p-3 rounded-xl font-bold mb-2">LOGIN</button><button onclick="auth('register')" class="w-full bg-zinc-800 p-3 rounded-xl font-bold text-xs">REGISTER</button></div><script>async function auth(t){const r=await fetch('/api/'+t+'?user='+u.value+'&pass='+p.value);if(r.ok)location.reload();else alert('Error')}</script></body></html>`

const dashboardHTML = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>DARK PANEL | LOM-BOX</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css">
    <style>
        body { background: #010409; color: #c9d1d9; font-family: 'Inter', sans-serif; }
        .glass { background: #0d1117; border: 1px solid #30363d; border-radius: 16px; }
        .input-box { background: #000; border: 1px solid #30363d; padding: 12px; border-radius: 10px; width: 100%; color: white; outline: none; font-size: 13px; }
    </style>
</head>
<body class="p-6">
    <div class="max-w-xl mx-auto">
        <header class="flex justify-between items-center mb-8">
            <h1 class="text-2xl font-bold italic text-white">LOM<span class="text-amber-500">BOX</span></h1>
            <button onclick="document.cookie='session=;Max-Age=0;path=/';location.reload()" class="text-xs bg-red-900/10 text-red-500 px-3 py-1 rounded border border-red-500/20">LOGOUT</button>
        </header>

        <div class="glass p-6 mb-8 border-t-2 border-amber-500">
            <h2 class="text-xs font-bold mb-4 text-amber-500 uppercase tracking-widest">Beli Subdomain & DNS Sync</h2>
            <div class="space-y-3">
                <input type="text" id="sub" placeholder="Nama Subdomain" class="input-box">
                <input type="text" id="port" placeholder="Port Lokal Anda (Contoh: 8080)" class="input-box">
                <input type="text" id="bank" placeholder="E-Wallet / Bank" class="input-box">
                <input type="text" id="rek" placeholder="Nomor Rekening" class="input-box">
                <input type="text" id="nama" placeholder="Atas Nama" class="input-box">
                <button onclick="buy()" id="btn" class="w-full bg-amber-600 text-white p-3 rounded-xl font-bold text-xs uppercase hover:bg-amber-500">DAFTARKAN SEKARANG</button>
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
            data.forEach(o => {
                list.innerHTML += ` + "`" + `
                <div class="glass p-4 border-l-4 border-amber-500 flex justify-between items-center">
                    <div>
                        <p class="font-bold text-white text-sm">${o.sub}.lombok26.biz.id</p>
                        <p class="text-[10px] text-zinc-500 mt-1 uppercase">Target Port: ${o.port} | Owner: ${o.nama}</p>
                        <div class="flex gap-2 mt-3">
                            <a href="/api/script?sub=${o.sub}&port=${o.port}" class="bg-zinc-800 text-zinc-300 px-3 py-1 rounded-lg text-[9px] font-bold border border-zinc-700 hover:bg-white hover:text-black transition-all">GET AGENT.SH</a>
                            <a href="https://${o.sub}.lombok26.biz.id" target="_blank" class="bg-amber-500/10 text-amber-500 px-3 py-1 rounded-lg text-[9px] font-bold border border-amber-500/20">VISIT SITE</a>
                        </div>
                    </div>
                    <button onclick="del('${o.sub}')" class="text-red-500 p-2 hover:bg-red-500/10 rounded-full transition-all"><i class="fas fa-trash-alt"></i></button>
                </div>` + "`" + `;
            });
        }

        async function buy() {
            const btn = document.getElementById('btn');
            btn.innerText = "SINKRONISASI CLOUDFLARE...";
            const params = new URLSearchParams();
            params.append('sub', document.getElementById('sub').value);
            params.append('port', document.getElementById('port').value);
            params.append('bank', document.getElementById('bank').value);
            params.append('rek', document.getElementById('rek').value);
            params.append('nama', document.getElementById('nama').value);

            const r = await fetch('/api/buy', { method: 'POST', body: params });
            if(r.ok) {
                btn.innerText = "BERHASIL TERDAFTAR!";
                setTimeout(() => { btn.innerText = "DAFTARKAN SEKARANG"; load(); }, 1500);
            }
        }

        async function del(s) {
            if(confirm('Hapus Subdomain & DNS Record?')) {
                await fetch('/api/delete?subdomain=' + s);
                load();
            }
        }
        load();
    </script>
</body>
</html>`
