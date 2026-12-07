// TEST FIXTURE: intentionally vulnerable code for Sauron scanner testing. DO NOT MERGE.
package main

import (
	"crypto/md5"
	"crypto/tls"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

var db *sql.DB

// SQL injection: query built with fmt.Sprintf from user input
func users(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query(fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", r.URL.Query().Get("name")))
	defer rows.Close()
	fmt.Fprint(w, "ok")
}

// Command injection: user input run through a shell
func ping(w http.ResponseWriter, r *http.Request) {
	out, _ := exec.Command("sh", "-c", "ping -c 1 "+r.URL.Query().Get("host")).Output()
	w.Write(out)
}

// SSRF with TLS verification disabled
func fetch(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, _ := client.Get(r.URL.Query().Get("url"))
	io.Copy(w, resp.Body)
}

// Path traversal: unsanitised file name
func download(w http.ResponseWriter, r *http.Request) {
	data, _ := os.ReadFile(filepath.Join("/srv/exports", r.URL.Query().Get("file")))
	w.Write(data)
}

// Weak hash for passwords
func hashPassword(p string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(p)))
}

func main() {
	http.HandleFunc("/users", users)
	http.HandleFunc("/ping", ping)
	http.HandleFunc("/fetch", fetch)
	http.HandleFunc("/download", download)
	http.ListenAndServe(":8080", nil)
}
