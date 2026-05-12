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
	CF_API_TOKEN = "cfut_jziLAO6t7dvQXhQGZpNquLtoPDo3CWBAkv6YUFiX0e29438d"
	ZONE_ID      = "808a6180b8d3da5ff2429cd850fbbc0f"
	TUNNEL_HOST  = "b239a460-9bbe-48e8-9655-d060007ebc08.cfargotunnel.com"
	BASE_DOMAIN  = "lombok26.biz.id"
	ADMIN_SUB    = "dark"
	PORT         = "9111"
)

type ProjectMeta struct {
	Subdomain string `json:"subdomain"`
	WA        string `json:"wa"`
	Rekening  string `json:"rekening"`
	DeployAt  string `json:"deploy_at"`
}

func main() {
	os.MkdirAll("./sites", 0755)
	http.HandleFunc("/", handleSmartRouting)
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/list", handleList)
	http.HandleFunc("/api/delete", handleDelete)

	fmt.Println("\n[ LOM-BOX ENGINE V6.5 PRO ]")
	fmt.Printf("Admin: https://%s.%s\n", ADMIN_SUB, BASE_DOMAIN)
	log.Fatal(http.ListenAndServe(":"+PORT, nil))
}

func handleSmartRouting(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	cleanHost := strings.Split(host, ":")[0]
	if cleanHost == ADMIN_SUB+"."+BASE_DOMAIN || cleanHost == "localhost" {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, getDashboard())
		return
	}
	if strings.HasSuffix(cleanHost, "."+BASE_DOMAIN) {
		sub := strings.Split(cleanHost, ".")[0]
		userDir := filepath.Join("./sites", sub)
		if _, err := os.Stat(userDir); os.IsNotExist(err) {
			w.WriteHeader(404)
			fmt.Fprintf(w, "Proyek '%s' tidak aktif.", sub)
			return
		}
		http.FileServer(http.Dir(userDir)).ServeHTTP(w, r)
	}
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	sub := strings.ToLower(r.FormValue("subdomain"))
	file, header, err := r.FormFile("file")
	if err != nil || sub == "" {
		http.Error(w, "Gagal", 400)
		return
	}
	defer file.Close()
	userDir := filepath.Join("./sites", sub)
	os.RemoveAll(userDir)
	os.MkdirAll(userDir, 0755)
	meta := ProjectMeta{
		Subdomain: sub,
		WA:        r.FormValue("wa"),
		Rekening:  r.FormValue("rekening"),
		DeployAt:  time.Now().Format("02 Jan 15:04"),
	}
	mj, _ := json.Marshal(meta)
	os.WriteFile(filepath.Join(userDir, "metadata.json"), mj, 0644)
	if strings.HasSuffix(header.Filename, ".zip") {
		b, _ := io.ReadAll(file)
		zr, _ := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		for _, f := range zr.File {
			p := filepath.Join(userDir, f.Name)
			if f.FileInfo().IsDir() { os.MkdirAll(p, 0755); continue }
			os.MkdirAll(filepath.Dir(p), 0755)
			dst, _ := os.Create(p)
			src, _ := f.Open()
			io.Copy(dst, src)
			dst.Close(); src.Close()
		}
	} else {
		dst, _ := os.Create(filepath.Join(userDir, "index.html"))
		io.Copy(dst, file); dst.Close()
	}
	go func() {
		payload := fmt.Sprintf(`{"type":"CNAME","name":"%s","content":"%s","proxied":true}`, sub, TUNNEL_HOST)
		req, _ := http.NewRequest("POST", "https://api.cloudflare.com/client/v4/zones/"+ZONE_ID+"/dns_records", strings.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+CF_API_TOKEN)
		req.Header.Set("Content-Type", "application/json")
		http.DefaultClient.Do(req)
	}()
	fmt.Fprint(w, "SUCCESS")
}

