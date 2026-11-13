package postgres

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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

func assignEditorialCreationIDs(targets ...*pgtype.UUID) error {
	now := time.Now()

	for _, target := range targets {
		generated, err := identifier.NewV7(now)
		if err != nil {
			return fmt.Errorf("generate editorial identity: %w", err)
		}

		*target = authorSQLUUID(generated)
	}

	return nil
}

func readEditorialCreationReceipt(
	queryError error, hash []byte, entity, shared, localized pgtype.UUID,
) ([3]identifier.ID, [32]byte, bool, error) {
	var (
		absent [3]identifier.ID
		empty  [32]byte
	)

	if errors.Is(queryError, pgx.ErrNoRows) {
		return absent, empty, false, nil
	}

	if queryError != nil {
		return absent, empty, false, fmt.Errorf("read creation receipt: %w", connectionError{cause: queryError})
	}

	if len(hash) != sha256.Size {
		return absent, empty, false, errEditorialReceiptRow
	}

	ids, err := decodeEditorialCreationIDs(entity, shared, localized)

	return ids, [32]byte(hash), err == nil, err
}
