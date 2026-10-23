package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("exiting, no args given give a twitch username")
	}
	// {streamlink --twitch-low-latency https://www.twitch.tv/$args best
	cmd := exec.Command("streamlink", "--twitch-low-latency", "https://www.twitch.tv/"+os.Args[1], "--title", "{author} - {category} - {title}", "best")
	// rundll32 url.dll,FileProtocolHandler https://www.google.com
	target := fmt.Sprintf("www.twitch.tv/popout/%s/chat?popout=", os.Args[1])
	cmd2 := exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	err2 := cmd2.Run()
	if err2 != nil {
		log.Fatal(err2)
	}
	err := cmd.Start()
	if err != nil {
		log.Fatal(err)
	}
	err3 := cmd.Process.Release()
	if err3 != nil {
		log.Fatal(err3)
	}
	// log.Printf("Waiting for command to finish...")
	// err = cmd.Wait()
	// log.Printf("Command finished with error: %v", err)
}
