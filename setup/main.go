// Freefield Launcher — Windows exe jo Docker ke through Freefield studio chalata hai.
// Pehli baar: Docker check/install, image download (~4.5 GB), models download studio ke andar.
// Uske baad: double-click = studio browser me khul jata hai.
package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	image     = "ghcr.io/neuregex/freefield:latest"
	container = "freefield"
	port      = "3000"
	studioURL = "http://127.0.0.1:3000"
)

var reader = bufio.NewReader(os.Stdin)

func say(format string, a ...interface{}) { fmt.Printf(format+"\n", a...) }

func waitEnter(msg string) {
	fmt.Print(msg)
	reader.ReadString('\n')
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func out(name string, args ...string) (string, error) {
	b, err := exec.Command(name, args...).CombinedOutput()
	return strings.TrimSpace(string(b)), err
}

func checkGPU() {
	smi, err := exec.LookPath("nvidia-smi")
	if err != nil {
		say("[!] NVIDIA GPU nahi mila. Freefield ko NVIDIA card chahiye (zyadaatar apps ke liye 24 GB VRAM).")
		say("    Bina GPU ke RunPod/Vast.ai par chalao: https://github.com/neuregex/freefield#one-click-on-runpod-or-vastai")
		return
	}
	info, _ := out(smi, "--query-gpu=name,memory.total", "--format=csv,noheader")
	say("[ok] GPU: %s", info)
	say("[!] Note: zyadaatar apps ko 24 GB VRAM chahiye. Chhote card (jaise 6 GB) par kuch hi halke apps chalenge, bade apps fail honge.")
}

func dockerReady() bool {
	_, err := out("docker", "info", "--format", "{{.ServerVersion}}")
	return err == nil
}

func ensureDocker() bool {
	if _, err := exec.LookPath("docker"); err != nil {
		say("[!] Docker Desktop install nahi hai. Freefield usi ke andar chalta hai (Python/CUDA/ComfyUI alag se nahi chahiye).")
		fmt.Print("    winget se abhi install karun? [Y/n] ")
		ans, _ := reader.ReadString('\n')
		ans = strings.ToLower(strings.TrimSpace(ans))
		if ans == "" || strings.HasPrefix(ans, "y") {
			say("Docker Desktop install ho raha hai (Windows permission mangega)...")
			if err := run("winget", "install", "-e", "--id", "Docker.DockerDesktop", "--accept-source-agreements", "--accept-package-agreements"); err != nil {
				say("[x] Install fail hua. Khud download karo: https://www.docker.com/products/docker-desktop/ (\"Use WSL 2\" checked rakho)")
				return false
			}
			say("Install ho gaya. PC restart mange to kar do, Docker Desktop ek baar khol ke terms accept karo, phir Freefield dobara chalao.")
			return false
		}
		say("Download: https://www.docker.com/products/docker-desktop/ — install karke ek baar kholo, phir Freefield chalao.")
		return false
	}
	if dockerReady() {
		v, _ := out("docker", "info", "--format", "{{.ServerVersion}}")
		say("[ok] Docker chal raha hai (version %s)", v)
		return true
	}
	say("Docker Desktop start kar raha hoon...")
	exec.Command("cmd", "/c", "start", "", "Docker Desktop").Start()
	for i := 0; i < 60; i++ {
		time.Sleep(3 * time.Second)
		if dockerReady() {
			say("[ok] Docker ready hai")
			return true
		}
	}
	say("[x] Docker start nahi hua. Docker Desktop kholo, \"Engine running\" aane do, phir Freefield dobara chalao.")
	return false
}

func containerState() string {
	s, err := out("docker", "inspect", "-f", "{{.State.Status}}", container)
	if err != nil {
		return ""
	}
	return s
}

func waitStudio() bool {
	client := &http.Client{Timeout: 3 * time.Second}
	for i := 0; i < 100; i++ {
		resp, err := client.Get(studioURL)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				return true
			}
		}
		if containerState() == "exited" {
			return false
		}
		time.Sleep(3 * time.Second)
	}
	return false
}

func main() {
	fmt.Println("==========================================")
	fmt.Println("  Freefield — AI Image/Video Studio")
	fmt.Println("==========================================")
	fmt.Println()

	checkGPU()
	if !ensureDocker() {
		waitEnter("\nBand karne ke liye Enter dabao...")
		return
	}

	switch containerState() {
	case "running":
		say("[ok] Freefield pehle se chal raha hai")
	default:
		say("Latest Freefield download ho raha hai (pehli baar ~4.5 GB, phir sirf changes)...")
		if err := run("docker", "pull", image); err != nil {
			say("[!] Download fail hua (internet check karo). Jo version pehle se hai wahi chala raha hoon.")
		}
		out("docker", "rm", "-f", container)
		say("Freefield start ho raha hai...")
		args := []string{"run", "-d", "--name", container, "--gpus", "all",
			"-p", "127.0.0.1:" + port + ":3000", "-v", container + ":/workspace"}
		if tok := os.Getenv("HF_TOKEN"); tok != "" {
			args = append(args, "-e", "HF_TOKEN")
		}
		if packs := os.Getenv("FREEFIELD_PACKS"); packs != "" {
			args = append(args, "-e", "FREEFIELD_PACKS")
		}
		args = append(args, image)
		if err := run("docker", args...); err != nil {
			say("[x] Freefield start nahi hua. Docker Desktop me Settings > General > \"Use the WSL 2 based engine\" ON rakho, NVIDIA driver update karo, phir dobara chalao.")
			waitEnter("\nBand karne ke liye Enter dabao...")
			return
		}
	}

	say("Studio khul raha hai (pehli baar models download honge, studio me progress dikhega)...")
	if waitStudio() {
		say("[ok] Freefield ready hai: %s", studioURL)
		exec.Command("cmd", "/c", "start", "", studioURL).Start()
	} else {
		say("[!] Studio abhi ready nahi hua. Thodi der me browser me kholo: %s", studioURL)
		say("    Log dekhne ke liye: docker logs freefield")
	}

	fmt.Println()
	waitEnter("Freefield band karke GPU free karne ke liye Enter dabao (window band karne se chalta rahega)...")
	say("Band kar raha hoon...")
	out("docker", "stop", container)
	say("Band ho gaya. Models aur history safe hain, agli baar ~1 minute me start hoga.")
	time.Sleep(2 * time.Second)
}
