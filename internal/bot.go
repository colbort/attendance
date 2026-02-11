package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"tg-bot/internal/config"
	"tg-bot/internal/dao"
	"tg-bot/internal/modes"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"gorm.io/gorm"
)

const (
	deposit = "⬇️ 请输入您的支付地址，回复该消息"
)

type tgBot struct {
	chatId    int64
	config    *TgBotConfig
	bot       *tgbotapi.BotAPI
	updates   tgbotapi.UpdatesChannel
	dao       *dao.Dao
	deposited sync.Map
	Location  *time.Location
}

func NewTgBot() *tgBot {
	Location, err := time.LoadLocation(config.Config.TZ)
	if err != nil {
		panic(err)
	}
	return &tgBot{
		config: &TgBotConfig{
			Token: config.Config.TgBotToken,
		},
		dao:      dao.NewDao(),
		Location: Location,
	}
}

func (b *tgBot) Run() {
	go func() {
		for {
			err := b.reloadRobot()
			if err != nil {
				continue
			}
			b.handler()
			time.Sleep(time.Second * 22)
		}
	}()
}

func (b *tgBot) handler() {
	ticker := time.NewTicker(time.Minute)
	for {
		select {
		case update := <-b.updates:
			if update.CallbackQuery != nil {
				if update.CallbackQuery.Message.Chat.Type == "private" {
					b.botInlineMessage(update.CallbackQuery)
				} else {
					// b.inlineMessage(update.CallbackQuery)
				}
			} else if update.Message != nil {
				message := update.Message
				userId := int64(message.From.ID)
				if message.NewChatMembers != nil {
					firstName := message.From.FirstName + message.From.LastName
					b.dao.InsertCompanyEmployee(userId, firstName, message.Chat.ID, message.Chat.Title)
				} else if message.LeftChatMember != nil {
					b.dao.DeleteCompanyEmployee(userId)
				} else if len(message.NewChatTitle) > 0 {
					fmt.Println("修改企业名称")
				} else if message.ReplyToMessage != nil {
					if message.Chat.IsGroup() || message.Chat.IsSuperGroup() {
						b.replyMessage(message.ReplyToMessage, message.Text)
					}
				} else if message.Chat.IsGroup() || message.Chat.IsSuperGroup() {
					if message.NewChatTitle != "" {
						// 修改群名称
					} else if message.MigrateFromChatID != 0 && message.MigrateToChatID != 0 {
						// 群升级
					}
				} else {
					if message.Chat.IsGroup() || message.Chat.IsSuperGroup() {
						if message.IsCommand() {
							b.command(update)
						} else if message.GroupChatCreated {
							fmt.Println("创建群聊")
							member, err := b.bot.GetChatMember(tgbotapi.ChatConfigWithUser{ChatID: update.Message.Chat.ID})
							if err != nil {
								log.Println(err)
								return
							}
							fmt.Println(member)
						}
					} else {
						if message.IsCommand() {
							b.botCommand(update)
						}
					}
				}
			} else {
				fmt.Println("未知消息")
			}
		case t := <-ticker.C:
			fmt.Printf("定时获取检查转账详情 %v   %v\n", t, time.Now().In(b.Location))
			go func() {
				var keys []int64
				b.deposited.Range(func(k, v any) bool {
					ok, result := b.queryPayment(v.(string))
					if ok {
						b.dao.UpdateCompanyInfoExpired(k.(int64))
						// 添加更新一条支付记录
						fmt.Println(result)
						keys = append(keys, k.(int64))
					}
					return true
				})
				for k := range keys {
					b.deposited.Delete(k)
				}
			}()
		}
	}
}

// isUserAdmin checks if a user is an admin in a specific chat
func (b *tgBot) isUserAdmin(message *tgbotapi.Message, userID int, chatID int64) bool {
	if message.Chat.IsGroup() || message.Chat.IsSuperGroup() {
		admins, err := b.bot.GetChatAdministrators(tgbotapi.ChatConfig{ChatID: chatID})
		if err != nil {
			return false
		}

		for _, admin := range admins {
			if admin.User.ID == userID {
				return true
			}
		}
		return false
	} else {
		return false
	}
}

