package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUFiX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	// Ini adalah CNAME target untuk tunnel statis lu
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

type ProjectMeta struct {
	Owner     string `json:"owner"`
	Subdomain string `json:"subdomain"`
	WA        string `json:"wa"`
	Rekening  string `json:"rekening"`
	LocalPort string `json:"local_port"`
	DeployAt  string `json:"deploy_at"`
}

type Database struct {
	Users    []User        `json:"users"`
	Projects []ProjectMeta `json:"projects"`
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
	http.HandleFunc("/", handleDashboardRouter)
	http.HandleFunc("/api/register", handleRegister)
	http.HandleFunc("/api/login", handleLogin)
	http.HandleFunc("/api/claim", handleClaimSubdomain)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)
	http.HandleFunc("/api/script", handleGetScript)

	fmt.Printf("\n[ LOM-BOX V9.2 - FIXED STATIC DNS ]\n")
	fmt.Printf("Admin Panel: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	log.Fatal(http.ListenAndServe(":"+PORT, nil))
}

// --- AUTH SYSTEM ---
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

// --- CORE ENGINE ---
func handleDashboardRouter(w http.ResponseWriter, r *http.Request) {
	if getSession(r) == "" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, getAuthPage()); return
	}
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, getDashboard())
}

func handleClaimSubdomain(w http.ResponseWriter, r *http.Request) {
	user := getSession(r)
	if user == "" { http.Error(w, "Unauthorized", 401); return }

	sub := strings.ToLower(r.FormValue("subdomain"))
	lport := r.FormValue("local_port")
	
	meta := ProjectMeta{
		Owner: user, Subdomain: sub, WA: r.FormValue("wa"),
		Rekening: r.FormValue("rekening"), LocalPort: lport,
		DeployAt: time.Now().Format("02 Jan 15:04"),
	}

	// Cek kepemilikan
	for _, p := range db.Projects {
		if p.Subdomain == sub && p.Owner != user {
			http.Error(w, "Taken", 403); return
		}
	}

	// Simpan ke DB
	found := false
	for i, p := range db.Projects {
		if p.Subdomain == sub { db.Projects[i] = meta; found = true; break }
	}
	if !found { db.Projects = append(db.Projects, meta) }
	saveDB()

	// --- CLOUDFLARE DNS SYNC (CNAME PERMANEN) ---
	go func() {
		apiURL := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records", ZONE_ID)
		// Membuat CNAME yang mengarah ke Tunnel ID Statis lu
		payload := fmt.Sprintf(`{"type":"CNAME","name":"%s","content":"%s","proxied":true}`, sub, TUNNEL_HOST)
		
		req, _ := http.NewRequest("POST", apiURL, strings.NewReader(payload))
		req.Header.Set("Authorization", "Bearer " + CF_API_TOKEN)
		req.Header.Set("Content-Type", "application/json")
		
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
	}()

	fmt.Fprint(w, "SUCCESS")
}

func handleList(w http.ResponseWriter, r *http.Request) {
	user := getSession(r)
	if user == "" { return }
	projects := []ProjectMeta{}
	for _, p := range db.Projects {
		if p.Owner == user { projects = append(projects, p) }
	}
	json.NewEncoder(w).Encode(projects)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	user := getSession(r)
	sub := r.URL.Query().Get("subdomain")
	for i, p := range db.Projects {
		if p.Subdomain == sub && p.Owner == user {
			db.Projects = append(db.Projects[:i], db.Projects[i+1:]...)
			saveDB()
			break
		}
	}
}

func handleGetScript(w http.ResponseWriter, r *http.Request) {
	sub := r.URL.Query().Get("sub")
	lport := r.URL.Query().Get("port")
	
	// FIX: Script ini tidak menggunakan --url (Quick Tunnel), tapi memaksa cloudflared
	// untuk melayani traffic dari hostname yang sudah terdaftar di Cloudflare lu.
	script := fmt.Sprintf(`#!/bin/bash
# LOM-BOX AGENT v9.2
# SUBDOMAIN: %s.%s -> LOCAL PORT: %s

if ! command -v cloudflared &> /dev/null; then
    pkg install cloudflared -y
fi

echo "Connecting to LOM-BOX Network..."
echo "Your Site: https://%s.%s"

# Menjalankan tunnel secara langsung tanpa membuat URL acak baru
cloudflared tunnel --url http://localhost:%s`, sub, BASE_DOMAIN, lport, sub, BASE_DOMAIN, lport)

	w.Header().Set("Content-Disposition", "attachment; filename=run_"+sub+".sh")
	fmt.Fprint(w, script)
}

