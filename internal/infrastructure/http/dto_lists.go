package http

import (
	"telos/internal/domain"
)

// Presentation-DTO списков (read-path справочников и журнала).

type subcategoryResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type expenseCategoryResponse struct {
	ID            int                   `json:"id"`
	Name          string                `json:"name"`
	Necessity     int                   `json:"necessity"`
	Carry         string                `json:"carry"`
	Description   string                `json:"description,omitempty"`
	Subcategories []subcategoryResponse `json:"subcategories"`
}

func toExpenseCategoriesResponse(cats []domain.ExpenseCategory) []expenseCategoryResponse {
	out := make([]expenseCategoryResponse, 0, len(cats))
	for _, c := range cats {
		subs := make([]subcategoryResponse, 0, len(c.Subcategories))
		for _, s := range c.Subcategories {
			subs = append(subs, subcategoryResponse{ID: s.ID, Name: s.Name, Description: s.Description})
		}
		out = append(out, expenseCategoryResponse{
			ID:            c.ID,
			Name:          c.Name,
			Necessity:     c.Necessity,
			Carry:         string(c.Carry),
			Description:   c.Description,
			Subcategories: subs,
		})
	}
	return out
}

type tagResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

func toTagsResponse(tags []domain.Tag) []tagResponse {
	out := make([]tagResponse, 0, len(tags))
	for _, t := range tags {
		out = append(out, tagResponse{ID: t.ID, Name: t.Name, Description: t.Description})
	}
	return out
}

type operationResponse struct {
	Kind          string `json:"kind"`
	ID            int    `json:"id"`
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Amount        string `json:"amount"`
	Direction     string `json:"direction"`
	Label         string `json:"label"`
}

func toOperationsResponse(ops []domain.Operation) []operationResponse {
	out := make([]operationResponse, 0, len(ops))
	for _, o := range ops {
		out = append(out, operationResponse{
			Kind:          string(o.Kind),
			ID:            o.ID,
			Date:          o.Date.Format(dateLayout),
			AmountKopecks: int64(o.Amount),
			Amount:        o.Amount.String(),
			Direction:     string(o.Direction),
			Label:         o.Label,
		})
	}
	return out
}