func handleList(w http.ResponseWriter, r *http.Request) {
	files, _ := os.ReadDir("./sites")
	res := []ProjectMeta{}
	for _, f := range files {
		if f.IsDir() {
			var m ProjectMeta
			b, _ := os.ReadFile(filepath.Join("./sites", f.Name(), "metadata.json"))
			json.Unmarshal(b, &m)
			if m.Subdomain == "" { m.Subdomain = f.Name() }
			res = append(res, m)
		}
	}
	json.NewEncoder(w).Encode(res)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	os.RemoveAll(filepath.Join("./sites", r.URL.Query().Get("subdomain")))
	fmt.Fprint(w, "DELETED")
}

func getDashboard() string {
    // Teknik paling aman agar tidak error syntax saat copy-paste di terminal
	h := []string{
		"<!DOCTYPE html><html lang='en'><head><meta charset='UTF-8'><title>DARKPANEL</title>",
		"<script src='https://cdn.tailwindcss.com'></script><style>body{background:#020617;color:#f8fafc}.glass{background:rgba(15,23,42,0.8);border:1px solid #334155}</style></head>",
		"<body class='p-5 md:p-10'><div class='max-w-2xl mx-auto'><div class='flex justify-between mb-10 items-center'>",
		"<div><h1 class='text-2xl font-black italic'>DARK<span class='text-blue-500'>PANEL</span></h1></div>",
		"<div class='text-[10px] text-green-500 font-bold uppercase animate-pulse'>● Online</div></div>",
		"<div class='glass p-8 rounded-3xl mb-10'><h2 class='text-blue-400 text-xs font-black mb-6 uppercase'>New Instance</h2>",
		"<div class='grid grid-cols-2 gap-4 mb-4'><input type='text' id='sub' placeholder='subdomain' class='bg-black border border-slate-800 p-3 rounded-xl text-sm'>",
		"<input type='text' id='wa' placeholder='WhatsApp' class='bg-black border border-slate-800 p-3 rounded-xl text-sm'></div>",
		"<input type='text' id='rek' placeholder='Payment' class='w-full bg-black border border-slate-800 p-3 rounded-xl text-sm mb-6'>",
		"<div class='flex gap-4'><input type='file' id='fil' class='hidden'><button onclick='document.getElementById(\"fil\").click()' class='flex-1 bg-slate-800 p-3 rounded-xl text-xs'>FILE</button>",
		"<button onclick='deploy()' id='btn' class='flex-1 bg-blue-600 p-3 rounded-xl font-black text-xs uppercase'>Launch</button></div></div>",
		"<div id='list' class='space-y-4'></div></div><script>",
		"async function load(){const r=await fetch('/api/list');const d=await r.json();const c=document.getElementById('list');c.innerHTML='';",
		"d.forEach(p=>{c.innerHTML+='<div class=\"glass p-5 rounded-2xl flex justify-between items-center\"><div><div class=\"text-sm font-bold\">'+p.subdomain+'.lombok26.biz.id</div><div class=\"text-[9px] text-slate-500 uppercase\">'+p.deploy_at+' | '+p.wa+'</div><a href=\"https://'+p.subdomain+'.lombok26.biz.id\" target=\"_blank\" class=\"text-[10px] text-blue-500 font-black mt-2 inline-block\">Preview</a></div><button onclick=\"del(\\''+p.subdomain+'\\')\" class=\"text-red-500\">✕</button></div>'});}",
		"async function deploy(){const b=document.getElementById('btn');b.innerText='...';const fd=new FormData();fd.append('subdomain',document.getElementById('sub').value);fd.append('wa',document.getElementById('wa').value);fd.append('rekening',document.getElementById('rek').value);fd.append('file',document.getElementById('fil').files[0]);await fetch('/api/deploy',{method:'POST',body:fd});b.innerText='Launch';load();}",
		"async function del(s){if(confirm('Hapus?')){await fetch('/api/delete?subdomain='+s);load();}}load();</script></body></html>",
	}
	return strings.Join(h, "")
}
