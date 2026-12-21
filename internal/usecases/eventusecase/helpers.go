package eventusecase

import "fmt"

func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("eventusecase.%s: %w", op, err)
}
