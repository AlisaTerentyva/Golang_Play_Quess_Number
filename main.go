package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	SecretNum := rand.Intn(101)
	score := 0
	scoreQuessNumber := 0
	MyApp := app.New()
	MyWindow := MyApp.NewWindow("Quess number")
	MyWindow.Resize(fyne.NewSize(400, 250))
	label := widget.NewLabel("I have a number from 1 to 100. Try to guess it")
	input := widget.NewEntry()
	input.SetPlaceHolder("Enter number")
	quessButton := widget.NewButton("Check", func() {
		quessStr := input.Text
		quess, err := strconv.Atoi(quessStr)
		if err != nil {
			label.SetText("Enter corect number")
			return
		}
		score++
		if quess < SecretNum {
			label.SetText("Number is more")
		} else if quess > SecretNum {
			label.SetText("Number is less")
		} else {
			label.SetText(fmt.Sprintf("You are quess number, score: %d", score))
			SecretNum = rand.Intn(101)
			scoreQuessNumber++
		}
		input.SetText("")
	})
	ScoreButton := widget.NewButton("Discover score", func() {
		label.SetText(fmt.Sprint("Score: ", score))
	})
	QuessButton := widget.NewButton("Score quess number", func() {
		label.SetText(fmt.Sprint("Quess: ", scoreQuessNumber))
	})
	exitButton := widget.NewButton("Exit", func() {
		MyApp.Quit()
	})
	content := container.NewVBox(
		label,
		input,
		quessButton,
		ScoreButton,
		QuessButton,
		exitButton,
	)
	MyWindow.SetContent(content)
	MyWindow.ShowAndRun()
}
