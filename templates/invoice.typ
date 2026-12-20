// Учебный шаблон счёта для прототипа «Кабинет покупателя»
// Компиляция: typst compile --root . --input data=templates/data/invoice-full.json templates/invoice.typ public/materials/invoice-demo-full.pdf

#let data = if "payload" in sys.inputs {
  json(bytes(sys.inputs.at("payload")))
} else {
  json(sys.inputs.at("data"))
}

#set page(
  paper: "a4",
  margin: (top: 16mm, bottom: 18mm, left: 16mm, right: 16mm),
  footer: [
    #line(length: 100%, stroke: 0.5pt + rgb("#CBD5E1"))
    #v(4pt)
    #set text(size: 8pt, fill: rgb("#64748B"))
    #grid(
      columns: (1fr, auto),
      [Учебный документ · Вымышленные реквизиты · Не для реальных платежей],
      context [Стр. #counter(page).display("1 из 1", both: true)],
    )
  ],
)

#set text(
  font: ("Inter", "DejaVu Sans", "Liberation Sans"),
  size: 9pt,
  lang: "ru",
  fill: rgb("#0F172A"),
)


#let format-kopecks(k) = {
  let rubles = calc.quo(k, 100)
  let kop = calc.rem(k, 100)
  let s = str(rubles)
  let rev = s.clusters().rev()
  let grouped = ()
  for (i, ch) in rev.enumerate() {
    if i > 0 and calc.rem(i, 3) == 0 {
      grouped.push("\u{00A0}")
    }
    grouped.push(ch)
  }
  let rub-str = grouped.rev().join()
  let kop-str = if kop < 10 { "0" + str(kop) } else { str(kop) }
  rub-str + "," + kop-str
}

// Предупреждение об учебном документе
#block(
  width: 100%,
  fill: rgb("#FEF3C7"),
  stroke: 0.75pt + rgb("#F59E0B"),
  radius: 4pt,
  inset: (x: 10pt, y: 7pt),
)[
  #set text(size: 8.5pt, weight: "semibold", fill: rgb("#92400E"))
  УЧЕБНЫЙ СЧЁТ · ВЫМЫШЛЕННЫЕ ДАННЫЕ · НЕ ДЛЯ РЕАЛЬНЫХ ПЛАТЕЖЕЙ
]

#v(10pt)

// Заголовок счёта и статус оплаты
#grid(
  columns: (1fr, auto),
  align: (left + horizon, right + horizon),
  [
    #text(size: 16pt, weight: "bold")[Счёт № #data.invoiceNumber]
    #v(2pt)
    #text(size: 9.5pt, fill: rgb("#475569"))[по заявке № #data.orderNumber · #data.invoiceSubtitle]
  ],
  [
    #let is-paid = data.paymentStatus == "paid"
    #box(
      fill: if is-paid { rgb("#DCFCE7") } else { rgb("#DBEAFE") },
      stroke: 0.75pt + if is-paid { rgb("#16A34A") } else { rgb("#2563EB") },
      radius: 4pt,
      inset: (x: 9pt, y: 5pt),
    )[
      #text(
        size: 8.5pt,
        weight: "bold",
        fill: if is-paid { rgb("#166534") } else { rgb("#1E40AF") },
      )[#data.paymentStatusLabel]
    ]
  ],
)

#v(12pt)

// Реквизиты поставщика и плательщика
#grid(
  columns: (1fr, 1fr),
  gutter: 12pt,
  block(
    width: 100%,
    fill: rgb("#F8FAFC"),
    stroke: 0.6pt + rgb("#E2E8F0"),
    radius: 4pt,
    inset: 9pt,
  )[
    #text(size: 7.5pt, weight: "bold", fill: rgb("#64748B"))[ПОСТАВЩИК]
    #v(3pt)
    #text(size: 9.5pt, weight: "semibold")[ООО Учебный поставщик]
    #v(2pt)
    #text(size: 8.5pt, fill: rgb("#475569"))[
      Вымышленная торговая компания       Банковские реквизиты не указаны (документ учебный)
    ]
  ],
  block(
    width: 100%,
    fill: rgb("#F8FAFC"),
    stroke: 0.6pt + rgb("#E2E8F0"),
    radius: 4pt,
    inset: 9pt,
  )[
    #text(size: 7.5pt, weight: "bold", fill: rgb("#64748B"))[ПЛАТЕЛЬЩИК]
    #v(3pt)
    #text(size: 9.5pt, weight: "semibold")[#data.payer.name]
    #v(2pt)
    #text(size: 8.5pt, fill: rgb("#475569"))[
      ИНН #data.payer.inn / КПП #data.payer.kpp       #data.payer.address · #data.payer.email
    ]
  ],
)

#v(12pt)

// Таблица позиций
#table(
  columns: (22pt, 1fr, 44pt, 62pt, 68pt, 78pt),
  align: (center, left, right, right, right, left),
  inset: (x: 5pt, y: 5.5pt),
  stroke: (x: none, y: 0.5pt + rgb("#E2E8F0")),
  fill: (_, row) => if row == 0 { rgb("#F1F5F9") } else if calc.rem(row, 2) == 0 { rgb("#F8FAFC") } else { white },
  table.header(
    [*№*],
    [*Товар поставщика*],
    [*Кол-во*],
    [*Цена, ₽*],
    [*Сумма, ₽*],
    [*Срок отгрузки*],
  ),
  ..data.items.map(item => (
    [#item.id],
    [
      #item.supplierName
      #text(size: 7.5pt, fill: rgb("#64748B"))[ (#item.supplierSku)]
    ],
    [#item.quantity #item.unit],
    [#format-kopecks(item.unitPriceKopecks)],
    [*#format-kopecks(item.lineTotalKopecks)*],
    [#text(size: 8pt, fill: rgb("#475569"))[#item.shippingEta]],
  )).flatten()
)

#v(12pt)

// Итоговый блок
#align(right)[
  #block(
    width: 260pt,
    fill: rgb("#F8FAFC"),
    stroke: 0.75pt + rgb("#CBD5E1"),
    radius: 4pt,
    inset: 10pt,
  )[
    #grid(
      columns: (1fr, auto),
      column-gutter: 10pt,
      row-gutter: 5pt,
      align: (left, right),
      [#text(size: 8.5pt, fill: rgb("#475569"))[Позиций в счёте:]],
      [#text(size: 8.5pt, weight: "semibold")[#data.items.len() из #data.totalCount]],
      [#text(size: 10pt, weight: "bold")[Итого к оплате: ]],
      [#text(size: 11pt, weight: "bold", fill: rgb("#0F172A"))[#format-kopecks(data.totalKopecks) ₽]],
    )
  ]
]

#v(10pt)

#set text(size: 8.5pt, fill: rgb("#475569"))
#data.summaryNote
#v(4pt)
Учебная сумма; отдельное начисление НДС не предусмотрено. Документ сгенерирован автоматически через Typst из JSON-данных заявки.
