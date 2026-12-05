package usecases

import (
	"context"
	"fmt"

	"github.com/fjnkt98/tasks/internal/domain"
)

func saveEvents(ctx context.Context, db DBTX, activities ActivityRepository, events []domain.Activity) error {
	for _, event := range events {
		if err := activities.Save(ctx, db, event); err != nil {
			return fmt.Errorf("%w: save activity: %w", ErrInternal, err)
		}
	}
	return nil
}
