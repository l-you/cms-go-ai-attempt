// Package jobs defines durable work values independently of storage and external providers.
package jobs

import "errors"

// Kind is the stable PostgreSQL smallint job classification.
type Kind int16

const (
	// Translate generates a localized document.
	Translate Kind = 1
	// GenerateImage generates an image.
	GenerateImage Kind = 2
	// GenerateSEOText generates search presentation text.
	GenerateSEOText Kind = 3
	// SearchRebuild rebuilds local search projections.
	SearchRebuild Kind = 4
	// SocialPublish publishes a recorded social intent.
	SocialPublish Kind = 5
	// CleanUploads reconciles expired temporary uploads.
	CleanUploads Kind = 6
	// DeleteBlob removes an eligible unreferenced object.
	DeleteBlob Kind = 7
	// CleanAICalls expires retained provider bodies.
	CleanAICalls Kind = 8
	// ProvisionIdentity reconciles a private identity creation command.
	ProvisionIdentity Kind = 9
	// DeactivateIdentity reconciles private identity disablement.
	DeactivateIdentity Kind = 10
	// VerifyMediaUpload verifies bytes in the worker before media becomes visible.
	VerifyMediaUpload Kind = 11
	// PrunePostAutosaves removes old unreferenced autosave snapshots in one exact scope.
	PrunePostAutosaves Kind = 12
)

var errKind = errors.New("unknown job kind")

// ParseKind rejects zero and unrecognized persisted values.
func ParseKind(value int16) (Kind, error) {
	kind := Kind(value)
	if !kind.Valid() {
		return 0, errKind
	}

	return kind, nil
}

// Valid reports membership in the contiguous approved numeric kind registry.
func (kind Kind) Valid() bool {
	return kind >= Translate && kind <= PrunePostAutosaves
}
