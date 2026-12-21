package positionusecase

import "fmt"

func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("positionusecase.%s: %w", op, err)
}
