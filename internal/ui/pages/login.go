package pages

import (
	"go-sky-chat/internal/api"
	"go-sky-chat/internal/state"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func ShowLoginPage(w fyne.Window) {
	userEntry := widget.NewEntry()
	userEntry.SetPlaceHolder("用户名")

	passEntry := widget.NewPasswordEntry()
	passEntry.SetPlaceHolder("密码")

	loginBtn := widget.NewButton("登录", func() {
		u := strings.TrimSpace(userEntry.Text)
		p := passEntry.Text
		if u == "" || p == "" {
			dialog.ShowInformation("提示", "请填写用户名和密码", w)
			return
		}

		req := api.LoginRequest{
			Username: u,
			Password: p,
		}

		go func() {
			resp, err := api.Login(req)
			if err != nil {
				fyne.Do(func() {
					dialog.ShowError(err, w)
				})
				return
			}
			state.SetAuth(resp.Token, state.User{UserId: resp.UserID, Nickname: resp.Nickname})
			fyne.Do(func() {
				OpenChatWindow(w)
			})
		}()
	})

	registerBtn := widget.NewButton("注册", func() {
		ShowRegisterPage(w)
	})

	forgotBtn := widget.NewButton("找回密码", func() {
		dialog.ShowInformation("提示", "找回密码功能暂未实现", w)
	})

	content := container.NewVBox(
		userEntry,
		passEntry,
		loginBtn,
		registerBtn,
		forgotBtn,
	)

	w.SetContent(content)
}

func ShowRegisterPage(w fyne.Window) {
	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("用户名")

	nicknameEntry := widget.NewEntry()
	nicknameEntry.SetPlaceHolder("昵称")

	passEntry := widget.NewPasswordEntry()
	passEntry.SetPlaceHolder("密码")

	registerBtn := widget.NewButton("注册", func() {
		u := strings.TrimSpace(usernameEntry.Text)
		n := strings.TrimSpace(nicknameEntry.Text)
		p := passEntry.Text

		if u == "" || n == "" || p == "" {
			dialog.ShowInformation("提示", "请完整填写注册信息", w)
			return
		}

		req := api.RegisterRequest{
			Username: u,
			Nickname: n,
			Password: p,
		}

		go func() {
			err := api.Register(req, state.GetToken())
			if err != nil {
				fyne.Do(func() {
					dialog.ShowError(err, w)
				})
				return
			}
			fyne.Do(func() {
				ShowLoginPage(w)
			})
		}()
	})

	backBtn := widget.NewButton("返回登录", func() {
		ShowLoginPage(w)
	})

	content := container.NewVBox(
		usernameEntry,
		nicknameEntry,
		passEntry,
		registerBtn,
		backBtn,
	)

	w.SetContent(content)
}