func (b *tgBot) command(update tgbotapi.Update) {
	chatId := update.Message.Chat.ID
	msg := tgbotapi.NewMessage(chatId, "")
	command := update.Message.Command()
	commandWithParams := strings.Split(command, " ")
	commandMain := commandWithParams[0]
	commandEnable := false
	userId := update.Message.From.ID
	isAdmin := b.isUserAdmin(update.Message, userId, chatId)
	if isAdmin {
		commandEnable = true
	} else if commandMain == "start" || commandMain == "register" {
		// 员工只能使用 start 命令
		commandEnable = true
	}
	m, _ := b.dao.SelectCompanyInfoById(chatId, nil)
	for i := 0; i < 1; i++ {
		username := fmt.Sprintf("%d", chatId)
		password := fmt.Sprintf("%d", update.UpdateID)
		// enableEvent := true
		enable := false
		if commandEnable {
			if m == nil {
				if commandMain == "init" {
					msg.Text = "<b>欢迎使用打卡机器人</b>\n" +
						fmt.Sprintf("管理后台：<code>%s</code>\n", config.Config.AdminHost) +
						fmt.Sprintf("用户名：<code>%s</code>\n", username) +
						fmt.Sprintf("密码：<code>%s</code>\n", password) +
						fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
						fmt.Sprintf("客服：%s\n\n", config.Config.TgService) +
						"<b>⚠️注意⚠️：</b>充值后请联系客服为您开通权限；<code>start</code> 命令开始打卡"
					msg.ParseMode = "HTML"
					username = fmt.Sprintf("%d", chatId)
					password = fmt.Sprintf("%d", update.UpdateID)
					b.dao.InsertCompanyInfo(update.Message.Chat.Title, chatId, strings.Replace(username, "-", "", -1), password)
				} else {
					msg.Text = "<b>欢迎使用打卡机器人</b>\n\n" +
						"<b>⚠️注意⚠️：</b>请先执行；<code>init</code> 命令"
					msg.ParseMode = "HTML"
				}
				break
			}
			username = *m.AdminUsername
			password = *m.AdminPassword
			// enableEvent = *m.EnableEvent
			enable = *m.Enable
			if !enable && commandMain != "deposited" {
				msg.Text = "您的打卡机器人暂时不能使用；请联系客服\n" +
					fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
					fmt.Sprintf("客服：%s", config.Config.TgService)
				msg.ParseMode = "HTML"
				break
			}
			if m.ExpiredAt.Before(time.Now().In(b.Location)) {
				sss := commandMain == "deposited" || commandMain == "init"
				if isAdmin && sss {
					// 管理员可以使用 deposited 命令
				} else {
					msg.Text = "您的打卡机器人已过期；请充值\n" +
						fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
						fmt.Sprintf("客服：%s", config.Config.TgService)

					msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
						tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonSwitch("执行 /init", "/init")),
					)
					msg.ParseMode = "HTML"
					break
				}
			}
		} else {
			msg.Text = "您不能使用该命令，请咨询您的管理员\n" +
				"您只能使用 <b>start</b> 命令"
			msg.ParseMode = "HTML"
			break
		}

		switch commandMain {
		case "init":
			b.chatId = msg.ChatID
			msg.Text = "<b>欢迎使用打卡机器人</b>\n" +
				fmt.Sprintf("管理后台：<code>%s</code>\n", config.Config.AdminHost) +
				fmt.Sprintf("用户名：<code>%s</code>\n", username) +
				fmt.Sprintf("密码：<code>%s</code>\n", password) +
				fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
				fmt.Sprintf("客服：%s\n\n", config.Config.TgService) +
				"<b>⚠️注意⚠️：</b>充值后请联系客服为您开通权限；<code>start</code> 命令开始打卡"
			msg.ParseMode = "HTML"
		case "start":
			msg.Text = fmt.Sprintf("请在 <a href=\"https://t.me/%s\">考勤机器人</a> 中执行 <code>start</code> 命令开始打卡", b.bot.Self.UserName)
			msg.ParseMode = "HTML"
			// replyMarkup, count := b.updateEvent(enableEvent, chatId)
			// if count > 0 {
			// 	msg.ReplyMarkup = replyMarkup
			// 	msg.Text = "开始考勤"
			// } else {
			// 	msg.Text = "请设置您的考勤事件\n\n" +
			// 		fmt.Sprintf("客服：%s\n\n", config.Config.TgService)
			// }

			// case "settings":
			// 	keyboard := tgbotapi.NewInlineKeyboardMarkup(
			// 		tgbotapi.NewInlineKeyboardRow(
			// 			tgbotapi.NewInlineKeyboardButtonData("启用默认事件", "enable_event"),
			// 			tgbotapi.NewInlineKeyboardButtonData("禁用默认事件", "disable_event"),
			// 		),
			// 	)
			// 	msg.ReplyMarkup = keyboard
			// 	msg.Text = "考勤设置"
		case "deposited":
			msg.Text = deposit
		case "register":
			member, err := b.dao.SelectCompanyEmployee(int64(userId))
			if err != nil || member == nil {
				firstName := update.Message.From.FirstName + update.Message.From.LastName
				b.dao.InsertCompanyEmployee(int64(userId), firstName, chatId, update.Message.Chat.Title)
			}
			msg.Text = fmt.Sprintf("您已成功加入 %s 企业", update.Message.Chat.Title)
		default:
			msg.Text = "不支持的命令"
		}
	}

	ss, err := b.bot.Send(msg)
	if err != nil {
		fmt.Println("发送消息失败", err)
	}
	fmt.Println(ss.MessageID)
}

func (b *tgBot) botCommand(update tgbotapi.Update) {
	chatId := update.Message.Chat.ID
	userId := update.Message.From.ID
	msg := tgbotapi.NewMessage(chatId, "")
	member, err := b.dao.SelectCompanyEmployee(int64(userId))
	if err != nil {
		msg.Text = "您还没有加入企业；请联系客服\n" +
			"或在你所在企业群中使用<code>register</code>命令重新注册\n" +
			fmt.Sprintf("客服：%s", config.Config.TgService)
		msg.ParseMode = "HTML"
	} else {
		m, err := b.dao.SelectCompanyInfoById(*member.CompanyId, nil)
		if err != nil || !*m.Enable || m.ExpiredAt.Before(time.Now().In(b.Location)) {
			msg.Text = "您的企业信息已过期；请联系您的管理员\n" +
				fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
				fmt.Sprintf("客服：%s", config.Config.TgService)
			msg.ParseMode = "HTML"
		} else {
			command := update.Message.Command()
			commandWithParams := strings.Split(command, " ")
			commandMain := commandWithParams[0]
			switch commandMain {
			case "start":
				replyMarkup, count := b.updateEvent(true, *member.CompanyId)
				if count > 0 {
					msg.ReplyMarkup = replyMarkup
					msg.Text = "开始考勤"
				} else {
					msg.Text = "请设置您的考勤事件\n\n" +
						fmt.Sprintf("客服：%s\n\n", config.Config.TgService)
				}
			default:
				msg.Text = "不支持的命令"
			}
		}

	}

	ss, err := b.bot.Send(msg)
	if err != nil {
		fmt.Println("发送消息失败", err)
	}
	fmt.Println(ss.MessageID)
}

