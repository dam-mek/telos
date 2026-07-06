package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Кнопки главного меню (постоянная reply-клавиатура; руками печатается только сумма).
const (
	btnExpense  = "➕ Трата"
	btnDay      = "📊 День"
	btnOverview = "🎯 Обзор"
	btnJournal  = "📜 Журнал"
	btnSnapshot = "📸 Снапшот"
)

// step — чего бот ждёт текстом (всё остальное — кнопки).
type step int

const (
	stepIdle           step = iota
	stepWizardAmount        // сумма новой траты
	stepEditAmount          // новая сумма траты из журнала
	stepEditDate            // новая дата траты из журнала
	stepSnapshotAmount      // подтверждённый баланс для снапшота
)

// session — состояние диалога. Пользователь один (whitelist по chat_id), сессия одна.
type session struct {
	step step

	// визард траты
	wizardMsgID int64
	cats        []ExpenseCategory
	catID       int
	catName     string
	subID       int
	subName     string
	amount      int64
	tags        []Tag
	chosen      map[int]bool

	// правка из журнала
	editID       int
	journalMsgID int64
}

// Bot — цикл поллинга + обработчики. Ходит только в REST API (не в БД).
type Bot struct {
	tg     *TG
	api    *API
	chatID int64
	log    *log.Logger
	s      session
}

func New(tg *TG, api *API, chatID int64, logger *log.Logger) *Bot {
	return &Bot{tg: tg, api: api, chatID: chatID, log: logger}
}

func mainMenu() *ReplyKeyboardMarkup {
	return &ReplyKeyboardMarkup{
		Keyboard: [][]KeyboardButton{
			{{Text: btnExpense}, {Text: btnDay}},
			{{Text: btnOverview}, {Text: btnJournal}},
			{{Text: btnSnapshot}},
		},
		ResizeKeyboard: true,
		IsPersistent:   true,
	}
}

// Run крутит длинный поллинг до отмены контекста.
func (b *Bot) Run(ctx context.Context) error {
	var offset int64
	b.log.Printf("telos-bot: поллинг запущен (chat %d)", b.chatID)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		updates, err := b.tg.GetUpdates(offset)
		if err != nil {
			b.log.Printf("getUpdates: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			b.handle(u)
		}
	}
}

func (b *Bot) handle(u Update) {
	defer func() {
		if p := recover(); p != nil {
			b.log.Printf("PANIC в обработчике: %v", p)
		}
	}()
	switch {
	case u.Message != nil:
		if u.Message.Chat.ID != b.chatID {
			b.log.Printf("чужой chat_id %d — игнорирую", u.Message.Chat.ID)
			return
		}
		b.onMessage(u.Message)
	case u.CallbackQuery != nil:
		if u.CallbackQuery.Message == nil || u.CallbackQuery.Message.Chat.ID != b.chatID {
			return
		}
		b.onCallback(u.CallbackQuery)
	}
}

// ─────────────── сообщения ───────────────

func (b *Bot) onMessage(m *Message) {
	switch m.Text {
	case "/start":
		b.s = session{}
		b.send("Telos на связи. Всё кнопками, руками — только сумма.", mainMenu())
	case btnExpense:
		b.startWizard()
	case btnDay, "/day":
		b.showDay()
	case btnOverview, "/b":
		b.showOverview()
	case btnJournal:
		b.showJournal()
	case btnSnapshot:
		b.s = session{step: stepSnapshotAmount}
		b.send("📸 Подтверждённый баланс на счёте (₽)?", nil)
	default:
		b.onText(m.Text)
	}
}

// onText — свободный текст: интерпретация зависит от шага диалога.
func (b *Bot) onText(text string) {
	switch b.s.step {
	case stepWizardAmount:
		kop, err := parseAmount(text)
		if err != nil {
			b.send("Не понял сумму. Пример: 350 или 350.50", nil)
			return
		}
		b.s.amount = kop
		b.askTags()
	case stepEditAmount:
		kop, err := parseAmount(text)
		if err != nil {
			b.send("Не понял сумму. Пример: 350 или 350.50", nil)
			return
		}
		if err := b.api.UpdateExpenseAmount(b.s.editID, kop); err != nil {
			b.sendErr(err)
			return
		}
		b.s = session{}
		b.send("✅ Сумма обновлена.", mainMenu())
		b.showJournal()
	case stepEditDate:
		d, err := parseDate(text)
		if err != nil {
			b.send("Не понял дату. Пример: 2026-07-05 или 05.07.2026", nil)
			return
		}
		if err := b.api.UpdateExpenseDate(b.s.editID, d); err != nil {
			b.sendErr(err)
			return
		}
		b.s = session{}
		b.send("✅ Дата обновлена.", mainMenu())
		b.showJournal()
	case stepSnapshotAmount:
		kop, err := parseAmount(text)
		if err != nil {
			b.send("Не понял сумму. Пример: 67000 или 67000.50", nil)
			return
		}
		b.takeSnapshot(kop)
	default:
		b.send("Пользуйся кнопками меню 👇", mainMenu())
	}
}

