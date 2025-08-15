package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sort"
)
type Server struct {
	serverName string
	min,media,max int
}
func main() {
	var server[] Server
	if len(os.Args) != 2 {
		fmt.Println("formato corretto: ./conusmi.exe <nome_file>")
		return
	}
	fileName := os.Args[1]
	myFile, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Errore nell'apertura del file!")
		return
	}
	myScanner := bufio.NewScanner(myFile)
	for myScanner.Scan() {
		line := myScanner.Text()
		lines := strings.Split(line, ",")
		word := strings.Trim(lines[6], string('"'))
		nameServer := lines[1]
		download, err := strconv.Atoi(word)
		if err != nil {
			if word == "N/A" {
				download = 0
			} else {
				fmt.Println("Errore nella conversione!")
				continue
			}
		}
		found := false
		for i := range server {
			if server[i].serverName == nameServer {
				if download > server[i].max {
					server[i].max = download
				}
				if download < server[i].min {
					server[i].min = download
				}
				server[i].media += download
				found = true
				break
			}
		}
		if !found {
			tempServer := Server{nameServer, download, download, download}
			server = append(server, tempServer)
		}
	}
	for i := range server {
		server[i].max /= 225000
		server[i].min /= 225000
		server[i].media /= 225000
	} 
	sort.Slice(server, func(i, j int) bool {
		return server[i].serverName < server[j].serverName
	})
	for i := range server {
		fmt.Printf("Nome server: %s\nMax download: %d mbps\nMin Donwload: %d mbps\nMedia download: %d mbps\n\n",server[i].serverName,server[i].max,server[i].min,server[i].media)
	}
}