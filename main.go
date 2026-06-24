package main

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

func Patch(filepath string, targetNode string, newVal string, target2 string, newVal2 string) {
	filetopatch, err := os.Open(filepath)
	if err != nil {
		println(err)
		return
	}
	defer filetopatch.Close()

	newfile, err := os.Create(filepath + ".tmp")
	if err != nil {
		println(err)
		return
	}
	defer newfile.Close()

	dec := xml.NewDecoder(filetopatch)
	enc := xml.NewEncoder(newfile)
	enc.Indent("", " ")

	IsRightNode := false
	IsRight2Node := false
	for {
		token, err := dec.Token()
		var TokToWrite xml.Token = token
		if err == io.EOF {
			break
		}
		if err != nil {
			println("YOUR THING WAS FAILED TO PATCH! ", err)
			return
		}
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == targetNode {
				IsRightNode = true
				//println(t.Name.Local, IsRightNode)
			}
			if t.Name.Local == target2 {
				IsRight2Node = true
				//println(t.Name.Local, IsRight2Node)
			}
		case xml.CharData:
			Data := string(t)
			trimm := strings.TrimSpace(Data)
			if trimm == "" {
				continue
			}
			if IsRightNode && strings.TrimSpace(string(t)) != "" {
				TokToWrite = xml.CharData([]byte(newVal))
				//println(Data, IsRightNode)

			}
			if IsRight2Node && strings.TrimSpace(string(t)) != "" {
				TokToWrite = xml.CharData([]byte(newVal2))
				//println(Data, IsRight2Node)

			}
		case xml.EndElement:
			if t.Name.Local == targetNode {
				IsRightNode = false
			}
			if t.Name.Local == target2 {
				IsRight2Node = false
			}
		}
		err = enc.EncodeToken(TokToWrite)
		if err != nil {
			println("YOUR THING WAS FAILED TO PATCH! ", string(err.Error()))
		}
	}
	enc.Flush()
	filetopatch.Close()
	newfile.Close()

	err = os.Rename(filepath, filepath+".mnr_patch_losba_BACKUP")
	if err != nil {
		print("YOUR THING WAS FAILED TO PATCH! ", err.Error())
		return
	}

	err = os.Rename(filepath+".tmp", filepath)
	if err != nil {
		print("YOUR THING WAS FAILED TO PATCH! ", err.Error())
		return
	}
	fmt.Println("Your game was succseffuffly patched to the: \n", "Server ", newVal2, "\n With a BombdServerIP ", newVal)

}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Hello! do to do a manual patch or use a preset? \n 1: Use a preset \n 2: Setup yourself ")
	scanner.Scan()
	ChosedMode := scanner.Text()
	if ChosedMode == "1" {
		fmt.Println("Select a preset: \n 1: PlayBredum")
		scanner.Scan()
		PresetChose := scanner.Text()
		if PresetChose == "1" {
			fmt.Println("Enter the ROOT RPCS3 Folder:  ")
			scanner.Scan()
			RPCS3 := scanner.Text()
			fmt.Println(`Enter a TitleID (!THE DIGIT AND NOT THE TID ITSELF!): 
			--- PHYSICAL RELEASES ---
			1: North America (BCUS98167)
			2: Europe / Australia (BCES00701)
			3: Europe (Alternative Bundle/Promo ID) (BCES00764)
			4: Japan (BCJS30041)
			5. Asia (BCAS20105)
			6. South Korea (BCKS10122)

			--- DIGITAL RELEASES ---
			7. North America (NPUA80535)
			8. Europe / Australia (NPEA00291)
			`)
			scanner.Scan()
			TitleChose := scanner.Text()
			var TitleID string
			switch TitleChose {
			case "1":
				TitleID = "BCUS98167"
			case "2":
				TitleID = "BCES00701"
			case "3":
				TitleID = "BCES00764"
			case "4":
				TitleID = "BCJS30041"
			case "5":
				TitleID = "BCAS20105"
			case "6":
				TitleID = "BCKS10122"
			case "7":
				TitleID = "NPUA80535"
			case "8":
				TitleID = "NPEA00291"
			}

			Link := "karting.playbredum.ru"
			IP := "157.22.204.89"
			lala := fmt.Sprint(RPCS3 + `/dev_hdd0\game\` + TitleID + `\USRDIR\USEROPTIONS.XML`)
			Patch(lala, "BombdServerIP", string(IP), "PlayerConnectServerIP", string(Link))
		}
		// fmt.Println("Enter a RPCS3 Folder:  ")
		// scanner.Scan()
		// RPCS3 := scanner.Text()
		// fmt.Println("Enter a TitleID:  ")
		// scanner.Scan()
		// TitleID := scanner.Text()
		// fmt.Println("Enter a link:  ")
		// scanner.Scan()
		// Link := scanner.Text()
		// fmt.Println("Enter a BombdServerIP:  ")
		// scanner.Scan()
		// IP := scanner.Text()
		// lala := fmt.Sprint(RPCS3 + `/dev_hdd0\game\` + TitleID + `\USRDIR\USEROPTIONS.XML`)
		// Patch(lala, "BombdServerIP", string(IP), "PlayerConnectServerIP", string(Link))

	} else if ChosedMode == "2" {
		fmt.Println("Enter the ROOT RPCS3 Folder:  ")
		scanner.Scan()
		RPCS3 := scanner.Text()
		fmt.Println(`Enter a TitleID (!THE DIGIT AND NOT THE TID ITSELF!): 
			--- PHYSICAL RELEASES ---
			1: North America (BCUS98167)
			2: Europe / Australia (BCES00701)
			3: Europe (Alternative Bundle/Promo ID) (BCES00764)
			4: Japan (BCJS30041)
			5. Asia (BCAS20105)
			6. South Korea (BCKS10122)

			--- DIGITAL RELEASES ---
			7. North America (NPUA80535)
			8. Europe / Australia (NPEA00291)
			`)
		scanner.Scan()
		TitleChose := scanner.Text()
		var TitleID string
		switch TitleChose {
		case "1":
			TitleID = "BCUS98167"
		case "2":
			TitleID = "BCES00701"
		case "3":
			TitleID = "BCES00764"
		case "4":
			TitleID = "BCJS30041"
		case "5":
			TitleID = "BCAS20105"
		case "6":
			TitleID = "BCKS10122"
		case "7":
			TitleID = "NPUA80535"
		case "8":
			TitleID = "NPEA00291"
		}

		fmt.Println("Enter a link:  ")
		scanner.Scan()
		Link := scanner.Text()
		fmt.Println("Enter a BombdServerIP:  ")
		scanner.Scan()
		IP := scanner.Text()
		lala := fmt.Sprint(RPCS3 + `/dev_hdd0\game\` + TitleID + `\USRDIR\USEROPTIONS.XML`)
		Patch(lala, "BombdServerIP", string(IP), "PlayerConnectServerIP", string(Link))

	} else {
		print("uhhhh bro?? errorr")
	}
	fmt.Println("Press enter to end the program...")
	fmt.Scanln()

}
