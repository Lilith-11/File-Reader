package main

import (
	"io"
	"log"
	"net/http"
	"fmt"
	"net"
	"time"
	"strconv"
	"path"
)
func fetchfile(url string) (*http.Response, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	return client.Do(req)
}
func Fileader(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "ParseForm() err: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fileurl := r.FormValue("fileurl")
	if fileurl == "" {
		http.Error(w, "fileurl is required", http.StatusBadRequest)
		return
	}
	resp, err := fetchfile(fileurl)
	if err != nil {
		http.Error(w, "failed to fetch url"+err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "failed with status"+resp.Status, resp.StatusCode)
		return
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "unable to read data from the file", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.Write(data)
}
func Filedownloader(w http.ResponseWriter,r *http.Request){
	if r.Method!=http.MethodPost{
		http.Error(w,"wrong Method",http.StatusBadRequest)
		return
	}
	if err:=r.ParseForm();err!=nil{
        http.Error(w,"ParseForm() error"+err.Error(),http.StatusInternalServerError)
		return
	}
	fileurl:=r.FormValue("fileurl")
	if fileurl==""{
        http.Error(w,"there is no content in given url",http.StatusBadRequest)
		return
	}
	file,err:=fetchfile(fileurl)
	if err!=nil{
		http.Error(w,"there id some error in fetching data",http.StatusBadRequest)
		return
	}
	defer file.Body.Close()
	if file.StatusCode != http.StatusOK {
		http.Error(w, "failed with status "+file.Status, file.StatusCode)
		return
	}
	filename := path.Base(fileurl)
		contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Disposition",`attachment;filename="`+filename+`"`)
	w.Header().Set("Content-Type",contentType)
	io.Copy(w,file.Body)

}
func Portchecker(w http.ResponseWriter, r *http.Request){
	if err:=r.ParseForm();err!=nil{
		http.Error(w,"there is some error in request body",http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w,"Post request successful\n")
	Hostname:=r.FormValue("hostname")
	Port:=r.FormValue("port")
	address:=net.JoinHostPort(Hostname,Port)
	conn,err:=net.DialTimeout("tcp",address,time.Second)
     if err!=nil{
       fmt.Fprintf(w,"%v port is not open ",Port)
	   return
	 }
	 defer conn.Close()
	 fmt.Fprintf(w,"%v port is open",Port)
}
func Portrangechecker(w http.ResponseWriter, r *http.Request){
	if err:=r.ParseForm();err!=nil{
		http.Error(w,"there is some error in request body",http.StatusBadRequest)
		return
	}
	Hostname:=r.FormValue("hostname")
	Port:=r.FormValue("portrange")
	n,err:=strconv.Atoi(Port)
if err != nil || n < 1 || n > 65000 {
		http.Error(w, "there is an error in port range", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w,"Post request successful\n")
	for i:=0;i<=n;i++{
		address:=net.JoinHostPort(Hostname,strconv.Itoa(i))
      conn,err:=net.DialTimeout("tcp",address,10*time.Millisecond)
	  if err!=nil{
          continue
	  }  
	  fmt.Fprintf(w,"%d port is open \n",i)
	   conn.Close()
	}
}
func main() {
	fileServer := http.FileServer(http.Dir("./static"))
	http.HandleFunc("/fileader", Fileader)
	http.HandleFunc("/downloads",Filedownloader)
		http.HandleFunc("/portrangechecker",Portrangechecker)
	http.HandleFunc("/port",Portchecker)
	http.Handle("/", fileServer)
	fmt.Println("Starting server at :8000")
	if err:=http.ListenAndServe(":8000",nil);err!=nil{
        log.Fatal(err)
	}
}

// example fileurl: https://raw.githubusercontent.com/golang/go/master/README.md
