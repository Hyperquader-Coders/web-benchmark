package main

// text: N. odin-text's text_template measured on one template: an order's mail, a greeting, a
// line for each of its 20 items with a condition on each, and a total, compiled once and
// rendered N times into one buffer, emptied before each render. Each render is checked against
// the first, so a render that differs fails. It prints one line:
//
//	<renders>/s ns <ns a render> bytes <bytes a render>

import "core:fmt"
import "core:os"
import "core:strconv"
import "core:time"

import "odin-text:text_template"

Item :: struct {
	name:  string,
	qty:   int,
	price: f64,
	sent:  bool,
}

Order :: struct {
	customer: string,
	number:   int,
	items:    []Item,
	total:    f64,
}

TEMPLATE :: `Dear $customer,

Your order $number holds ${len($items)} items:
% for item in $items
% if $item.sent
  - $item.qty x $item.name at $item.price, sent
% else
  - $item.qty x $item.name at $item.price, ${if $item.qty > 2; "packed" else "waiting"}
% end if
% end for

Total: $total
`

main :: proc() {
	n := 100_000
	if len(os.args) == 2 {
		n = strconv.parse_int(os.args[1]) or_else 0
	}
	if len(os.args) > 2 || n < 1 {
		fmt.eprintln("usage: text [N]")
		os.exit(2)
	}
	t, err := text_template.compile(TEMPLATE, "order.txt", Order)
	if e, failed := err.?; failed {
		fmt.eprintln(e.error_text)
		os.exit(1)
	}
	defer text_template.destroy(t)
	items: [20]Item
	order := Order {
		customer = "Alice Liddell",
		number   = 4711,
		items    = items[:],
	}
	for &it, i in items {
		it = {fmt.aprintf("item %d", i), i % 5 + 1, f64(i) * 1.25, i % 3 == 0}
		order.total += f64(it.qty) * it.price
	}
	first: [dynamic]u8
	defer delete(first)
	text_template.render(&first, t, &order)
	buf: [dynamic]u8
	defer delete(buf)
	start := time.tick_now()
	for _ in 0 ..< n {
		clear(&buf)
		text_template.render(&buf, t, &order)
	}
	took := time.tick_since(start)
	if string(buf[:]) != string(first[:]) {
		fmt.eprintln("text: a render differs from the first")
		os.exit(1)
	}
	ns := f64(time.duration_nanoseconds(took)) / f64(n)
	fmt.printfln("%.0f/s ns %.0f bytes %d", 1e9 / ns, ns, len(first))
}
