package eventhandler

import "my_tree_research/internal/domain"

func (r *EventRequest) toDomain() *domain.LifeEvent {
	return &domain.LifeEvent{
		Year:        r.Year,
		Description: r.Description,
		OrderNumber: r.OrderNumber,
	}
}