func (b *tgBot) inlineMessage(query *tgbotapi.CallbackQuery) {
	chatId := query.Message.Chat.ID
	firstName := query.From.FirstName + query.From.LastName
	msg := tgbotapi.NewMessage(chatId, "")
	text := ""
	now := time.Now().In(b.Location)
	nowStr := now.Format("2006-01-02 15:04:05")
	record := true
	noUpdate := false
	eventId := int64(0)
	isLast := false
	eventName := ""
	count := 0
	todayFinished := false
	fromId := query.From.ID
	event := query.Data
	// 当前是在打卡上班
	isWorking := strings.Contains(event, "上班")
	records, currentDay, err := b.dao.SelectCompanyRecordById(chatId, int64(fromId), isWorking)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	switch query.Data {
	// case "上班":
	// 	text = fmt.Sprintf("%s: 上班 %s", firstName, nowStr)
	// 	event = query.Data
	// 	break
	// case "下班":
	// 	text = fmt.Sprintf("%s: 下班 %s", firstName, nowStr)
	// 	event = query.Data
	// 	break
	// case "吃饭":
	// 	text = "吃饭开始和结束都需要打卡哟"
	// 	keyboard := tgbotapi.NewInlineKeyboardMarkup(
	// 		tgbotapi.NewInlineKeyboardRow(
	// 			tgbotapi.NewInlineKeyboardButtonData("开始吃饭", "start_eat"),
	// 			tgbotapi.NewInlineKeyboardButtonData("结束吃饭", "stop_eat"),
	// 		),
	// 	)
	// 	msg.ReplyMarkup = keyboard
	// 	noUpdate = true
	// 	break
	// case "抽烟":
	// 	text = "抽烟开始和结束都需要打卡哟"
	// 	keyboard := tgbotapi.NewInlineKeyboardMarkup(
	// 		tgbotapi.NewInlineKeyboardRow(
	// 			tgbotapi.NewInlineKeyboardButtonData("开始抽烟", "start_smoking"),
	// 			tgbotapi.NewInlineKeyboardButtonData("结束抽烟", "stop_smoking"),
	// 		),
	// 	)
	// 	msg.ReplyMarkup = keyboard
	// 	noUpdate = true
	// 	break
	// case "卫生间":
	// 	text = "卫生间开始和结束都需要打卡哟"
	// 	keyboard := tgbotapi.NewInlineKeyboardMarkup(
	// 		tgbotapi.NewInlineKeyboardRow(
	// 			tgbotapi.NewInlineKeyboardButtonData("开始卫生间", "start_toilet"),
	// 			tgbotapi.NewInlineKeyboardButtonData("结束卫生间", "stop_toilet"),
	// 		),
	// 	)
	// 	msg.ReplyMarkup = keyboard
	// 	noUpdate = true
	// 	break
	// case "start_eat":
	// 	text = fmt.Sprintf("%s: 开始吃饭 %s", firstName, nowStr)
	// 	event = "开始吃饭"
	// 	break
	// case "stop_eat":
	// 	text = fmt.Sprintf("%s: 结束吃饭 %s", firstName, nowStr)
	// 	event = "结束吃饭"
	// 	break
	// case "start_smoking":
	// 	text = fmt.Sprintf("%s: 开始抽烟 %s", firstName, nowStr)
	// 	event = "开始抽烟"
	// 	break
	// case "stop_smoking":
	// 	text = fmt.Sprintf("%s: 结束抽烟 %s", firstName, nowStr)
	// 	event = "结束抽烟"
	// 	break
	// case "start_toilet":
	// 	text = fmt.Sprintf("%s: 开始卫生间 %s", firstName, nowStr)
	// 	event = "开始卫生间"
	// 	break
	// case "stop_toilet":
	// 	text = fmt.Sprintf("%s: 结束卫生间 %s", firstName, nowStr)
	// 	event = "结束卫生间"
	// 	break
	// case "enable_event":
	// 	if b.isUserAdmin(query.Message, fromId, chatId) {
	// 		text = "启用默认事件"
	// 		msg.ReplyMarkup = b.updateEvent(true, chatId)
	// 		b.dao.UpdateCompanyInfo(chatId, true)
	// 	} else {
	// 		text = "您不能使用该命令，请咨询您的管理员"
	// 	}
	// 	noUpdate = true
	// 	break
	// case "disable_event":
	// 	if b.isUserAdmin(query.Message, fromId, chatId) {
	// 		text = "禁用默认事件"
	// 		msg.ReplyMarkup = b.updateEvent(false, chatId)
	// 		b.dao.UpdateCompanyInfo(chatId, false)
	// 	} else {
	// 		text = "您不能使用该命令，请咨询您的管理员"
	// 	}
	// 	noUpdate = true
	// 	break
	default:
		names := strings.Split(query.Data, "-")
		e, err := b.dao.SelectCompanyEventByName(chatId, names[0])
		if err != nil {
			text = "不支持的事件"
			break
		}
		if e == nil {
			return
		}
		eventId = *e.Id
		eventName = *e.EventName
		if *e.IsFixedTime {
			if records == nil && !isWorking {
				text = fmt.Sprintf("%s: 你还没有开始<code>上班</code>", firstName)
			} else {
				working := false
				unWorking := false
				if records != nil {
					events, _ := records.GetEvents()
					for _, et := range events {
						if strings.Contains(et.Name, "上班") {
							working = true
						}
						if strings.Contains(et.Name, "下班") {
							unWorking = true
							todayFinished = true
						}
					}
					if !unWorking && working && isWorking {
						text = fmt.Sprintf("%s: 你已打卡<code>上班</code>", firstName)
						break
					}
					if unWorking && strings.Contains(event, "上班") {
						text = fmt.Sprintf("%s: 你已打卡<code>下班</code>，不能再次打卡<code>上班</code>", firstName)
						break
					}
					if unWorking && strings.Contains(event, "下班") {
						text = fmt.Sprintf("%s: 你已打卡<code>下班</code>", firstName)
						break
					}
				}
				option, t, err := b.timeParse(*e.EventTime, *e.ErrorTipOptions, now)
				if err != nil {
					return
				}
				isLast = true
				switch option {
				case 1:
					text = fmt.Sprintf("%s: %s %s  %s  %s", firstName, event, nowStr, *e.ErrorMsg, t)
				case 2:
					text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
				case -1:
					text = fmt.Sprintf("%s: %s %s  %s  %s", firstName, event, nowStr, *e.ErrorMsg, t)
				case -2:
					text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
				}
			}
		} else {
			// 有事件流程
			cs, err := e.GetCommand()
			if err != nil {
				return
			}
			if len(cs) <= 0 {
				text = "⚠️确认事件流程是否配置正确⚠️"
				break
			}
			lastCommand := cs[len(cs)-1]
			if len(names) >= 2 {
				event = names[1]
				var temp *modes.Command
				for _, c := range cs {
					if c.Title == names[1] {
						temp = c
						break
					}
				}
				if temp == nil {
					return
				}
				if records == nil {
					text = fmt.Sprintf("%s: 你还没有开始<code>上班</code>", firstName)
				} else {
					events, _ := records.GetEvents()
					unWorking := false
					for _, et := range events {
						if strings.Contains(et.Name, "下班") {
							unWorking = true
							todayFinished = true
							break
						}
					}
					if unWorking {
						text = fmt.Sprintf("%s: 你已打卡<code>下班</code>", firstName)
						break
					}
					lastEvent := events[0]
					if lastEvent.IsLast && lastCommand.Title == names[1] {
						text = fmt.Sprintf("%s: 你还没有开始 <code>%s</code>", firstName, *e.EventName)
						break
					}
					for _, et := range events {
						if et.EventId == *e.Id {
							count = et.Count
							break
						}
					}
					if lastCommand.Title == names[1] {
						isLast = true
						count++
					}
					if lastEvent.IsLast || isLast {
						if *e.IsFixedTimeEvent {
							option, t, err := b.timeParse(temp.Time, temp.ErrorTipOptions, now)
							if err != nil {
								return
							}
							switch option {
							case 1:
								text = fmt.Sprintf("%s: %s %s %s %s", firstName, event, nowStr, temp.ErrorMsg, t)
							case 2:
								text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
							case -1:
								text = fmt.Sprintf("%s: %s %s %s %s", firstName, event, nowStr, temp.ErrorMsg, t)
							case -2:
								text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
							}
						} else {
							lastTime, _ := time.ParseInLocation("2006-01-02 15:04:05", events[0].Time, now.Location())
							duration, _ := strconv.Atoi(*e.EventDuration)
							exceeds := int(lastTime.Sub(now).Abs().Seconds()) - duration*60
							if exceeds > 0 && temp.ErrorMsg != "" {
								text = fmt.Sprintf("%s: %s %s %s %s 您今日已<code>%s</code><b>%d</b>次", firstName, event, nowStr, temp.ErrorMsg, b.format(exceeds), *e.EventName, count)
							} else {
								text = fmt.Sprintf("%s: %s %s 您今日已<code>%s</code><b>%d</b>次", firstName, event, nowStr, *e.EventName, count)
							}
						}
					} else {
						text = fmt.Sprintf("%s: <code>%s</code> 没有结束", firstName, lastEvent.EventName)
					}
				}

			} else {
				if records == nil {
					text = fmt.Sprintf("%s: 你还没有开始<code>上班</code>", firstName)
				} else {
					unWorking := false
					events, _ := records.GetEvents()
					for _, et := range events {
						if strings.Contains(et.Name, "下班") {
							unWorking = true
							todayFinished = true
							break
						}
					}
					if unWorking {
						text = fmt.Sprintf("%s: 你已打卡<code>下班</code>", firstName)
						break
					}

					lastEvent := events[0]
					if lastCommand.Title == names[0] || lastEvent.EventName == names[0] {
						isLast = true
					}
					if lastEvent.IsLast || isLast {
						buttons := make([]tgbotapi.InlineKeyboardButton, 0)
						for _, e := range cs {
							data := fmt.Sprintf("%s-%s", query.Data, e.Data)
							buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(e.Title, data))
						}
						if len(buttons) > 0 {
							keyboard := tgbotapi.NewInlineKeyboardMarkup(
								tgbotapi.NewInlineKeyboardRow(buttons...),
							)
							msg.ReplyMarkup = keyboard
							text = fmt.Sprintf("%s每一步都需要打卡哟", *e.EventName)
							noUpdate = true
						}
					} else {
						text = fmt.Sprintf("%s: <code>%s</code> 没有结束", firstName, lastEvent.EventName)
					}
				}
			}
		}
	}

	desc, _, enableEvent := b.isExpired(chatId, text)
	msg.Text = desc
	msg.ParseMode = "HTML"
	_, err = b.bot.Send(msg)
	if err != nil {
		fmt.Println("发送消息失败", err)
	}

	b.bot.DeleteMessage(tgbotapi.NewDeleteMessage(chatId, query.Message.MessageID))
	msg.ReplyMarkup, _ = b.updateEvent(enableEvent, chatId)
	if !noUpdate {
		if todayFinished {
			msg.Text = "今日考勤结束"
		} else {
			msg.Text = "开启考勤"
		}
		b.bot.Send(msg)
	}

	if record {
		events := make([]*modes.Workflows, 0)
		events = append(events, &modes.Workflows{
			Name:      event,
			Time:      nowStr,
			EventId:   eventId,
			IsLast:    isLast,
			EventName: eventName,
			Count:     count,
		})
		if records == nil {
			b.dao.InsertCompanyRecord(chatId, query.Message.Chat.Title, int64(fromId), firstName, events)
		} else {
			es, _ := records.GetEvents()
			if es != nil {
				es = append(events, es...)
			} else {
				es = events
			}
			b.dao.UpdateCompanyRecord(chatId, int64(fromId), es, currentDay)
		}
	}
}

