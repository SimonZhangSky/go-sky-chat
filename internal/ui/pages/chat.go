package pages

import (
	"go-sky-chat/internal/api"
	"go-sky-chat/internal/state"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// OpenChatWindow replaces the current content with the chat UI.
func OpenChatWindow(w fyne.Window) {
	topLabel := widget.NewLabelWithStyle("聊天室", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	userLabel := widget.NewLabel("用户: " + state.GetUser().Nickname)

	logoutBtn := widget.NewButton("登出", func() {
		state.ClearAuth()
		ShowLoginPage(w)
	})

	topBar := container.NewBorder(nil, nil, userLabel, logoutBtn, topLabel)

	// 消息容器
	messagesContainer := container.NewVBox()
	scroll := container.NewVScroll(messagesContainer)
	scroll.SetMinSize(fyne.NewSize(400, 300))

	var earlyMsgID *uint64 = nil
	go func() {
		// 加载历史消息
		loadMoreMessages(messagesContainer, scroll, earlyMsgID, w)
	}()

	scroll.OnScrolled = func(offset fyne.Position) {
		// 滚动到顶部，加载更多历史消息
		if scroll.Offset.Y == 0 {
			loadMoreMessages(messagesContainer, scroll, earlyMsgID, w)
		}
	}

	// 输入框
	input := widget.NewMultiLineEntry()
	input.SetPlaceHolder("输入消息...")

	// 匿名输入框
	anonymousNameEntry := widget.NewEntry()
	anonymousNameEntry.SetPlaceHolder("匿名名称")
	anonymousNameEntry.Hide()

	// 匿名开关
	anonymousCheck := widget.NewCheck("匿名", func(checked bool) {
		if checked {
			anonymousNameEntry.Show()
		} else {
			anonymousNameEntry.Hide()
		}
	})

	// 发送消息
	sendBtn := widget.NewButton("发送", func() {
		text := input.Text
		if text == "" {
			dialog.ShowInformation("提示", "请输入消息内容", w)
			return
		}

		var anonName string
		isAnon := anonymousCheck.Checked
		if isAnon {
			anonName = anonymousNameEntry.Text
			if anonName == "" {
				dialog.ShowInformation("提示", "请输入匿名名称", w)
				return
			}
		}

		input.SetText("")

		req := api.SendMessageRequest{
			MsgType:  "text",
			Content:  text,
			AnonName: anonName,
		}
		go func() {
			msg, err := api.SendMessage(state.GetToken(), req)
			if err != nil {
				fyne.Do(func() { dialog.ShowError(err, w) })
				return
			}

			state.AddMessage(*msg)

			fyne.Do(func() {
				appendMessageUI(*msg, messagesContainer, scroll, true)
			})
		}()
	})

	// 输入区域
	inputContainer := container.NewVBox(
		input,
		container.NewHBox(anonymousCheck, anonymousNameEntry, sendBtn),
	)

	content := container.NewBorder(topBar, inputContainer, nil, nil, scroll)
	w.SetContent(content)
	w.Show()
}

func loadMoreMessages(messagesContainer *fyne.Container, scroll *container.Scroll, earlyMsgID *uint64, w fyne.Window) {
	// 加载历史消息
	msgs, err := api.GetMessages(state.GetToken(), earlyMsgID)
	if err != nil {
		fyne.Do(func() { dialog.ShowError(err, w) })
		return
	}
	if len(msgs) == 0 {
		return
	}
	earlyMsgID = &msgs[0].ID
	for _, m := range msgs {
		state.AddMessage(m)
		appendMessageUI(m, messagesContainer, scroll, false)
	}
}

// appendMessageUI 添加消息到界面
func appendMessageUI(m api.Message, messagesContainer *fyne.Container, scroll *container.Scroll, needScrollDown bool) {
	fyne.Do(func() {
		item := createMessageItem(m)
		messagesContainer.Add(item)
		messagesContainer.Refresh()
		if needScrollDown {
			scroll.ScrollToBottom()
		}
	})
}

// createMessageItem 微信风格气泡
func createMessageItem(m api.Message) fyne.CanvasObject {
	// 是否自己消息
	isSelf := m.UserID == state.GetUser().UserId

	// 昵称与时间
	ts := m.CreatedAt.Format("15:04")
	displayName := m.AnonName
	if displayName == "" {
		displayName = state.GetUser().Nickname
	}
	nameLabel := widget.NewLabel(displayName + "  " + ts)
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}

	// 文本
	msgLabel := widget.NewLabel(m.Content)
	msgLabel.Wrapping = fyne.TextWrapWord

	if isSelf {
		msgLabel.Alignment = fyne.TextAlignTrailing
		nameLabel.Alignment = fyne.TextAlignTrailing
	} else {
		msgLabel.Alignment = fyne.TextAlignLeading
		nameLabel.Alignment = fyne.TextAlignLeading
	}

	bgColor := func() color.Color {
		if isSelf {
			return color.RGBA{R: 144, G: 238, B: 144, A: 255} // 浅绿
		}
		return color.RGBA{R: 230, G: 230, B: 230, A: 255} // 浅灰
	}()

	// 计算文本原始尺寸（未换行）
	textSize := fyne.MeasureText(m.Content, theme.TextSize(), fyne.TextStyle{})
	win := fyne.CurrentApp().Driver().AllWindows()[0]
	maxBubbleWidth := win.Canvas().Size().Width * 0.8

	paddingX := float32(14)
	paddingY := float32(8)

	isBubbleTooWide := false

	bubbleContentWidth := textSize.Width
	if bubbleContentWidth > maxBubbleWidth {
		// 超出限制则换行，并使用最大宽度
		bubbleContentWidth = maxBubbleWidth
		isBubbleTooWide = true
	}

	bubbleWidth := bubbleContentWidth + paddingX*2
	bubbleHeight := textSize.Height + paddingY

	if isBubbleTooWide {
		// 让 label 在限定宽度下重新计算高度
		dummy := widget.NewLabel(m.Content)
		dummy.Wrapping = fyne.TextWrapWord
		// 用一个限制宽度的 GridWrap 让其测量高度
		testBox := container.New(layout.NewGridWrapLayout(fyne.NewSize(bubbleContentWidth, 0)), dummy)
		testBox.Refresh()
		bubbleHeight = dummy.MinSize().Height + paddingY
		msgLabel = dummy
	}

	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = 5
	bg.SetMinSize(fyne.NewSize(bubbleWidth, bubbleHeight))

	padded := container.NewPadded(msgLabel)
	bubble := container.NewStack(bg, padded)

	var line *fyne.Container
	if isSelf {
		line = container.NewHBox(layout.NewSpacer(), bubble)
	} else {
		line = container.NewHBox(bubble, layout.NewSpacer())
	}

	// 整体垂直：昵称 + 消息气泡
	item := container.NewVBox(
		nameLabel,
		line,
	)
	return item
}
