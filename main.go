package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
	"unsafe"

	"github.com/go-vgo/robotgo"
	"golang.org/x/sys/windows"
)

type Profile struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	College  string `json:"college"`
	Degree   string `json:"degree"`
	Skills   string `json:"skills"`
	Github   string `json:"github"`
	LinkedIn string `json:"linkedin"`
	Address  string `json:"address"`
}

func input(prompt string, reader *bufio.Reader) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func loadFromJSON(filename string) (Profile, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Profile{}, err
	}
	defer file.Close()

	var profile Profile
	err = json.NewDecoder(file).Decode(&profile)
	return profile, err
}

func pasteText(label, value string) {
	fmt.Println("Pasting:", label)
	robotgo.WriteAll(value)
	time.Sleep(100 * time.Millisecond)
	robotgo.KeyTap("v", "ctrl")
}

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	registerHotKey   = user32.NewProc("RegisterHotKey")
	unregisterHotKey = user32.NewProc("UnregisterHotKey")
	getMessage       = user32.NewProc("GetMessageW")
)

const (
	MOD_NOREPEAT = 0x4000
	WM_HOTKEY    = 0x0312
)

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Autofill Tool")
	fmt.Println("1. Load from profiles.json")
	fmt.Println("2. Enter manually")

	choice := input("Choose option: ", reader)

	var profile Profile
	var err error

	if choice == "1" {
		profile, err = loadFromJSON("profiles.json")
		if err != nil {
			fmt.Println("Error loading JSON:", err)
			return
		}
		fmt.Println("Profile loaded from JSON")
	} else {
		fmt.Println("Enter Details")
		profile = Profile{
			Name:     input("Full Name: ", reader),
			Email:    input("Email: ", reader),
			Phone:    input("Phone: ", reader),
			College:  input("College: ", reader),
			Degree:   input("Degree: ", reader),
			Skills:   input("Skills: ", reader),
			Github:   input("GitHub: ", reader),
			LinkedIn: input("LinkedIn: ", reader),
			Address:  input("Address: ", reader),
		}
	}

	fields := []string{
		"",
		profile.Name, profile.Email, profile.Phone,
		profile.College, profile.Degree, profile.Skills,
		profile.Github, profile.LinkedIn, profile.Address,
	}
	labels := []string{
		"",
		"Name", "Email", "Phone",
		"College", "Degree", "Skills",
		"GitHub", "LinkedIn", "Address",
	}

	numpadVK := []uintptr{0x61, 0x62, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69}

	for i, vk := range numpadVK {
		registerHotKey.Call(0, uintptr(i+1), MOD_NOREPEAT, vk)
	}
	registerHotKey.Call(0, 10, MOD_NOREPEAT, 0x60)

	defer func() {
		for i := 1; i <= 10; i++ {
			unregisterHotKey.Call(0, uintptr(i))
		}
	}()

	fmt.Println("Tool Running")
	fmt.Println("NUM1 Name | NUM2 Email | ... | NUM9 Address")
	fmt.Println("NUM0 to Quit")

	var msg MSG
	for {
		getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)

		if msg.Message == WM_HOTKEY {
			id := int(msg.WParam)

			if id == 10 {
				fmt.Println("Exiting")
				return
			}

			if id >= 1 && id <= 9 {
				pasteText(labels[id], fields[id])
			}
		}
	}
}