func (b *tgBot) botInlineMessage(query *tgbotapi.CallbackQuery) {
	chatId := query.Message.Chat.ID
	userId := query.From.ID
	private := tgbotapi.NewMessage(chatId, "")
	member, err := b.dao.SelectCompanyEmployee(int64(userId))
	if err != nil {
		private.Text = "您还没有加入企业；请联系客服\n" +
			"或在你所在企业群中使用<code>register</code>命令重新注册\n" +
			fmt.Sprintf("客服：%s", config.Config.TgService)
		private.ParseMode = "HTML"
		_, err = b.bot.Send(private)
		if err != nil {
			fmt.Println("发送消息失败", err)
		}
		return
	}
	companyId := *member.CompanyId
	group := tgbotapi.NewMessage(*member.CompanyId, "")
	firstName := query.From.FirstName + query.From.LastName
	text := ""
	now := time.Now().In(b.Location)
	nowStr := now.Format("2006-01-02 15:04:05")
	record := false
	noUpdate := false
	eventId := int64(0)
	isLast := false
	eventName := ""
	count := 0
	todayFinished := false
	fromId := query.From.ID
	event := query.Data
	// 当前是在打卡上班
	isWorking := strings.Contains(event, "上班")
	records, currentDay, err := b.dao.SelectCompanyRecordById(*member.CompanyId, int64(fromId), isWorking)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}

	for i := 0; i < 1; i++ {
		names := strings.Split(query.Data, "-")
		e, err := b.dao.SelectCompanyEventByName(*member.CompanyId, names[0])
		if err != nil {
			text = "不支持的事件"
			group.ChatID = chatId
			break
		}
		if e == nil {
			return
		}
		eventId = *e.Id
		eventName = *e.EventName
		if *e.IsFixedTime {
			if records == nil && !isWorking {
				text = fmt.Sprintf("%s: 你还没有开始<code>上班</code>", firstName)
				group.ChatID = chatId
			} else {
				working := false
				unWorking := false
				if records != nil {
					events, _ := records.GetEvents()
					for _, et := range events {
						if strings.Contains(et.Name, "上班") {
							working = true
						}
						if strings.Contains(et.Name, "下班") {
							unWorking = true
							todayFinished = true
						}
					}
					if !unWorking && working && isWorking {
						text = fmt.Sprintf("%s: 你已打卡<code>上班</code>", firstName)
						group.ChatID = chatId
						break
					}
					// if unWorking && strings.Contains(event, "上班") {
					// 	text = fmt.Sprintf("%s: 你已打卡<code>下班</code>，不能再次打卡<code>上班</code>", firstName)
					// 	group.ChatID = chatId
					// 	break
					// }
					// if unWorking && strings.Contains(event, "下班") {
					// 	text = fmt.Sprintf("%s: 你已打卡<code>下班</code>", firstName)
					// 	group.ChatID = chatId
					// 	break
					// }
				}
				option, t, err := b.timeParse(*e.EventTime, *e.ErrorTipOptions, now)
				if err != nil {
					return
				}
				isLast = true
				record = true
				switch option {
				case 1:
					text = fmt.Sprintf("%s: %s %s  %s  %s", firstName, event, nowStr, *e.ErrorMsg, t)
				case 2:
					text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
				case -1:
					text = fmt.Sprintf("%s: %s %s  %s  %s", firstName, event, nowStr, *e.ErrorMsg, t)
				case -2:
					text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
				}
			}
		} else {
			// 有事件流程
			cs, err := e.GetCommand()
			if err != nil {
				return
			}
			if len(cs) <= 0 {
				text = "⚠️确认事件流程是否配置正确⚠️"
				group.ChatID = chatId
				break
			}
			lastCommand := cs[len(cs)-1]
			if len(names) >= 2 {
				event = names[1]
				var temp *modes.Command
				for _, c := range cs {
					if c.Title == names[1] {
						temp = c
						break
					}
				}
				if temp == nil {
					return
				}
				if records == nil {
					text = fmt.Sprintf("%s: 你还没有开始<code>上班</code>", firstName)
					group.ChatID = chatId
				} else {
					events, _ := records.GetEvents()
					unWorking := false
					if !b.checkWorking(events) {
						unWorking = true
						todayFinished = true
						break
					}
					if unWorking {
						text = fmt.Sprintf("%s: 你已打卡<code>下班</code>", firstName)
						group.ChatID = chatId
						break
					}
					lastEvent := events[0]
					if lastEvent.IsLast && lastCommand.Title == names[1] {
						text = fmt.Sprintf("%s: 你还没有开始 <code>%s</code>", firstName, *e.EventName)
						group.ChatID = chatId
						break
					}
					for _, et := range events {
						if et.EventId == *e.Id {
							count = et.Count
							break
						}
					}
					if lastCommand.Title == names[1] {
						isLast = true
						count++
					}
					if lastEvent.IsLast || isLast {
						if *e.IsFixedTimeEvent {
							option, t, err := b.timeParse(temp.Time, temp.ErrorTipOptions, now)
							if err != nil {
								return
							}
							switch option {
							case 1:
								text = fmt.Sprintf("%s: %s %s %s %s", firstName, event, nowStr, temp.ErrorMsg, t)
							case 2:
								text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
								record = true
							case -1:
								text = fmt.Sprintf("%s: %s %s %s %s", firstName, event, nowStr, temp.ErrorMsg, t)
							case -2:
								text = fmt.Sprintf("%s: %s %s", firstName, event, nowStr)
								record = true
							}
						} else {
							lastTime, _ := time.ParseInLocation("2006-01-02 15:04:05", events[0].Time, now.Location())
							duration, _ := strconv.Atoi(*e.EventDuration)
							exceeds := int(lastTime.Sub(now).Abs().Seconds()) - duration*60
							if exceeds > 0 && temp.ErrorMsg != "" {
								text = fmt.Sprintf("%s: %s %s %s %s 您今日已<code>%s</code><b>%d</b>次", firstName, event, nowStr, temp.ErrorMsg, b.format(exceeds), *e.EventName, count)
							} else {
								text = fmt.Sprintf("%s: %s %s 您今日已<code>%s</code><b>%d</b>次", firstName, event, nowStr, *e.EventName, count)
							}
							record = true
						}
					} else {
						text = fmt.Sprintf("%s: <code>%s</code> 没有结束", firstName, lastEvent.EventName)
					}
				}

			} else {
				if records == nil {
					text = fmt.Sprintf("%s: 你还没有开始<code>上班</code>", firstName)
					group.ChatID = chatId
				} else {
					unWorking := false
					events, _ := records.GetEvents()
					if !b.checkWorking(events) {
						unWorking = true
						todayFinished = true
						break
					}
					if unWorking {
						text = fmt.Sprintf("%s: 你已打卡<code>下班</code>", firstName)
						group.ChatID = chatId
						break
					}

					lastEvent := events[0]
					if lastCommand.Title == names[0] || lastEvent.EventName == names[0] {
						isLast = true
					}
					if lastEvent.IsLast || isLast {
						buttons := make([]tgbotapi.InlineKeyboardButton, 0)
						for _, e := range cs {
							data := fmt.Sprintf("%s-%s", query.Data, e.Data)
							buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(e.Title, data))
						}
						if len(buttons) > 0 {
							keyboard := tgbotapi.NewInlineKeyboardMarkup(
								tgbotapi.NewInlineKeyboardRow(buttons...),
							)
							private.ReplyMarkup = keyboard
							text = fmt.Sprintf("%s每一步都需要打卡哟", *e.EventName)
							noUpdate = true
							group.ChatID = chatId
						}
					} else {
						text = fmt.Sprintf("%s: <code>%s</code> 没有结束", firstName, lastEvent.EventName)
						group.ChatID = chatId
					}
				}
			}
		}
	}

	desc, _, _ := b.isExpired(*member.CompanyId, text)
	// 打卡消息发到群中
	group.Text = desc
	group.ParseMode = "HTML"
	_, err = b.bot.Send(group)
	if err != nil {
		fmt.Println("发送消息失败", err)
	}

	b.bot.DeleteMessage(tgbotapi.NewDeleteMessage(chatId, query.Message.MessageID))
	if !noUpdate {
		private.ReplyMarkup, _ = b.updateEvent(true, companyId)
	}
	if todayFinished {
		private.Text = "今日考勤结束"
	} else {
		private.Text = "开启考勤"
	}
	b.bot.Send(private)
	if record {
		events := make([]*modes.Workflows, 0)
		events = append(events, &modes.Workflows{
			Name:      event,
			Time:      nowStr,
			EventId:   eventId,
			IsLast:    isLast,
			EventName: eventName,
			Count:     count,
		})
		if records == nil {
			err := b.dao.InsertCompanyRecord(companyId, *member.CompanyName, int64(fromId), firstName, events)
			if err != nil {
				fmt.Printf("添加打卡记录失败: %v\n", err)
			}
		} else {
			es, _ := records.GetEvents()
			if es != nil {
				es = append(events, es...)
			} else {
				es = events
			}
			b.dao.UpdateCompanyRecord(companyId, int64(fromId), es, currentDay)
		}
	}
}

