package main

import "sort"

const topLines = 3

type OrderLine struct {
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"gte=0"`
	Qty   int     `json:"qty" binding:"required,gt=0"`
}

type OrderRequest struct {
	Customer string      `json:"customer" binding:"required"`
	Lines    []OrderLine `json:"lines" binding:"required,min=1,dive"`
}

type LineSum struct {
	Name  string  `json:"name"`
	Total float64 `json:"total"`
}

type OrderSummary struct {
	Customer    string    `json:"customer"`
	Total       float64   `json:"total"`
	ItemCount   int       `json:"item_count"`
	AverageLine float64   `json:"average_line"`
	Top         []LineSum `json:"top"`
}

// summarize считает сумму заказа, число единиц, среднюю сумму позиции и три самые дорогие позиции.
func summarize(req OrderRequest) OrderSummary {
	sums := make([]LineSum, len(req.Lines))
	var total float64
	var units int
	for i, line := range req.Lines {
		sums[i] = LineSum{Name: line.Name, Total: line.Price * float64(line.Qty)}
		total += sums[i].Total
		units += line.Qty
	}
	sort.SliceStable(sums, func(a, b int) bool { return sums[a].Total > sums[b].Total })
	if len(sums) > topLines {
		sums = sums[:topLines]
	}
	return OrderSummary{
		Customer:    req.Customer,
		Total:       total,
		ItemCount:   units,
		AverageLine: total / float64(len(req.Lines)),
		Top:         sums,
	}
}
