package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errEditorialReceiptRow = errors.New("invalid editorial creation receipt identities")

func decodeEditorialCreationIDs(entity, shared, localized pgtype.UUID) ([3]identifier.ID, error) {
	var decoded [3]identifier.ID

	for index, value := range [3]pgtype.UUID{entity, shared, localized} {
		id, err := identifier.FromBytes(value.Bytes)
		if err != nil || !value.Valid || !id.IsV7() {
			return [3]identifier.ID{}, errEditorialReceiptRow
		}

		decoded[index] = id
	}

	return decoded, nil
}