func (b *tgBot) checkWorking(events []*modes.Workflows) bool {
	if len(events) > 0 {
		name := events[0].Name
		if strings.Contains(name, "下班") {
			return false
		} else {
			return true
		}
	}
	return false
}

func (b *tgBot) format(seconds int) string {
	hours := seconds / 3600 // 计算小时数
	remainingSeconds := seconds % 3600
	minutes := remainingSeconds / 60 // 计算分钟数
	secs := remainingSeconds % 60    // 计算秒数

	// 根据小时、分钟和秒的值格式化输出
	if hours > 0 {
		if minutes > 0 {
			return fmt.Sprintf("%d小时%d分钟%d秒", hours, minutes, secs)
		}
		return fmt.Sprintf("%d小时%d秒", hours, secs)
	} else if minutes > 0 {
		return fmt.Sprintf("%d分钟%d秒", minutes, secs)
	}
	return fmt.Sprintf("%d秒", secs)
}

func (b *tgBot) timeParse(ts string, errorTipOptions string, now time.Time) (int, string, error) {
	times := strings.Split(ts, ":")
	if len(times) < 2 {
		return 0, "", fmt.Errorf("事件格式错误")
	}
	hour, _ := strconv.Atoi(times[0])
	minutes, _ := strconv.Atoi(times[1])
	year, month, day := now.Date()
	fixedTime := time.Date(year, month, day, hour, minutes, 0, 0, now.Location())
	if errorTipOptions == "before" {
		if now.Before(fixedTime) {
			return 1, b.format(int(fixedTime.Sub(now).Seconds())), nil
		} else {
			return 2, "", nil
		}
	} else {
		if now.After(fixedTime) {
			return -1, b.format(int(now.Sub(fixedTime).Seconds())), nil
		} else {
			return -2, "", nil
		}
	}
}

