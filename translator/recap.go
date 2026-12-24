package translator

var RecapTranslations = translations{
	"ru": {
		"recap album caption": {oneOf: []oneOf{
			{message: SimpleMessage("Отправили ваши итоги за %year год в страховую. Там долго молчали, потом спросили, не пробовали ли вы настольные игры. Пришлось сказать, что это она и есть.")},
			{message: SimpleMessage("Оставили отзыв о револьвере: «Брали на компанию, весь %year год не скучали». Магазин поблагодарил и попросил уточнить, сколько вас осталось.")},
			{message: SimpleMessage("Отзыв о револьвере. Пользовались всей компанией весь %year год.\nДостоинства: стреляет.\nНедостатки: не всегда в соседа.")},
			{message: SimpleMessage("Банк изучил ваши итоги за %year год и отказал в ипотеке всему чату.")},
			{message: SimpleMessage("Отнесли итоги %year года нотариусу. Он снял очки и спросил, все ли участвовали добровольно. Сказали, что была очередь.")},
			{message: SimpleMessage("По итогам %year года приходил участковый. Посмотрел картинки, взял объяснительную, прочитал её дважды. Спросил, когда следующая игра.")},
		}},
		"recap consolation caption": {oneOf: []oneOf{
			{message: SimpleMessage("Отдам револьвер в добрые руки. Весь %year год пролежал в углу.")},
			{message: SimpleMessage("В %year году смертность в чате упала почти до нуля.")},
		}},
		"recap consolation title 1": {message: SimpleMessage("Наган")},
		"recap consolation title 2": {message: SimpleMessage("пылится")},
		"recap consolation games": {message: PluralMessage{
			one:  "Всего %count игра за %year год,",
			few:  "Всего %count игры за %year год,",
			many: "Всего %count игр за %year год,",
		}},
		"recap consolation wish": {message: SimpleMessage("барабан затянуло паутиной.")},

		"recap cover":  {message: SimpleMessage("Стрелковый клуб")},
		"recap kicker": {message: SimpleMessage("Итоги %year")},
		"recap calendar": {oneOf: []oneOf{
			{message: SimpleMessage("Сезон охоты")},
			{message: SimpleMessage("Хроника пальбы")},
			{message: SimpleMessage("Журнал стрельб")},
		}},
		"recap most shot": {oneOf: []oneOf{
			{message: SimpleMessage("Мишень года")},
			{message: SimpleMessage("Решето года")},
			{message: SimpleMessage("Пулеуловитель")},
		}},
		"recap luckiest": {oneOf: []oneOf{
			{message: SimpleMessage("Везунчик года")},
			{message: SimpleMessage("Джентльмен удачи")},
			{message: SimpleMessage("Любимчик удачи")},
		}},
		"recap longest alive": {oneOf: []oneOf{
			{message: SimpleMessage("Бессмертный")},
			{message: SimpleMessage("Хрен попадёшь")},
		}},
		"recap most active": {oneOf: []oneOf{
			{message: SimpleMessage("Завсегдатай")},
			{message: SimpleMessage("Всегда в деле")},
		}},
		"recap top owner": {oneOf: []oneOf{
			{message: SimpleMessage("Вербовщик")},
			{message: SimpleMessage("Подстрекатель")},
			{message: SimpleMessage("Крупье года")},
		}},
		"recap shot owner": {oneOf: []oneOf{
			{message: SimpleMessage("Сам себе палач")},
			{message: SimpleMessage("Сам себе мишень")},
		}},
		"recap duelist": {oneOf: []oneOf{
			{message: SimpleMessage("Дуэлянт года")},
			{message: SimpleMessage("Человек чести")},
		}},
		"recap rivalry": {oneOf: []oneOf{
			{message: SimpleMessage("Старые счёты")},
			{message: SimpleMessage("Кровная месть")},
		}},
		"recap decliner": {oneOf: []oneOf{
			{message: SimpleMessage("Пацифист года")},
			{message: SimpleMessage("Мастер отказов")},
		}},
		"recap declines":  {message: PluralMessage{one: "%count отказ", few: "%count отказа", many: "%count отказов"}},
		"recap no deaths": {message: SimpleMessage("Ни одной смерти")},
		"recap nameless player": {oneOf: []oneOf{
			{message: SimpleMessage("Человек без имени")},
			{message: SimpleMessage("Неизвестный")},
			{message: SimpleMessage("Аноним")},
		}},
		"recap of total": {oneOf: []oneOf{
			{message: SimpleMessage("из %total")},
			{message: SimpleMessage("из %total, и всё мало")},
			{message: SimpleMessage("из %total, санитары уже здороваются")},
		}},

		"recap total games":           {message: PluralMessage{one: "выстрел", few: "выстрела", many: "выстрелов"}},
		"recap total games note":      {message: SimpleMessage("за год")},
		"recap total players":         {message: PluralMessage{one: "доброволец", few: "добровольца", many: "добровольцев"}},
		"recap total players note":    {message: PluralMessage{one: "сел за стол", few: "сели за стол", many: "сели за стол"}},
		"recap total day streak":      {message: PluralMessage{one: "день подряд", few: "дня подряд", many: "дней подряд"}},
		"recap total day streak note": {message: SimpleMessage("без выходных")},

		"recap games label":  {message: PluralMessage{one: "игра", few: "игры", many: "игр"}},
		"recap deaths label": {message: PluralMessage{one: "смерть", few: "смерти", many: "смертей"}},
		"recap times label":  {message: PluralMessage{one: "раз", few: "раза", many: "раз"}},

		"recap games": {message: PluralMessage{one: "%count игра", few: "%count игры", many: "%count игр"}},
		"recap most shot per games": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "за %count игру",
				few:  "за %count игры",
				many: "за %count игр",
			}},
			{message: PluralMessage{
				one:  "за %count игру. Кто заряжал?",
				few:  "за %count игры. Кто заряжал?",
				many: "за %count игр. Кто заряжал?",
			}},
		}},
		"recap luckiest per games": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "за %count игру",
				few:  "за %count игры",
				many: "за %count игр",
			}},
			{message: PluralMessage{
				one:  "за %count игру. Пуля дура",
				few:  "за %count игры. Пуля дура",
				many: "за %count игр. Пуля дура",
			}},
		}},
		"recap deaths": {message: PluralMessage{one: "%count смерть", few: "%count смерти", many: "%count смертей"}},
		"recap games alive": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "%count игра подряд без единой смерти",
				few:  "%count игры подряд без единой смерти",
				many: "%count игр подряд без единой смерти",
			}},
			{message: PluralMessage{
				one:  "%count игра подряд, и ни царапины",
				few:  "%count игры подряд, и ни царапины",
				many: "%count игр подряд, и ни царапины",
			}},
		}},
		"recap owned games": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "%count созданная игра",
				few:  "%count созданные игры",
				many: "%count созданных игр",
			}},
			{message: PluralMessage{
				one:  "%count созданная игра, и та на совести",
				few:  "%count созданные игры, и все на совести",
				many: "%count созданных игр, и все на совести",
			}},
		}},
		"recap owned shots": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "%count смерть в своей же игре",
				few:  "%count смерти в своих же играх",
				many: "%count смертей в своих же играх",
			}},
			{message: PluralMessage{
				one:  "%count смерть на собственной вечеринке",
				few:  "%count смерти на собственной вечеринке",
				many: "%count смертей на собственной вечеринке",
			}},
		}},
		"recap duel wins": {message: PluralMessage{one: "%count победа", few: "%count победы", many: "%count побед"}},
		"recap per duels": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "в %count дуэли",
				few:  "в %count дуэлях",
				many: "в %count дуэлях",
			}},
			{message: PluralMessage{
				one:  "в %count дуэли без извинений",
				few:  "в %count дуэлях без извинений",
				many: "в %count дуэлях без извинений",
			}},
		}},

		"recap busiest month": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "%count игра, самый жаркий месяц года",
				few:  "%count игры, самый жаркий месяц года",
				many: "%count игр, самый жаркий месяц года",
			}},
			{message: PluralMessage{
				one:  "%count игра, наган не успевал остыть",
				few:  "%count игры, наган не успевал остыть",
				many: "%count игр, наган не успевал остыть",
			}},
			{message: PluralMessage{
				one:  "%count игра за месяц, рекорд года",
				few:  "%count игры за месяц, рекорд года",
				many: "%count игр за месяц, рекорд года",
			}},
			{message: PluralMessage{
				one:  "%count игра за месяц, папки закончились",
				few:  "%count игры за месяц, папки закончились",
				many: "%count игр за месяц, папки закончились",
			}},
			{message: PluralMessage{
				one:  "%count игра за месяц, архив не резиновый",
				few:  "%count игры за месяц, архив не резиновый",
				many: "%count игр за месяц, архив не резиновый",
			}},
		}},
		"recap bloodiest weekday": {oneOf: []oneOf{
			{message: PluralMessage{
				one:  "%count смерть, самый кровавый день недели",
				few:  "%count смерти, самый кровавый день недели",
				many: "%count смертей, самый кровавый день недели",
			}},
			{message: PluralMessage{
				one:  "%count смерть, в этот день лучше не заходить",
				few:  "%count смерти, в этот день лучше не заходить",
				many: "%count смертей, в этот день лучше не заходить",
			}},
		}},

		"recap short weekday 0": {message: SimpleMessage("вс")},
		"recap short weekday 1": {message: SimpleMessage("пн")},
		"recap short weekday 2": {message: SimpleMessage("вт")},
		"recap short weekday 3": {message: SimpleMessage("ср")},
		"recap short weekday 4": {message: SimpleMessage("чт")},
		"recap short weekday 5": {message: SimpleMessage("пт")},
		"recap short weekday 6": {message: SimpleMessage("сб")},

		"recap weekday 0": {message: SimpleMessage("Воскресенье")},
		"recap weekday 1": {message: SimpleMessage("Понедельник")},
		"recap weekday 2": {message: SimpleMessage("Вторник")},
		"recap weekday 3": {message: SimpleMessage("Среда")},
		"recap weekday 4": {message: SimpleMessage("Четверг")},
		"recap weekday 5": {message: SimpleMessage("Пятница")},
		"recap weekday 6": {message: SimpleMessage("Суббота")},

		"recap month 1":  {message: SimpleMessage("Январь")},
		"recap month 2":  {message: SimpleMessage("Февраль")},
		"recap month 3":  {message: SimpleMessage("Март")},
		"recap month 4":  {message: SimpleMessage("Апрель")},
		"recap month 5":  {message: SimpleMessage("Май")},
		"recap month 6":  {message: SimpleMessage("Июнь")},
		"recap month 7":  {message: SimpleMessage("Июль")},
		"recap month 8":  {message: SimpleMessage("Август")},
		"recap month 9":  {message: SimpleMessage("Сентябрь")},
		"recap month 10": {message: SimpleMessage("Октябрь")},
		"recap month 11": {message: SimpleMessage("Ноябрь")},
		"recap month 12": {message: SimpleMessage("Декабрь")},

		"recap short month 1":  {message: SimpleMessage("янв")},
		"recap short month 2":  {message: SimpleMessage("фев")},
		"recap short month 3":  {message: SimpleMessage("мар")},
		"recap short month 4":  {message: SimpleMessage("апр")},
		"recap short month 5":  {message: SimpleMessage("май")},
		"recap short month 6":  {message: SimpleMessage("июн")},
		"recap short month 7":  {message: SimpleMessage("июл")},
		"recap short month 8":  {message: SimpleMessage("авг")},
		"recap short month 9":  {message: SimpleMessage("сен")},
		"recap short month 10": {message: SimpleMessage("окт")},
		"recap short month 11": {message: SimpleMessage("ноя")},
		"recap short month 12": {message: SimpleMessage("дек")},
	},
}
