# Маппинг: теоретико-множественная нотация ↔ схема БД

Единый источник соответствия между символами в уравнениях и таблицами/колонками `db_schema.dbml`.

Правило: любая новая формула использует символы и проекции только отсюда.
Если нужной нет — сначала добавляем сюда, потом используем формулу.

---

## 1. Множества (таблица → символ)

Группировка соответствует `TableGroup` в схеме.

### Account

| Символ | Множество | Таблица |
|---|---|---|
| $\mathcal{A}$ | счета | `accounts` |
| $\mathcal{N}$ | снапшоты балансов | `account_snapshots` |
| $\mathcal{P}$ | периоды (спринты) | `periods` |

### Categories

| Символ | Множество | Таблица |
|---|---|---|
| $\mathcal{C}$ | категории расходов | `expense_categories` |
| $\mathcal{S}$ | подкатегории расходов | `expense_subcategories` |
| $\hat{\mathcal{C}}$ | категории доходов | `income_categories` |
| $\hat{\mathcal{S}}_p$ | подкатегории постоянных доходов | `permanent_income_subcategories` |
| $\hat{\mathcal{S}}_v$ | подкатегории переменных доходов | `variable_income_subcategories` |

Производное объединение (не таблица): $\hat{\mathcal{S}} = \hat{\mathcal{S}}_p \sqcup \hat{\mathcal{S}}_v$.

### Tags

| Символ | Множество | Таблица |
|---|---|---|
| $\mathcal{T}$ | теги | `tags` |
| $\mathcal{E}{\times}\mathcal{T}$ | связь трата–тег | `expense_tags` |

### Configs

| Символ | Множество | Таблица | Роль в потоках |
|---|---|---|---|
| $\mathcal{U}$ | подписки | `subscriptions` | конфиг |
| $\mathcal{G}$ | цели | `goals` | конфиг |
| $\mathcal{L}$ | выданные займы (я дал в долг) | `loans` | каждый $\ell$ = отток |
| $\mathcal{D}$ | взятые долги (я взял в долг) | `borrowed_money` | каждый $d$ = приток |

### Operations

| Символ | Множество | Таблица | Вид потока |
|---|---|---|---|
| $\mathcal{E}$ | траты | `expenses` | отток |
| $\mathcal{I}_p$ | постоянные доходы | `permanent_incomes` | приток |
| $\mathcal{I}_v$ | переменные доходы | `variable_incomes` | приток |
| $\mathcal{B}$ | списания по подпискам | `subscription_payments` | отток |
| $\mathcal{K}$ | взносы в цели | `goal_contributions` | отток |
| $\mathcal{R}$ | возвраты от дебиторов | `loan_repayments` | приток |
| $\mathcal{W}$ | выплаты по взятым долгам | `debt_repayments` | отток |

Производное объединение (не таблица): $\mathcal{I} = \mathcal{I}_p \sqcup \mathcal{I}_v$.

---

## 2. Проекции (атрибут → колонка / FK)

**Общие для всех операционных записей** $\mathcal{E},\,\mathcal{I}_p,\,\mathcal{I}_v,\,\mathcal{B},\,\mathcal{K},\,\mathcal{R},\,\mathcal{W}$:
$$\text{amount}(\cdot)\in\mathbb{R}_{>0}\ [\text{₽}]\ (\texttt{amount}),\qquad \text{date}(\cdot)\ [\text{дата}]\ (\texttt{date})$$

**Расходная иерархия:**

| Проекция | Тип / кодомен | Источник в схеме |
|---|---|---|
| $\text{subcat}: \mathcal{E}\to\mathcal{S}$ | подкатегория траты | `expenses.expense_subcategory_id` |
| $\text{cat}: \mathcal{S}\to\mathcal{C}$ | подкатегория → категория | `expense_subcategories.expense_category_id` |
| $\text{necessity}: \mathcal{C}\to\mathbb{Z}$ | код необходимости | `expense_categories.necessity` |

**Доходная иерархия** (разделена по виду дохода):