func (b *tgBot) replyMessage(message *tgbotapi.Message, paymentAddr string) {
	// https://usdt.tokenview.io/api/usdt/addresstxlist/TBFBMrkGwtKYqeRt54VhgPhQaMTBKW5auT/1/10
	if message.Text != deposit {
		return
	}
	ok, result := b.queryPayment(paymentAddr)
	if ok {
		b.dao.UpdateCompanyInfoExpired(message.Chat.ID)
		// 添加更新一条支付记录
		fmt.Println(result)
	} else {
		b.deposited.Store(message.Chat.ID, paymentAddr)
	}
}

func (b *tgBot) queryPayment(paymentAddr string) (bool, *PaymentResult) {
	url := fmt.Sprintf("https://usdt.tokenview.io/api/usdt/addresstxlist/%s/1/10", config.Config.PaymentAddress)
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, nil
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, nil
	}
	if response.StatusCode != http.StatusOK {
		return false, nil
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return false, nil
	}
	var resp UsdtResp
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return false, nil
	}
	if resp.Code != 1 {
		fmt.Printf("获取支付详情 %s\n", resp.Msg)
		return false, nil
	}
	for _, tx := range resp.Data.Txs {
		if tx.From == paymentAddr {
			amount, _ := strconv.ParseFloat(tx.Value, 64)
			result := new(PaymentResult)
			result.From = tx.From
			result.TxID = tx.Txid
			result.Time = tx.Time
			result.Amount = amount / 1000000
			return true, result
		}
	}
	return false, nil
}