// ─────────────── callback-кнопки ───────────────

func (b *Bot) onCallback(q *CallbackQuery) {
	ack := "" // текст-тост поверх чата; пусто — просто убрать «часики»
	action, idStr, _ := strings.Cut(q.Data, ":")
	id, _ := strconv.Atoi(idStr)

	switch action {
	case "wcat":
		b.wizardPickCategory(id)
	case "wback":
		b.wizardShowCategories()
	case "wsub":
		b.wizardPickSubcategory(id)
	case "wtag":
		b.wizardToggleTag(id)
	case "wsave":
		b.wizardSave()
	case "wcancel":
		b.s = session{}
		_ = b.tg.EditMessage(b.chatID, q.Message.MessageID, "Отменено.", nil)
	case "jpick":
		b.journalPick(q.Message.MessageID, id)
	case "jamt":
		b.s = session{step: stepEditAmount, editID: id, journalMsgID: q.Message.MessageID}
		b.send(fmt.Sprintf("✏️ Новая сумма (₽) для траты #%d:", id), nil)
	case "jdate":
		b.s = session{step: stepEditDate, editID: id, journalMsgID: q.Message.MessageID}
		b.send(fmt.Sprintf("📅 Новая дата для траты #%d (ГГГГ-ММ-ДД или ДД.ММ.ГГГГ):", id), nil)
	case "jdel":
		b.journalConfirmDelete(q.Message.MessageID, id)
	case "jdelok":
		if err := b.api.DeleteExpense(id); err != nil {
			b.sendErr(err)
		} else {
			ack = "Удалено"
			b.refreshJournal(q.Message.MessageID)
		}
	case "jback":
		b.refreshJournal(q.Message.MessageID)
	}
	_ = b.tg.AnswerCallback(q.ID, ack)
}

// ─────────────── 📊 День и 🎯 Обзор (read-only, панели C/A/B) ───────────────

func (b *Bot) showDay() {
	d, err := b.api.Dashboard()
	if err != nil {
		b.sendErr(err)
		return
	}
	b.send(formatDay(d, time.Now()), mainMenu())
}

func (b *Bot) showOverview() {
	p, err := b.api.Commitments()
	if err != nil {
		b.sendErr(err)
		return
	}
	b.send(formatOverview(p), mainMenu())
}

// ─────────────── ➕ визард траты ───────────────

func (b *Bot) startWizard() {
	cats, err := b.api.ExpenseCategories()
	if err != nil {
		b.sendErr(err)
		return
	}
	if len(cats) == 0 {
		b.send("Категорий трат нет — сначала заполни справочник (seed).", mainMenu())
		return
	}
	b.s = session{cats: cats, chosen: map[int]bool{}}
	msg, err := b.tg.SendMessage(b.chatID, "➕ Новая трата\nКатегория:", categoriesMarkup(cats))
	if err != nil {
		b.log.Printf("sendMessage: %v", err)
		return
	}
	b.s.wizardMsgID = msg.MessageID
}

func categoriesMarkup(cats []ExpenseCategory) *InlineKeyboardMarkup {
	rows := buttonGrid(len(cats), 2, func(i int) InlineKeyboardButton {
		return InlineKeyboardButton{Text: cats[i].Name, CallbackData: "wcat:" + strconv.Itoa(cats[i].ID)}
	})
	rows = append(rows, []InlineKeyboardButton{{Text: "✖️ Отмена", CallbackData: "wcancel:0"}})
	return &InlineKeyboardMarkup{InlineKeyboard: rows}
}

func (b *Bot) wizardShowCategories() {
	if len(b.s.cats) == 0 {
		return
	}
	_ = b.tg.EditMessage(b.chatID, b.s.wizardMsgID, "➕ Новая трата\nКатегория:", categoriesMarkup(b.s.cats))
}

