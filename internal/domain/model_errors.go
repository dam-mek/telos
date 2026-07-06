package domain

import "errors"

var (
	// ErrNoSnapshot — нет ни одного снапшота не позже запрошенной даты.
	// Баланс b(t) без якорного снапшота не определён (set_notation §4.5).
	ErrNoSnapshot = errors.New("domain: no snapshot on or before the requested date")

	// ErrInvalidCarry — недопустимое значение политики переноса категории.
	ErrInvalidCarry = errors.New("domain: carry must be 'reset' or 'rollover'")

	// ErrNonPositiveAmount — сумма операции должна быть строго положительной (манифест §2.3).
	ErrNonPositiveAmount = errors.New("domain: amount must be positive")

	// ErrInvalidReference — ссылка на родителя (подкатегория, цель, …) не задана.
	ErrInvalidReference = errors.New("domain: reference id must exist")

	// ErrMissingDate — у операции/конфига не указана дата.
	ErrMissingDate = errors.New("domain: date is required")

	// ErrEmptyName — пустое имя у именованной сущности.
	ErrEmptyName = errors.New("domain: name is required")

	// ErrNonPositiveTarget — целевая сумма цели должна быть положительной.
	ErrNonPositiveTarget = errors.New("domain: goal target must be positive")

	// ErrOverfundGoal — взнос превысил бы цель: s_g > S_g (инвариант §11).
	ErrOverfundGoal = errors.New("domain: contribution would exceed goal target")

	// ErrNegativeAccumulation — накопленное по цели отрицательно: s_g < 0 (инвариант §11).
	ErrNegativeAccumulation = errors.New("domain: goal accumulation cannot be negative")

	// ErrEmptyCounterparty — не указан контрагент: должник у займа или кредитор у взятого долга (§2.8).
	ErrEmptyCounterparty = errors.New("domain: counterparty (debtor/creditor) is required")

	// ErrEmptyPeriod — у подписки не задан период списания (ISO-8601, напр. P1M).
	ErrEmptyPeriod = errors.New("domain: subscription period is required")

	// ErrInvalidPeriod — период подписки не разбирается как ISO-8601 (P1M, P1Y, P14D, …).
	ErrInvalidPeriod = errors.New("domain: subscription period must be ISO-8601 (e.g. P1M)")

	// ErrNoPeriod — ни один спринт не содержит запрошенную дату; дашборд без периода не определён (§4.8).
	ErrNoPeriod = errors.New("domain: no period contains the requested date")

	// ErrNotFound — запись с указанным id не существует (правка/удаление из журнала).
	ErrNotFound = errors.New("domain: record not found")
)