| Проекция | Тип / кодомен | Источник в схеме |
|---|---|---|
| $\widehat{\text{subcat}}_p: \mathcal{I}_p\to\hat{\mathcal{S}}_p$ | подкатегория постоянного дохода | `permanent_incomes.income_subcategory_id` |
| $\widehat{\text{subcat}}_v: \mathcal{I}_v\to\hat{\mathcal{S}}_v$ | подкатегория переменного дохода | `variable_incomes.income_subcategory_id` |
| $\widehat{\text{cat}}_p: \hat{\mathcal{S}}_p\to\hat{\mathcal{C}}$ | подкатегория → категория (пост.) | `permanent_income_subcategories.income_category_id` |
| $\widehat{\text{cat}}_v: \hat{\mathcal{S}}_v\to\hat{\mathcal{C}}$ | подкатегория → категория (перем.) | `variable_income_subcategories.income_category_id` |
| $\text{exp\_on}: \hat{\mathcal{S}}_p\to\text{дата}$ | ожидаемая дата поступления | `permanent_income_subcategories.expected_on` |
| $\text{exp\_amt}: \hat{\mathcal{S}}_p\to\mathbb{R}_{>0}\ [\text{₽}]$ | ожидаемая сумма | `permanent_income_subcategories.expected_amount` |

**Связи операций с конфигами:**

| Проекция | Тип / кодомен | Источник в схеме |
|---|---|---|
| $\text{sub}: \mathcal{B}\to\mathcal{U}$ | списание → подписка | `subscription_payments.subscription_id` |
| $\text{goal}: \mathcal{K}\to\mathcal{G}$ | взнос → цель | `goal_contributions.goal_id` |
| $\text{loan}: \mathcal{R}\to\mathcal{L}$ | возврат дебитора → заём | `loan_repayments.loan_id` |
| $\text{borrow}: \mathcal{W}\to\mathcal{D}$ | выплата → взятый долг | `debt_repayments.borrowed_money_id` |

**Снапшоты и периоды:**

| Проекция | Тип / кодомен | Источник в схеме |
|---|---|---|
| $\text{snap\_bal}: \mathcal{N}\to\mathbb{R}\ [\text{₽}]$ | баланс снапшота | `account_snapshots.balance` |
| $\text{snap\_acc}: \mathcal{N}\to\mathcal{A}$ | снапшот → счёт | `account_snapshots.account_id` |
| $\text{snap\_per}: \mathcal{N}\to\mathcal{P}$ | снапшот → период | `account_snapshots.period_id` |
| $[\text{starts},\text{ends}]: \mathcal{P}\to\text{дата}^2$ | границы периода | `periods.starts_on / ends_on` |

**Производные проекции (композиции — не отдельные колонки):**

$$\text{cat}(e) := \text{cat}(\text{subcat}(e)),\qquad \text{necessity}(e) := \text{necessity}(\text{cat}(e)),\quad e\in\mathcal{E}$$

Для $i\in\mathcal{I}$ — категория через соответствующую ветвь:
$$\widehat{\text{cat}}(i) := \begin{cases} \widehat{\text{cat}}_p(\widehat{\text{subcat}}_p(i)) & i\in\mathcal{I}_p \\ \widehat{\text{cat}}_v(\widehat{\text{subcat}}_v(i)) & i\in\mathcal{I}_v \end{cases}$$

$$\text{tags}(e) := \{\,t\in\mathcal{T} : (e,t)\in \mathcal{E}{\times}\mathcal{T}\,\}\subseteq\mathcal{T}$$

$$\text{period}(o) := \text{единственный } p\in\mathcal{P}:\ \text{starts}(p)\le \text{date}(o)\le \text{ends}(p)$$

---

## 3. Производные величины (формулы)

**Накоплено по цели** $g\in\mathcal{G}$:
$$s_g \;=\; \sum_{k\in\mathcal{K}:\ \text{goal}(k)=g} \text{amount}(k)$$

**Остаток долга дебитора** (сколько мне ещё должны) $\ell\in\mathcal{L}$:
$$\text{out}(\ell) \;=\; \text{amount}(\ell) \;-\!\!\sum_{r\in\mathcal{R}:\ \text{loan}(r)=\ell}\!\! \text{amount}(r)$$

**Остаток моего долга** (сколько я ещё должен) $d\in\mathcal{D}$:
$$\text{owed}(d) \;=\; \text{amount}(d) \;-\!\!\sum_{w\in\mathcal{W}:\ \text{borrow}(w)=d}\!\! \text{amount}(w)$$

