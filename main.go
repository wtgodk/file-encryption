package main

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()

	w := a.NewWindow("PWW File Encryption Tool")
	w.Resize(fyne.NewSize(520, 360))

	title := canvas.NewText("文件加密工具", theme.Color(theme.ColorNamePrimary))
	title.TextSize = 22
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	subtitle := canvas.NewText("安全的文件加密与解密", theme.Color(theme.ColorNameForeground))
	subtitle.TextSize = 13
	subtitle.Alignment = fyne.TextAlignCenter

	fileLabel := widget.NewLabelWithStyle("未选择文件", fyne.TextAlignCenter, fyne.TextStyle{})
	fileLabel.Wrapping = fyne.TextTruncate

	var selectedFile string

	selectBtn := widget.NewButtonWithIcon(" 选择文件", theme.FileIcon(), func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if reader == nil {
				return
			}
			selectedFile = reader.URI().Path()
			fileLabel.SetText(selectedFile)
			_ = reader.Close()
		}, w)
	})
	selectBtn.Importance = widget.HighImportance

	fileCard := container.NewVBox(
		selectBtn,
		widget.NewSeparator(),
		fileLabel,
	)

	encryptBtn := widget.NewButtonWithIcon("文件加密", theme.ConfirmIcon(), func() {
		if selectedFile == "" {
			dialog.ShowInformation("提示", "请先选择文件", w)
			return
		}
		showPasswordDialog(w, "输入加密密码", "加密", func(password string) {
			randName, err := randomHexName()
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			outputPath := filepath.Join(filepath.Dir(selectedFile), randName)
			if err := encryptFile(selectedFile, outputPath, password); err != nil {
				dialog.ShowError(err, w)
				return
			}
			dialog.ShowInformation("加密成功", "文件已加密为:\n"+outputPath, w)
		})
	})
	encryptBtn.Importance = widget.HighImportance

	decryptBtn := widget.NewButtonWithIcon("文件解密", theme.LogoutIcon(), func() {
		if selectedFile == "" {
			dialog.ShowInformation("提示", "请先选择文件", w)
			return
		}
		showPasswordDialog(w, "输入解密密码", "解密", func(password string) {
			outputDir := filepath.Dir(selectedFile)
			outputPath, err := decryptFile(selectedFile, outputDir, password)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			dialog.ShowInformation("解密成功", "文件已解密为:\n"+outputPath, w)
		})
	})
	decryptBtn.Importance = widget.HighImportance

	btns := container.NewGridWithColumns(2, encryptBtn, decryptBtn)

	content := container.NewPadded(
		container.NewBorder(
			container.NewVBox(title, subtitle),
			nil, nil, nil,
			container.NewVBox(
				fileCard,
				widget.NewSeparator(),
				btns,
			),
		),
	)

	w.SetContent(content)
	w.ShowAndRun()
}

func showPasswordDialog(w fyne.Window, title, confirmText string, onConfirm func(string)) {
	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("请输入密码")

	confirmEntry := widget.NewPasswordEntry()
	confirmEntry.SetPlaceHolder("请再次输入密码确认")

	content := container.NewVBox(
		widget.NewLabel(title),
		passwordEntry,
		confirmEntry,
	)

	d := dialog.NewCustomConfirm(title, confirmText, "取消", content, func(ok bool) {
		if !ok {
			return
		}
		pw := passwordEntry.Text
		if pw == "" {
			dialog.ShowInformation("提示", "密码不能为空", w)
			return
		}
		if pw != confirmEntry.Text {
			dialog.ShowInformation("提示", "两次输入的密码不一致", w)
			return
		}
		onConfirm(pw)
	}, w)
	d.Show()
}