func (b *Bot) wizardPickCategory(id int) {
	for _, c := range b.s.cats {
		if c.ID != id {
			continue
		}
		b.s.catID, b.s.catName = c.ID, c.Name
		if len(c.Subcategories) == 0 {
			_ = b.tg.EditMessage(b.chatID, b.s.wizardMsgID,
				"У категории «"+c.Name+"» нет подкатегорий — трата пишется на подкатегорию. Выбери другую.",
				categoriesMarkup(b.s.cats))
			return
		}
		rows := buttonGrid(len(c.Subcategories), 2, func(i int) InlineKeyboardButton {
			s := c.Subcategories[i]
			return InlineKeyboardButton{Text: s.Name, CallbackData: "wsub:" + strconv.Itoa(s.ID)}
		})
		rows = append(rows, []InlineKeyboardButton{
			{Text: "← Назад", CallbackData: "wback:0"},
			{Text: "✖️ Отмена", CallbackData: "wcancel:0"},
		})
		_ = b.tg.EditMessage(b.chatID, b.s.wizardMsgID,
			"Категория: "+c.Name+"\nПодкатегория:", &InlineKeyboardMarkup{InlineKeyboard: rows})
		return
	}
}

func (b *Bot) wizardPickSubcategory(id int) {
	for _, c := range b.s.cats {
		if c.ID != b.s.catID {
			continue
		}
		for _, s := range c.Subcategories {
			if s.ID == id {
				b.s.subID, b.s.subName = s.ID, s.Name
				b.s.step = stepWizardAmount
				_ = b.tg.EditMessage(b.chatID, b.s.wizardMsgID,
					fmt.Sprintf("%s / %s\n\nВведи сумму (₽):", b.s.catName, b.s.subName),
					&InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{
						{{Text: "✖️ Отмена", CallbackData: "wcancel:0"}},
					}})
				return
			}
		}
	}
}

// askTags — после суммы: тумблеры тегов; без тегов пишем сразу.
func (b *Bot) askTags() {
	b.s.step = stepIdle
	tags, err := b.api.Tags()
	if err != nil {
		b.sendErr(err)
		return
	}
	if len(tags) == 0 {
		b.wizardSave()
		return
	}
	b.s.tags = tags
	b.renderTags()
}

func (b *Bot) renderTags() {
	rows := buttonGrid(len(b.s.tags), 2, func(i int) InlineKeyboardButton {
		t := b.s.tags[i]
		box := "☐"
		if b.s.chosen[t.ID] {
			box = "☑"
		}
		return InlineKeyboardButton{Text: box + " " + t.Name, CallbackData: "wtag:" + strconv.Itoa(t.ID)}
	})
	rows = append(rows, []InlineKeyboardButton{
		{Text: "💾 Сохранить", CallbackData: "wsave:0"},
		{Text: "✖️ Отмена", CallbackData: "wcancel:0"},
	})
	_ = b.tg.EditMessage(b.chatID, b.s.wizardMsgID,
		fmt.Sprintf("%s / %s — %s\nТеги (по желанию):", b.s.catName, b.s.subName, formatKopecks(b.s.amount)),
		&InlineKeyboardMarkup{InlineKeyboard: rows})
}

func (b *Bot) wizardToggleTag(id int) {
	b.s.chosen[id] = !b.s.chosen[id]
	b.renderTags()
}

func (b *Bot) wizardSave() {
	if b.s.subID == 0 || b.s.amount == 0 {
		return
	}
	today := time.Now().Format(dateLayout)
	expenseID, err := b.api.CreateExpense(b.s.subID, today, b.s.amount, "")
	if err != nil {
		b.sendErr(err)
		return
	}
	for tagID, on := range b.s.chosen {
		if on {
			if err := b.api.AttachTag(expenseID, tagID); err != nil {
				b.log.Printf("attach tag %d: %v", tagID, err)
			}
		}
	}
	text := fmt.Sprintf("✅ Записал: %s / %s — %s", b.s.catName, b.s.subName, formatKopecks(b.s.amount))
	// Остаток дня по категории — из панели A; при превышении лимита сразу ⚠️ (манифест §10).
	if d, err := b.api.Dashboard(); err == nil {
		for _, c := range d.PanelA.Categories {
			if c.Name == b.s.catName {
				if c.DailyAllowanceKopecks <= 0 {
					text += fmt.Sprintf("\n⚠️ %s: дневной лимит исчерпан (потрачено %s из %s)", c.Name, c.Spent, c.Budget)
				} else {
					text += fmt.Sprintf("\n%s: сегодня ещё можно %s", c.Name, c.DailyAllowance)
				}
				break
			}
		}
	}
	msgID := b.s.wizardMsgID
	b.s = session{}
	_ = b.tg.EditMessage(b.chatID, msgID, text, nil)
}

// ─────────────── 📜 журнал ───────────────

