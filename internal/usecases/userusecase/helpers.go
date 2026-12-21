package userusecase

import "fmt"

func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("userusecase.%s: %w", op, err)
}