func (b *tgBot) queryPaymentFromTrc20(paymentAddr string) (bool, *PaymentResult) {
	// https://trc20.im/index.php/home/rowlist/?addr=&page=1&limit=64&addr=TV9rjTFtiJ8T3ELiBk5yUZSL97aiToecZG
	url := fmt.Sprintf("https://trc20.im/index.php/home/rowlist/?addr=&page=1&limit=10&addr=%s", config.Config.PaymentAddress)
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, nil
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, nil
	}
	if response.StatusCode != http.StatusOK {
		return false, nil
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return false, nil
	}
	var resp Trc20Resp
	err = json.Unmarshal(body, &resp)
	if err != nil {
		return false, nil
	}
	if resp.Code != 0 {
		fmt.Printf("获取支付详情 %s\n", resp.Msg)
		return false, nil
	}
	for _, tx := range resp.Data {
		if tx.From == paymentAddr {
			result := new(PaymentResult)
			result.From = tx.From
			result.TxID = tx.TxID
			result.Time = tx.BlockTs
			result.Amount = tx.Amount
			return true, result
		}
	}
	return false, nil
}

func (b *tgBot) updateEvent(_ bool, chatId int64) (tgbotapi.InlineKeyboardMarkup, int) {
	// defaults := func() []tgbotapi.InlineKeyboardButton {
	// 	buttons := make([]tgbotapi.InlineKeyboardButton, 0)
	// 	if enable {
	// 		buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData("吃饭", "吃饭"))
	// 		buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData("抽烟", "抽烟"))
	// 		buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData("卫生间", "卫生间"))
	// 	}
	// 	return buttons
	// }

	customs := func() []tgbotapi.InlineKeyboardButton {
		buttons := make([]tgbotapi.InlineKeyboardButton, 0)
		events, err := b.dao.SelectCompanyEvent(chatId)
		if err != nil {
			return buttons
		}
		for _, e := range events {
			buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(*e.EventName, *e.EventName))
		}
		return buttons
	}

	// buttons1 := defaults()
	buttons2 := customs()
	count := 0
	buttons := tgbotapi.NewInlineKeyboardMarkup()
	// buttons.InlineKeyboard = append(buttons.InlineKeyboard, tgbotapi.NewInlineKeyboardRow(
	// 	tgbotapi.NewInlineKeyboardButtonData("上班", "上班"),
	// 	tgbotapi.NewInlineKeyboardButtonData("下班", "下班"),
	// ))

	// if len(buttons1) > 0 {
	// 	buttons.InlineKeyboard = append(buttons.InlineKeyboard, buttons1)
	// }
	if len(buttons2) > 0 {
		row := len(buttons2) / 3
		for i := 0; i < row; i++ {
			buttons.InlineKeyboard = append(buttons.InlineKeyboard, buttons2[i*3:(i+1)*3])
		}
		buttons.InlineKeyboard = append(buttons.InlineKeyboard, buttons2[row*3:])
		count += len(buttons2)
	}
	return buttons, count
}