func (b *Bot) showJournal() {
	ops, err := b.api.Operations(10)
	if err != nil {
		b.sendErr(err)
		return
	}
	msg, err := b.tg.SendMessage(b.chatID, formatJournal(ops), journalMarkup(ops))
	if err != nil {
		b.log.Printf("sendMessage: %v", err)
		return
	}
	b.s.journalMsgID = msg.MessageID
}

// refreshJournal перерисовывает существующее сообщение журнала после правки/удаления.
func (b *Bot) refreshJournal(messageID int64) {
	ops, err := b.api.Operations(10)
	if err != nil {
		b.sendErr(err)
		return
	}
	_ = b.tg.EditMessage(b.chatID, messageID, formatJournal(ops), journalMarkup(ops))
}

// journalMarkup — по кнопке на каждую ТРАТУ из ленты (другие типы пока read-only).
func journalMarkup(ops []Operation) *InlineKeyboardMarkup {
	var rows [][]InlineKeyboardButton
	for _, o := range ops {
		if o.Kind != "expense" {
			continue
		}
		d, err := time.Parse(dateLayout, o.Date)
		day := o.Date
		if err == nil {
			day = d.Format("02.01")
		}
		rows = append(rows, []InlineKeyboardButton{{
			Text:         fmt.Sprintf("✏️ %s %s %s", day, o.Label, o.Amount),
			CallbackData: "jpick:" + strconv.Itoa(o.ID),
		}})
	}
	if len(rows) == 0 {
		return nil
	}
	return &InlineKeyboardMarkup{InlineKeyboard: rows}
}

func (b *Bot) journalPick(messageID int64, id int) {
	_ = b.tg.EditMarkup(b.chatID, messageID, &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{
		{
			{Text: "✏️ Сумма", CallbackData: "jamt:" + strconv.Itoa(id)},
			{Text: "📅 Дата", CallbackData: "jdate:" + strconv.Itoa(id)},
		},
		{
			{Text: "🗑 Удалить", CallbackData: "jdel:" + strconv.Itoa(id)},
			{Text: "← Назад", CallbackData: "jback:0"},
		},
	}})
}

func (b *Bot) journalConfirmDelete(messageID int64, id int) {
	_ = b.tg.EditMarkup(b.chatID, messageID, &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{
		{
			{Text: "❗ Точно удалить", CallbackData: "jdelok:" + strconv.Itoa(id)},
			{Text: "← Назад", CallbackData: "jback:0"},
		},
	}})
}

// ─────────────── 📸 снапшот со сверкой §11 ───────────────

func (b *Bot) takeSnapshot(kopecks int64) {
	b.s = session{}
	periods, err := b.api.Periods()
	if err != nil {
		b.sendErr(err)
		return
	}
	today := time.Now().Format(dateLayout)
	periodID := 0
	for _, p := range periods {
		if p.StartsOn <= today && today <= p.EndsOn { // ISO-даты сравниваются лексикографически
			periodID = p.ID
			break
		}
	}
	if periodID == 0 {
		b.send("Нет спринта, содержащего сегодняшнюю дату — снапшот некуда записать.", mainMenu())
		return
	}
	recon, err := b.api.CreateSnapshot(periodID, kopecks)
	if err != nil {
		b.sendErr(err)
		return
	}
	switch {
	case !recon.HasAnchor:
		b.send("✅ Снапшот снят. Это первый якорь — сверять пока не с чем.", mainMenu())
	case recon.OK:
		b.send("✅ Снапшот снят. Сверка сошлась: журнал полный.", mainMenu())
	default:
		b.send(fmt.Sprintf("⚠️ Снапшот снят, но сверка разошлась: Δ = %s.\nИщи пропущенную операцию на эту сумму (📜 Журнал).", recon.Diff), mainMenu())
	}
}

// ─────────────── хелперы ───────────────

func (b *Bot) send(text string, markup any) {
	if _, err := b.tg.SendMessage(b.chatID, text, markup); err != nil {
		b.log.Printf("sendMessage: %v", err)
	}
}

func (b *Bot) sendErr(err error) {
	b.log.Printf("ошибка: %v", err)
	b.send("⚠️ "+err.Error(), mainMenu())
}

// buttonGrid раскладывает n кнопок по perRow в ряд.
func buttonGrid(n, perRow int, button func(i int) InlineKeyboardButton) [][]InlineKeyboardButton {
	var rows [][]InlineKeyboardButton
	for i := 0; i < n; i += perRow {
		var row []InlineKeyboardButton
		for j := i; j < min(i+perRow, n); j++ {
			row = append(row, button(j))
		}
		rows = append(rows, row)
	}
	return rows
}
