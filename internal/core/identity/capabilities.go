package identity

// Capability identifies a bounded permission; it does not replace entity ownership checks.
type Capability uint8

// Values are explicit so additions cannot change existing identifiers.
const (
	ReadPublished     Capability = 1
	ReadDrafts        Capability = 2
	EditContent       Capability = 3
	ManageMedia       Capability = 4
	ManageContentJobs Capability = 5
	RetrySafeJobs     Capability = 6
	ResolveUnknown    Capability = 7
	RebuildSearch     Capability = 8
	ReadRecords       Capability = 9
	ManageUsers       Capability = 10
	ManageSystem      Capability = 11
	RunMigration      Capability = 12
	ReadSelf          Capability = 13
)

// Public permits only published delivery without constructing an authenticated principal.
func (capability Capability) Public() bool {
	return capability == ReadPublished
}

// Allows applies the role matrix and denies every unknown role or capability.
func (role Role) Allows(capability Capability) bool {
	if !role.Valid() {
		return false
	}

	switch capability {
	case ReadPublished, ReadDrafts, EditContent, ManageMedia, ManageContentJobs, RetrySafeJobs,
		RebuildSearch, ReadRecords, ReadSelf:
		return true
	case ResolveUnknown, ManageUsers, ManageSystem, RunMigration:
		return role == Owner
	default:
		return false
	}
}