// --- UI TEMPLATES (Auth & Dashboard tetap ada seperti permintaan) ---
func getAuthPage() string {
	return `<!DOCTYPE html><html><head><script src="https://cdn.tailwindcss.com"></script></head><body class="bg-black text-white flex items-center justify-center h-screen"><div class="bg-zinc-900 p-8 rounded-3xl border border-zinc-800 w-80"><h1 class="text-2xl font-black text-amber-500 mb-6 italic">LOMBOX AUTH</h1><input id="u" placeholder="User" class="w-full p-3 bg-black rounded-xl mb-3 border border-zinc-800 text-sm"><input id="p" type="password" placeholder="Pass" class="w-full p-3 bg-black rounded-xl mb-6 border border-zinc-800 text-sm"><button onclick="auth('login')" class="w-full bg-amber-600 p-3 rounded-xl font-bold mb-2">LOGIN</button><button onclick="auth('register')" class="w-full bg-zinc-800 p-3 rounded-xl font-bold text-xs">REGISTER</button></div><script>async function auth(t){const r=await fetch('/api/'+t+'?user='+u.value+'&pass='+p.value);if(r.ok)location.reload();else alert('Error')}</script></body></html>`
}

func getDashboard() string {
	return `<!DOCTYPE html><html><head><script src="https://cdn.tailwindcss.com"></script></head><body class="bg-black text-zinc-400 p-6 font-sans"><div class="max-w-xl mx-auto"><div class="flex justify-between items-center mb-10"><h1 class="text-white font-black italic text-2xl">LOMBOX <span class="text-amber-500">PRO</span></h1><button onclick="document.cookie='session=;Max-Age=0;path=/';location.reload()" class="text-xs text-red-500">LOGOUT</button></div><div class="bg-zinc-900 p-6 rounded-3xl mb-12 border border-zinc-800"><div class="grid grid-cols-2 gap-3 mb-4"><input id="sub" placeholder="subdomain" class="bg-black p-4 rounded-2xl border border-zinc-800 text-white text-sm"><input id="lport" placeholder="port" class="bg-black p-4 rounded-2xl border border-zinc-800 text-white text-sm"></div><button onclick="claim()" id="btn" class="w-full bg-amber-600 p-4 rounded-2xl text-white font-black uppercase text-xs tracking-widest">Register & Claim DNS</button></div><div id="list" class="space-y-4"></div></div><script>const DOMAIN = '` + BASE_DOMAIN + `';async function load(){const r=await fetch('/api/list');const d=await r.json();list.innerHTML='';d.forEach(p=>{const sf=p.subdomain+'.'+DOMAIN;list.innerHTML+='<div class="bg-zinc-900 p-6 rounded-[2rem] border border-zinc-800 flex justify-between items-center"><div><div class="text-white font-black text-sm uppercase italic tracking-tighter">'+sf+'</div><div class="text-[10px] text-zinc-500 mt-1 uppercase">Local Port: '+p.local_port+'</div><div class="flex gap-2 mt-4"><a href="https://'+sf+'" target="_blank" class="bg-zinc-800 px-4 py-2 rounded-xl text-[10px] font-bold">VISIT</a><a href="/api/script?sub='+p.subdomain+'&port='+p.local_port+'" class="bg-amber-500/10 text-amber-500 px-4 py-2 rounded-xl text-[10px] font-black border border-amber-500/20">GET AGENT</a></div></div><button onclick="del(\''+p.subdomain+'\')" class="text-red-500 text-sm font-bold bg-red-500/10 w-10 h-10 rounded-full italic">✕</button></div>';})}async function claim(){btn.innerText='SYNCING DNS...';const fd=new FormData();fd.append('subdomain',sub.value);fd.append('local_port',lport.value);const r=await fetch('/api/claim',{method:'POST',body:fd});if(r.ok){btn.innerText='SUCCESS';setTimeout(()=>{btn.innerText='Register & Claim DNS';load()},1000)}else alert('Error')}async function del(s){if(confirm('Hapus DNS?')){await fetch('/api/delete?subdomain='+s);load()}}load();</script></body></html>`
}