**Оттоки и притоки** (соответствует `VIEW all_outflows / all_inflows` в схеме):
$$\mathcal{O} \;=\; \mathcal{E}\sqcup\mathcal{B}\sqcup\mathcal{K}\sqcup\mathcal{L}\sqcup\mathcal{W}\qquad(\text{outflows})$$
$$\mathcal{F} \;=\; \mathcal{I}_p\sqcup\mathcal{I}_v\sqcup\mathcal{R}\sqcup\mathcal{D}\qquad(\text{inflows})$$

**Баланс на дату** $t$ (при $|\mathcal{A}|=1$ параметр $a$ опускается — см. §4.4):

$$n^*(t) \;=\; \operatorname*{arg\,max}_{n\in\mathcal{N}:\ \text{ends}(\text{snap\_per}(n))\le t}\ \text{ends}(\text{snap\_per}(n)),\qquad t^*(t) \;=\; \text{ends}(\text{snap\_per}(n^*(t)))$$

$$b(t) \;=\; \text{snap\_bal}(n^*(t)) \;+\!\!\sum_{\substack{x\in\mathcal{F}\\ t^*<\text{date}(x)\le t}}\!\!\text{amount}(x) \;-\!\!\sum_{\substack{o\in\mathcal{O}\\ t^*<\text{date}(o)\le t}}\!\!\text{amount}(o)$$

Если $\mathcal{N}=\emptyset$ — ошибка (см. §4.5).

**Факт трат по категории** $c\in\mathcal{C}$ за период $P\in\mathcal{P}$:
$$x_{c,P} \;=\!\!\sum_{\substack{e\in\mathcal{E}\\ \text{cat}(e)=c,\ \text{period}(e)=P}}\!\! \text{amount}(e)$$

**Срез по необходимости** $\nu\in\mathbb{Z}$ за период $P$:
$$X_{\nu,P} \;=\!\!\sum_{\substack{e\in\mathcal{E}\\ \text{necessity}(e)=\nu,\ \text{period}(e)=P}}\!\! \text{amount}(e)$$

**Стоимость по тегу** $\tau\in\mathcal{T}$ (сквозной разрез):
$$X_\tau \;=\!\!\sum_{e\in\mathcal{E}:\ \tau\in\text{tags}(e)}\!\! \text{amount}(e)$$

---

## 4. Соглашения против расхождений

1. **Категория — только через подкатегорию.** Для расходов: $\text{cat}=\text{cat}\circ\text{subcat}$. Для доходов: $\widehat{\text{cat}}$ — через $\widehat{\text{cat}}_p\circ\widehat{\text{subcat}}_p$ или $\widehat{\text{cat}}_v\circ\widehat{\text{subcat}}_v$ в зависимости от вида. Прямой проекции $\mathcal{E}\to\mathcal{C}$ и $\mathcal{I}\to\hat{\mathcal{C}}$ не вводить.

2. **$s_g$, $\text{out}(\ell)$, $\text{owed}(d)$ не материализуются** — только формулы §3. Хранимых колонок для них нет.

3. **Деньги — суммы в ₽** (`decimal(12,2)`), не скорости. Величины «на период» остаются ₽; единственные скорости ($[\text{₽/день}]$): $\alpha_c^{\text{ост}}$ и $\bar w$. Множитель $\eta=H/L$ безразмерен.

4. **Один счёт:** $|\mathcal{A}|=1$ сейчас. Ни у одной операционной таблицы нет `account_id` — все операции принадлежат единственному счёту неявно. Формула записывается $b(t)$, фильтр `acc` тривиален.

5. **Снапшот обязателен.** Если $\mathcal{N}=\emptyset$ — вычислить $b(t)$ нельзя, ошибка. Снапшот — одна запись на пару $(a,p)$: $|\{n\in\mathcal{N}:\text{snap\_acc}(n)=a,\,\text{snap\_per}(n)=p\}|\le 1$. Баланс снапшота поглощает операции периода $p$; условие $\text{date}(o)>t^*$ их отсекает.

6. **`necessity`** — целочисленный код $\in\mathbb{Z}$ (чем больше, тем необходимее).

7. **Вид дохода (постоянный / переменный) — структурный, не колонка.** Кодируется принадлежностью к $\mathcal{I}_p\,/\,\hat{\mathcal{S}}_p$ или $\mathcal{I}_v\,/\,\hat{\mathcal{S}}_v$.

8. **Период операции** — вычисляется по дате через $\text{starts}(p)\le\text{date}(o)\le\text{ends}(p)$ (функция $\text{period}$). FK-ссылки на `periods` в операционных таблицах нет.
