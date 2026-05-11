package main

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/ebfe/scard"
)

const (
	appVersion   = "v1.0.0"
	companyName  = "BENDCEMB Co., Ltd."
	contactEmail = "bendcemb@gmail.com"
	phoneNumber  = "091-825-3266"
)

var (
	currentCard *scard.Card
	cardLock    sync.Mutex
)

func main() {

	// =========================
	// FONT SETUP
	// =========================
	// os.Setenv("FYNE_FONT", "THSarabunNew.ttf")
	os.Setenv("FYNE_FONT", "Kanit-Regular.ttf")

	// =========================
	// APP
	// =========================
	myApp := app.New()
	myApp.Settings().SetTheme(theme.DarkTheme())

	window := myApp.NewWindow("BEN NFC Manager " + appVersion)
	window.Resize(fyne.NewSize(900, 700))

	// =========================
	// TITLE
	// =========================
	title := canvas.NewText(
		"BEN NFC Manager",
		color.White,
	)

	title.TextSize = 20
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	// =========================
	// STATUS
	// =========================
	statusLabel := canvas.NewText(
		"Status: Please insert card",
		color.White,
	)
	statusLabel.TextSize = 20
	statusLabel.Alignment = fyne.TextAlignCenter
	statusLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	uidLabel := canvas.NewText(
		"UID: -",
		color.White,
	)
	uidLabel.TextSize = 20
	uidLabel.Alignment = fyne.TextAlignCenter
	uidLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	infoLabel := canvas.NewText(
		"Version: " + appVersion + " | Contact: " + contactEmail + " | Company: " + companyName + " | Phone: " + phoneNumber,
		color.White,
	)
	infoLabel.TextSize = 14
	infoLabel.Alignment = fyne.TextAlignCenter
	infoLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	// =========================
	// LOG AREA
	// =========================
	logArea := widget.NewTextGrid()

	logArea.SetText(
		"System ready\n",
	)

	logArea.SetStyleRange(
		0,
		0,
		len([]rune(logArea.Text())),
		1,
		&widget.CustomTextGridStyle{
			FGColor: color.White,
			BGColor: color.RGBA{
				R: 25,
				G: 25,
				B: 25,
				A: 255,
			},
		},
	)

	appendLog := func(msg string) {

		timestamp := time.Now().Format("15:04:05")

		oldText := logArea.Text()

		newText := fmt.Sprintf(
			"[%s] %s\n%s",
			timestamp,
			msg,
			oldText,
		)

		logArea.SetText(newText)

		logArea.SetStyleRange(
			0,
			0,
			len([]rune(newText)),
			1,
			&widget.CustomTextGridStyle{
				FGColor: color.White,
				BGColor: color.RGBA{
					R: 25,
					G: 25,
					B: 25,
					A: 255,
				},
			},
		)
	}

	// =========================
	// BLOCK1 ENTRY
	// =========================
	block1Entry := widget.NewMultiLineEntry()

	block1Entry.SetPlaceHolder(
		"Enter Block1 data...",
	)

	block1Entry.Wrapping = fyne.TextWrapWord
	block1Entry.SetMinRowsVisible(3)

	block1Entry.OnChanged = func(s string) {
		filtered := ""
		for _, r := range s {
			if r >= '0' && r <= '9' {
				filtered += string(r)
			}
		}
		if filtered != s {
			block1Entry.SetText(filtered)
		}
	}

	// =========================
	// BUTTONS
	// =========================
	var writeBlock1Btn *widget.Button

	writeBlock1Btn = widget.NewButton(
		"Write Block1",
		func() {

			data := strings.TrimRight(block1Entry.Text, "\n")

			if data == "" {

				appendLog("Please enter data first")
				return
			}

			cardLock.Lock()
			card := currentCard
			cardLock.Unlock()

			if card == nil {

				appendLog("No card present, please insert card first")
				return
			}

			blockBytes := []byte(data)
			if len(blockBytes) > 16 {
				blockBytes = blockBytes[:16]
			} else if len(blockBytes) < 16 {
				blockBytes = append(blockBytes, make([]byte, 16-len(blockBytes))...)
			}

			if err := authenticateBlock(card, 1); err != nil {
				appendLog("Auth Block1 Error: " + err.Error())
				return
			}

			writeBlock := []byte{
				0xFF,
				0xD6,
				0x00,
				0x01,
				0x10,
			}
			writeBlock = append(writeBlock, blockBytes...)

			resp, err := card.Transmit(writeBlock)
			if err != nil {
				appendLog("Write Block1 Error: " + err.Error())
				return
			}

			if len(resp) < 2 || resp[len(resp)-2] != 0x90 || resp[len(resp)-1] != 0x00 {
				appendLog("Write Block1 failed: invalid response")
				return
			}

			appendLog("Write Block1: " + data)
		},
	)

	clearBtn := widget.NewButton(
		"Clear Log",
		func() {
			logArea.SetText("")
		},
	)

	// =========================
	// CARD READER THREAD
	// =========================
	go func() {

		ctx, err := scard.EstablishContext()

		if err != nil {

			statusLabel.Text = "Card service error"
			statusLabel.Refresh()

			appendLog(
				"Failed to connect to card reader",
			)

			return
		}

		defer ctx.Release()

		for {

			readers, err := ctx.ListReaders()

			if err != nil || len(readers) == 0 {

statusLabel.Text = "No card reader found"
				statusLabel.Refresh()

				time.Sleep(2 * time.Second)
				continue
			}

			readerName := readers[0]

			statusLabel.Text = "Connected Reader: " + readerName
			statusLabel.Refresh()

			card, err := ctx.Connect(
				readerName,
				scard.ShareShared,
				scard.ProtocolAny,
			)

			if err != nil {

				time.Sleep(500 * time.Millisecond)
				continue
			}

			cardLock.Lock()
			currentCard = card
			cardLock.Unlock()

			// =========================
			// GET UID
			// =========================
			getUID := []byte{
				0xFF,
				0xCA,
				0x00,
				0x00,
				0x00,
			}

			response, err := card.Transmit(getUID)

			if err == nil && len(response) >= 2 {

				uid := fmt.Sprintf(
					"%X",
					response[:len(response)-2],
				)

				uidLabel.Text = "UID: " + uid
				uidLabel.Refresh()

				appendLog(
					"Card read success UID: " + uid,
				)

				// MOCK BLOCK1
				// block1 := "11 22 33 44 55 66 77 88"

				// appendLog(
				// 	"Block1: " + block1,
				// )

				// =========================
				// AUTH BLOCK 1
				// =========================

				// Load Key A to reader
				loadKey := []byte{
					0xFF,
					0x82,
					0x00,
					0x00,
					0x06,
					0xFF,
					0xFF,
					0xFF,
					0xFF,
					0xFF,
					0xFF,
				}

				_, err = card.Transmit(loadKey)

				if err != nil {

					appendLog("Load Key Error")
					card.Disconnect(scard.LeaveCard)
					continue
				}

				// Authenticate Block1
				authBlock := []byte{
					0xFF,
					0x86,
					0x00,
					0x00,
					0x05,
					0x01,
					0x00,
					0x01, // Block 1
					0x60, // Key A
					0x00,
				}

				_, err = card.Transmit(authBlock)

				if err != nil {

					appendLog("Auth Block1 Error")
					card.Disconnect(scard.LeaveCard)
					continue
				}

				// =========================
				// READ BLOCK 1
				// =========================

				readBlock := []byte{
					0xFF,
					0xB0,
					0x00,
					0x01, // Block 1
					0x10, // 16 bytes
				}

				blockResp, err := card.Transmit(readBlock)

				if err != nil || len(blockResp) < 18 {

					appendLog("Read Block1 Error")
					card.Disconnect(scard.LeaveCard)
					continue
				}

				// Remove Status Word 90 00
				blockData := blockResp[:16]

				// HEX
				blockHex := fmt.Sprintf("% X", blockData)

				// TEXT
				blockText := strings.TrimRight(string(blockData), "\x00")

				appendLog(
					"Block1 HEX: " + blockHex,
				)

				appendLog(
					"Block1 TEXT: " + blockText,
				)

				block1Entry.SetText(blockText)

				waitForRemoval(
					ctx,
					readerName,
				)

uidLabel.Text = "UID: -"
			uidLabel.Refresh()
			}

			cardLock.Lock()
			currentCard = nil
			cardLock.Unlock()

			card.Disconnect(
				scard.LeaveCard,
			)
		}
	}()

	// =========================
	// LAYOUT
	// =========================

	logScroll := container.NewScroll(logArea)

	logScroll.SetMinSize(
		fyne.NewSize(800, 350),
	)

	entryTitle := widget.NewLabelWithStyle(
		"Block1 Data",
		fyne.TextAlignLeading,
		fyne.TextStyle{
			Bold: true,
		},
	)

	entryBox := container.NewVBox(
		entryTitle,
		block1Entry,
	)

	buttonBar := container.NewGridWithColumns(
		2,
		writeBlock1Btn,
		clearBtn,
	)

	topSection := container.NewVBox(
		title,
		widget.NewSeparator(),
		statusLabel,
		uidLabel,
	)

	controlSection := container.NewVBox(
		entryBox,
		buttonBar,
	)

	content := container.NewBorder(
		topSection,
		infoLabel,
		nil,
		nil,

		container.NewVBox(

			controlSection,

			widget.NewSeparator(),

			widget.NewLabelWithStyle(
				"Activity Log",
				fyne.TextAlignLeading,
				fyne.TextStyle{
					Bold: true,
				},
			),

			logScroll,
		),
	)

	window.SetContent(
		container.NewPadded(content),
	)

	window.ShowAndRun()
}

func waitForRemoval(
	ctx *scard.Context,
	readerName string,
) {

	rs := make([]scard.ReaderState, 1)

	rs[0].Reader = readerName
	rs[0].CurrentState = scard.StatePresent

	for {

		ctx.GetStatusChange(
			rs,
			500,
		)

		if rs[0].EventState&scard.StateEmpty != 0 {

			break
		}
	}
}

func authenticateBlock(card *scard.Card, blockNumber byte) error {
	loadKey := []byte{
		0xFF,
		0x82,
		0x00,
		0x00,
		0x06,
		0xFF,
		0xFF,
		0xFF,
		0xFF,
		0xFF,
		0xFF,
	}

	if _, err := card.Transmit(loadKey); err != nil {
		return err
	}

	authBlock := []byte{
		0xFF,
		0x86,
		0x00,
		0x00,
		0x05,
		0x01,
		0x00,
		blockNumber,
		0x60,
		0x00,
	}

	resp, err := card.Transmit(authBlock)
	if err != nil {
		return err
	}

	if len(resp) < 2 || resp[len(resp)-2] != 0x90 || resp[len(resp)-1] != 0x00 {
		return fmt.Errorf("auth failed: % X", resp)
	}

	return nil
}
