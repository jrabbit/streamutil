package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/jrabbit/streamutil/run"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("exiting, no args given give a twitch username")
	}
	// {streamlink --twitch-low-latency https://www.twitch.tv/$args best
	// windowsing
	// Start-Process -FilePath "streamlink" -ArgumentList " --twitch-low-latency https://www.twitch.tv/hannahreloaded best" -WindowStyle Hidden

	arg_list := fmt.Sprintf("-ArgumentList '--twitch-low-latency https://www.twitch.tv/%s --title '{author} - {category} - {title}' best'", os.Args[1])
	cmd := exec.Command("pwsh", "-Command", "Start-Process", "-FilePath 'streamlink'", arg_list, "-WindowStyle Hidden")
	// cmd := exec.Command("pwsh", "-Command Start-Process", "-FilePath 'streamlink'", "-ArgumentList '--twitch-low-latency https://www.twitch.tv/hannahreloaded best'", "-WindowStyle Hidden")
	// 	"--twitch-low-latency", "https://www.twitch.tv/"+os.Args[1], "--title", "{author} - {category} - {title}", "best")
	// rundll32 url.dll,FileProtocolHandler https://www.google.com
	target := fmt.Sprintf("www.twitch.tv/popout/%s/chat?popout=", os.Args[1])
	cmd2 := exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	run.RunThat(cmd2)
	run.StartThat(cmd)
	//err3 := cmd.Process.Release()
	//if err3 != nil {
	//	log.Fatal(err3)
	//}
	// log.Printf("Waiting for command to finish...")
	// err = cmd.Wait()
	// log.Printf("Command finished with error: %v", err)
}