func (b *tgBot) isExpired(chatId int64, text string) (string, bool, bool) {
	enable := true
	company, err := b.dao.SelectCompanyInfoById(chatId, &enable)
	expired := false
	enableEvent := true
	if err != nil {
		text = "您的打卡机器人暂时不能使用；请联系客服\n" +
			fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
			fmt.Sprintf("客服：%s", config.Config.TgService)
		expired = true
	} else {
		if company != nil {
			waring := ""
			if time.Until(*company.ExpiredAt).Minutes() < 120 && !company.ExpiredAt.Before(time.Now().In(b.Location)) {
				expired := formatDuration(time.Until(*company.ExpiredAt))
				waring = fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
					fmt.Sprintf("客服：%s\n\n", config.Config.TgService) +
					fmt.Sprintf("⚠️注意⚠️：您的打卡机器人将在 <b>%s</b> 后到期；为了不影响您的正常使用，请尽快续费。如已充值，请联系客服\n", expired)
			}
			if company.ExpiredAt.Before(time.Now().In(b.Location)) {
				text = fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
					fmt.Sprintf("客服：%s\n\n", config.Config.TgService) +
					"⚠️注意⚠️：您的打卡机器人<b>已到期</b>；请联系客服"
				expired = true
			}
			if len(waring) > 0 {
				text = fmt.Sprintf("%s\n%s", text, waring)
			}
			enableEvent = *company.EnableEvent
		} else {
			text = "您的打卡机器人暂时不能使用；请联系客服\n" +
				fmt.Sprintf("充值地址：<code>%s</code>\n", config.Config.PaymentAddress) +
				fmt.Sprintf("客服：%s", config.Config.TgService)
			expired = true
		}
	}
	return text, expired, enableEvent
}

// 读取最新的配置
func (b *tgBot) reloadRobot() error {
	err := b.loadBot()
	if err != nil {
		return err
	}

	return nil
}

// 加载 bot 对象的配置
func (b *tgBot) loadBot() error {
	b.closeBot()

	bot, err := tgbotapi.NewBotAPI(b.config.Token)
	if err != nil {
		return err
	}

	// 获取机器人自身信息
	botInfo, err := bot.GetMe()
	if err != nil {
		return err
	}

	fmt.Println("当前机器人信息：", botInfo.UserName, botInfo.FirstName, botInfo.LastName)
	b.bot = bot

	// 获取最新的更新通道
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, err := b.bot.GetUpdatesChan(u)
	if err != nil {
		return err
	}
	b.updates = updates

	b.setCommand()

	return nil
}

type Command struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

func (b *tgBot) setCommand() {
	command := func(commands []Command, types string) {
		data, err := json.Marshal(map[string]interface{}{
			"commands": commands,
			"scope": map[string]interface{}{
				"type": types, // 私聊命令
			},
		})
		if err != nil {
			log.Fatalf("Error marshalling commands: %v", err)
		}
		apiURL := "https://api.telegram.org/bot" + b.config.Token + "/setMyCommands"
		resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(data))
		if err != nil {
			log.Fatalf("Error making request: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Fatalf("Failed to set commands, status code: %d", resp.StatusCode)
		}

		var result map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			log.Fatalf("Error decoding response: %v", err)
		}

		if result["ok"].(bool) {
			log.Println("Commands set successfully")
		} else {
			log.Printf("Failed to set commands: %v", result["description"])
		}
	}

	commands := []Command{
		{Command: "start", Description: "开始打卡"},
	}
	command(commands, "all_private_chats")
	commands = []Command{
		{Command: "start", Description: "开始打卡"},
		{Command: "register", Description: "注册之后开始考勤"},
	}
	command(commands, "all_group_chats")
	commands = []Command{
		{Command: "init", Description: "初始化"},
		{Command: "start", Description: "开始打卡"},
		{Command: "deposited", Description: "我已充值"},
		{Command: "register", Description: "注册之后开始考勤"},
	}
	command(commands, "all_chat_administrators")
}

func (b *tgBot) closeBot() {
	if b.bot != nil {
		b.bot.StopReceivingUpdates()
		b.bot = nil
	}
}
