package api

import (
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
)

type localTagMutations struct {
	creation *application.TagCreationService
	writes   *application.TagWriteService
}

func composeTagMutations(
	creationStore application.TagCreationStore, writeStore application.TagWriteStore,
) (localTagMutations, error) {
	creation, err := application.NewTagCreationService(creationStore)
	if err != nil {
		return localTagMutations{}, fmt.Errorf("compose tag creation: %w", err)
	}

	writes, err := application.NewTagWriteService(writeStore)
	if err != nil {
		return localTagMutations{}, fmt.Errorf("compose tag writes: %w", err)
	}

	return localTagMutations{creation: creation, writes: writes}, nil
}
