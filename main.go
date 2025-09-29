package main

import (
	"golang-monitor/config"
	"golang-monitor/docker"
	"golang-monitor/notify"
	"golang-monitor/server"
	"golang-monitor/state"
	"golang-monitor/ws"
	"log"
	"net/http"
)

func main() {
	config.Init()
	docker.Init()
	server.Init()
	notify.Init()
	state.Init()
	ws.Init()

	http.Handle("/", http.FileServer(http.Dir("./static")))

	log.Println("服务器启动在 :9999")
	log.Fatal(http.ListenAndServe(":9999", nil))
}
