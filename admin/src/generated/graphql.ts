/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
export type AddExternalLinkLocaleInput = {
  readonly commandId: string;
  readonly linkId: string;
  readonly locale: Locale;
  readonly title: string;
};

export type AddMediaLocaleInput = {
  readonly commandId: string;
  readonly scope: MediaTextScope;
  readonly text: MediaTranslationText;
};

export type AddTagLocaleInput = {
  readonly commandId: string;
  readonly locale: Locale;
  readonly tagId: string;
  readonly title: string;
};

export type AdminExternalLinkSelector = {
  readonly id: string;
  readonly locale: Locale;
};

export type AdminMediaFileSelector = {
  readonly id: string;
  readonly locale: Locale;
};

export type AdminPostDeletionSelector = {
  readonly postId: string;
};

export type AdminPostDraftSelector = {
  readonly locale: Locale;
  readonly postId: string;
};

export type AdminPostFilter = {
  readonly authorId?: string | null | undefined;
  readonly kind?: PostKind | null | undefined;
  readonly locale: Locale;
  readonly published?: boolean | null | undefined;
  readonly search?: string | null | undefined;
  readonly tagId?: string | null | undefined;
};

export type AdminPostPublicationSelector = {
  readonly postId: string;
};

export type AdminTagSelector = {
  readonly id: string;
  readonly locale: Locale;
};

export type AuthorCreationInputField =
  | 'AVATAR_ID'
  | 'BIO'
  | 'COMMAND_ID'
  | 'LOCALE'
  | 'NAME'
  | 'SLUG'
  | 'USER_ID';

export type AuthorCreationRejectionCode =
  | 'FORBIDDEN'
  | 'REFERENCE_UNAVAILABLE'
  | 'SLUG_TAKEN'
  | 'UNAUTHENTICATED';

export type CommandConflictCode =
  | 'COMMAND_CONFLICT';

export type CreateAuthorInput = {
  readonly avatarId?: string | null | undefined;
  readonly bio?: string | null | undefined;
  readonly commandId: string;
  readonly locale: Locale;
  readonly name: string;
  readonly slug: string;
  readonly userId: string;
};

export type CreateExternalLinkInput = {
  readonly commandId: string;
  readonly locale: Locale;
  readonly targetUrl: string;
  readonly title: string;
};

export type CreateMediaUploadInput = {
  readonly byteLength: number;
  readonly checksumSha256?: string | null | undefined;
  readonly commandId: string;
  readonly contentType: string;
  readonly filename: string;
  readonly initialText: MediaUploadInitialTextInput;
};

export type CreatePostInput = {
  readonly attachmentId?: string | null | undefined;
  readonly authorIds: ReadonlyArray<string>;
  readonly commandId: string;
  readonly locale: Locale;
  readonly markdown: string;
  readonly seoDescription?: string | null | undefined;
  readonly seoMediaId?: string | null | undefined;
  readonly seoTitle?: string | null | undefined;
  readonly slug: string;
  readonly tagIds: ReadonlyArray<string>;
  readonly title: string;
};

export type CreateTagInput = {
  readonly commandId: string;
  readonly identifier: string;
  readonly locale: Locale;
  readonly title: string;
};

export type DeleteMediaInput = {
  readonly commandId: string;
  readonly mediaId: string;
};

export type DeletePostInput = {
  readonly commandId: string;
  readonly expectedState: string;
  readonly postId: string;
};

export type EditExternalLinkTargetInput = {
  readonly commandId: string;
  readonly target: ExternalLinkRestoreTarget;
  readonly targetUrl: string;
};

export type EditExternalLinkTitleInput = {
  readonly commandId: string;
  readonly target: ExternalLinkRestoreTarget;
  readonly title: string;
};

export type EditMediaTranslationInput = {
  readonly commandId: string;
  readonly target: MediaTranslationTarget;
  readonly text: MediaTranslationText;
};

export type EditTagIdentifierInput = {
  readonly commandId: string;
  readonly identifier: string;
  readonly target: TagSharedTarget;
};

export type EditTagTitleInput = {
  readonly commandId: string;
  readonly target: TagTranslationTarget;
  readonly title: string;
};

export type ExternalLinkCreationInputField =
  | 'COMMAND_ID'
  | 'LOCALE'
  | 'TARGET_URL'
  | 'TITLE';

export type ExternalLinkCreationRejectionCode =
  | 'FORBIDDEN'
  | 'TARGET_URL_TAKEN'
  | 'UNAUTHENTICATED';

export type ExternalLinkHistoryScope = {
  readonly id: string;
  /** Omit the locale to read shared link history. */
  readonly locale?: Locale | null | undefined;
};

export type ExternalLinkRestoreTarget = {
  readonly expectedRevisionId: string;
  readonly expectedVersion: string;
  readonly linkId: string;
  /** Omit the locale to restore shared metadata. */
  readonly locale?: Locale | null | undefined;
};

export type ExternalLinkRevisionSelector = {
  readonly revisionId: string;
  readonly scope: ExternalLinkHistoryScope;
};

export type ExternalLinkWriteInputField =
  | 'COMMAND_ID'
  | 'EXPECTED_REVISION_ID'
  | 'EXPECTED_VERSION'
  | 'LINK_ID'
  | 'LOCALE'
  | 'TARGET_URL'
  | 'TITLE';

export type ExternalLinkWriteRejectionCode =
  | 'FORBIDDEN'
  | 'LINK_RETIRED'
  | 'LOCALE_DISABLED'
  | 'REFERENCED'
  | 'SCOPE_NOT_FOUND'
  | 'TARGET_URL_TAKEN'
  | 'UNAUTHENTICATED';

export type FinalizeMediaUploadInput = {
  readonly commandId: string;
};

export type Locale =
  | 'DE_DE'
  | 'EN_US'
  | 'ES_ES'
  | 'FR_FR'
  | 'HI_IN'
  | 'JA_JP'
  | 'RU_RU'
  | 'UK_UA';

export type MediaDeleteRejectionCode =
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'MEDIA_NOT_FOUND'
  | 'MEDIA_REFERENCED'
  | 'UNAUTHENTICATED';

export type MediaDownloadSelector = {
  readonly id: string;
};

export type MediaRevisionSelector = {
  readonly revisionId: string;
  readonly scope: MediaTextScope;
};

export type MediaTextScope = {
  readonly id: string;
  readonly locale: Locale;
};

export type MediaTranslationInvalidCode =
  | 'INVALID_INPUT';

export type MediaTranslationRejectionCode =
  | 'FORBIDDEN'
  | 'LOCALE_UNAVAILABLE'
  | 'MEDIA_NOT_FOUND'
  | 'SOURCE_NOT_FOUND'
  | 'STALE_REVISION'
  | 'UNAUTHENTICATED';

export type MediaTranslationTarget = {
  readonly expectedRevisionId: string;
  /** Canonical positive decimal row version. */
  readonly expectedVersion: string;
  readonly scope: MediaTextScope;
};

export type MediaTranslationText = {
  readonly alt: string;
  readonly caption?: string | null | undefined;
  readonly description?: string | null | undefined;
};

export type MediaUploadInitialTextInput = {
  readonly alt: string;
  readonly caption?: string | null | undefined;
  readonly description?: string | null | undefined;
  readonly locale: Locale;
};

export type MediaUploadPhase =
  | 'EXPIRED'
  | 'FAILED'
  | 'READY'
  | 'VERIFYING'
  | 'WAITING_FOR_UPLOAD';

export type MediaUploadRejectionCode =
  | 'EXPIRED'
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'OBJECT_MISMATCH'
  | 'OBJECT_MISSING'
  | 'SCOPE_NOT_FOUND'
  | 'UNAUTHENTICATED'
  | 'UNAVAILABLE';

export type MetadataAction =
  | 'CREATE'
  | 'DELETE'
  | 'RESTORE'
  | 'UPDATE';

export type ObservedPostLocaleInput = {
  readonly locale: Locale;
  readonly localeRevisionId: string;
};

export type PostDeleteRejectionCode =
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'REFERENCED'
  | 'SCOPE_UNAVAILABLE'
  | 'STALE_REVISION'
  | 'UNAUTHENTICATED';

export type PostDraftRejectionCode =
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'INVALID_MARKDOWN_REFERENCE'
  | 'SCOPE_UNAVAILABLE'
  | 'SLUG_TAKEN'
  | 'STALE_REVISION'
  | 'UNAUTHENTICATED';

export type PostDraftSaveKind =
  | 'AUTOSAVE'
  | 'MANUAL';

export type PostHistoryRevisionSelector = {
  readonly revisionId: string;
  readonly scope: PostHistoryScope;
};

export type PostHistoryScope = {
  readonly locale?: Locale | null | undefined;
  readonly postId: string;
};

export type PostKind =
  | 'LONG'
  | 'SHORT';

export type PostPublishMode =
  | 'LOCALE_AND_SHARED'
  | 'LOCALE_ONLY';

export type PostPublishRejectionCode =
  | 'EXTERNAL_LINK_UNAVAILABLE'
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'SCOPE_UNAVAILABLE'
  | 'SHARED_REVISION_REQUIRED'
  | 'STALE_REVISION'
  | 'UNAUTHENTICATED';

export type PostRestoreRejectionCode =
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'SCOPE_UNAVAILABLE'
  | 'SLUG_TAKEN'
  | 'SOURCE_UNAVAILABLE'
  | 'STALE_REVISION'
  | 'UNAUTHENTICATED';

export type PostRevisionOrigin =
  | 'AI'
  | 'HUMAN'
  | 'IMPORT';

export type PostRevisionSaveKind =
  | 'AUTOSAVE'
  | 'MANUAL'
  | 'PUBLISH'
  | 'RESTORE';

export type PostUnpublishRejectionCode =
  | 'FORBIDDEN'
  | 'INVALID_INPUT'
  | 'SCOPE_UNAVAILABLE'
  | 'STALE_REVISION'
  | 'UNAUTHENTICATED';

export type PublishPostInput = {
  readonly commandId: string;
  readonly expectedLocaleRevisionId: string;
  readonly expectedSharedRevisionId: string;
  readonly locale: Locale;
  readonly mode: PostPublishMode;
  readonly postId: string;
};

export type RestoreExternalLinkInput = {
  readonly commandId: string;
  readonly sourceRevisionId: string;
  readonly target: ExternalLinkRestoreTarget;
};

export type RestoreMediaTranslationInput = {
  readonly commandId: string;
  readonly sourceRevisionId: string;
  readonly target: MediaTranslationTarget;
};

export type RestorePostInput = {
  readonly commandId: string;
  readonly expectedRevisionId: string;
  readonly locale?: Locale | null | undefined;
  readonly postId: string;
  readonly sourceRevisionId: string;
};

export type RestoreTagSharedInput = {
  readonly commandId: string;
  readonly sourceRevisionId: string;
  readonly target: TagSharedTarget;
};

export type RestoreTagTranslationInput = {
  readonly commandId: string;
  readonly sourceRevisionId: string;
  readonly target: TagTranslationTarget;
};

export type RetireExternalLinkInput = {
  readonly commandId: string;
  readonly target: ExternalLinkRestoreTarget;
};

export type RetireTagInput = {
  readonly commandId: string;
  readonly target: TagSharedTarget;
};

export type SavePostSharedDraftInput = {
  readonly attachmentId?: string | null | undefined;
  readonly authorIds: ReadonlyArray<string>;
  readonly commandId: string;
  readonly expectedRevisionId: string;
  readonly postId: string;
  readonly tagIds: ReadonlyArray<string>;
};

export type SavePostTranslationDraftInput = {
  readonly commandId: string;
  readonly expectedRevisionId: string;
  readonly locale: Locale;
  readonly markdown: string;
  readonly postId: string;
  readonly saveKind: PostDraftSaveKind;
  readonly seoDescription?: string | null | undefined;
  readonly seoMediaId?: string | null | undefined;
  readonly seoTitle?: string | null | undefined;
  readonly slug: string;
  readonly title: string;
};

export type TagCreationInputField =
  | 'COMMAND_ID'
  | 'IDENTIFIER'
  | 'LOCALE'
  | 'TITLE';

export type TagCreationRejectionCode =
  | 'FORBIDDEN'
  | 'IDENTIFIER_TAKEN'
  | 'UNAUTHENTICATED';

export type TagHistoryScope = {
  readonly id: string;
  /** Omit the locale to read shared tag history. */
  readonly locale?: Locale | null | undefined;
};

export type TagRevisionSelector = {
  readonly revisionId: string;
  readonly scope: TagHistoryScope;
};

export type TagSharedTarget = {
  readonly expectedRevisionId: string;
  /** Canonical positive decimal row version. */
  readonly expectedVersion: string;
  readonly tagId: string;
};

export type TagTranslationTarget = {
  readonly expectedRevisionId: string;
  /** Canonical positive decimal row version. */
  readonly expectedVersion: string;
  readonly locale: Locale;
  readonly tagId: string;
};

export type TagWriteInputField =
  | 'COMMAND_ID'
  | 'EXPECTED_REVISION_ID'
  | 'EXPECTED_VERSION'
  | 'IDENTIFIER'
  | 'LOCALE'
  | 'SOURCE_REVISION_ID'
  | 'TAG_ID'
  | 'TITLE';

export type TagWriteRejectionCode =
  | 'FORBIDDEN'
  | 'IDENTIFIER_TAKEN'
  | 'SCOPE_NOT_FOUND'
  | 'SOURCE_NOT_FOUND'
  | 'TAG_RETIRED'
  | 'UNAUTHENTICATED';

export type UnpublishAllPostLocalesInput = {
  readonly commandId: string;
  readonly expectedLocales: ReadonlyArray<ObservedPostLocaleInput>;
  readonly expectedSharedRevisionId: string;
  readonly postId: string;
};

export type UnpublishPostInput = {
  readonly commandId: string;
  readonly expectedLocaleRevisionId: string;
  readonly expectedSharedRevisionId: string;
  readonly locale: Locale;
  readonly postId: string;
};

export type CreateAdminAuthorMutationVariables = Exact<{
  input: CreateAuthorInput;
}>;


export type CreateAdminAuthorMutation = { readonly createAuthor:
    | { readonly __typename: 'AuthorCreated', readonly authorId: string, readonly globalRevisionId: string, readonly localeRevisionId: string }
    | { readonly __typename: 'AuthorCreationInvalidInput', readonly field: AuthorCreationInputField }
    | { readonly __typename: 'AuthorCreationRejected', readonly code: AuthorCreationRejectionCode }
    | { readonly __typename: 'CommandConflict' }
   };

export type CreatePostMutationVariables = Exact<{
  input: CreatePostInput;
}>;


export type CreatePostMutation = { readonly createPost:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'PostCreated', readonly postId: string, readonly globalRevisionId: string, readonly revisionId: string }
    | { readonly __typename: 'PostCreationRejected', readonly code: PostDraftRejectionCode }
   };

export type EditorHistoryQueryVariables = Exact<{
  scope: PostHistoryScope;
  after?: string | null | undefined;
}>;


export type EditorHistoryQuery = { readonly adminPostHistory: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly revisionId: string, readonly sequence: string, readonly createdAt: string, readonly origin: PostRevisionOrigin, readonly saveKind: PostRevisionSaveKind, readonly sourceRevisionId: string | null, readonly sourceChangeId: string | null, readonly isCurrentDraft: boolean, readonly isCurrentPublished: boolean }> } };

export type EditorSnapshotQueryVariables = Exact<{
  selector: PostHistoryRevisionSelector;
}>;


export type EditorSnapshotQuery = { readonly adminPostRevision: { readonly revisionId: string, readonly sequence: string, readonly shared: { readonly authorIds: ReadonlyArray<string>, readonly tagIds: ReadonlyArray<string>, readonly attachmentId: string | null } | null, readonly localized: { readonly locale: Locale, readonly title: string, readonly markdown: string, readonly slug: string, readonly seoTitle: string | null, readonly seoDescription: string | null, readonly seoMediaId: string | null } | null } | null };

export type RestoreEditorPostMutationVariables = Exact<{
  input: RestorePostInput;
}>;


export type RestoreEditorPostMutation = { readonly restorePost:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostRestoreRejected', readonly code: PostRestoreRejectionCode }
    | { readonly __typename: 'PostRestored', readonly postId: string, readonly locale: Locale | null, readonly sourceRevisionId: string, readonly revisionId: string, readonly version: string }
   };

export type AdminEditorialDeletionQueryVariables = Exact<{
  selector: AdminPostDeletionSelector;
}>;


export type AdminEditorialDeletionQuery = { readonly adminPostDeletion: { readonly postId: string, readonly stateToken: string } | null };

export type DeleteEditorialPostMutationVariables = Exact<{
  input: DeletePostInput;
}>;


export type DeleteEditorialPostMutation = { readonly deletePost:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostDeleteRejected', readonly code: PostDeleteRejectionCode }
    | { readonly __typename: 'PostDeleted', readonly postId: string, readonly deletedAt: string }
   };

export type AdminPostDraftQueryVariables = Exact<{
  selector: AdminPostDraftSelector;
}>;


export type AdminPostDraftQuery = { readonly adminPostDraft: { readonly postId: string, readonly locale: Locale, readonly title: string, readonly markdown: string, readonly slug: string, readonly draftRevisionId: string, readonly draftVersion: string, readonly seoTitle: string | null, readonly seoDescription: string | null, readonly seoMediaId: string | null, readonly sharedDraftRevisionId: string, readonly sharedDraftVersion: string, readonly authorIds: ReadonlyArray<string>, readonly tagIds: ReadonlyArray<string>, readonly attachmentId: string | null, readonly publishedRevisionId: string | null, readonly sharedPublishedRevisionId: string | null } | null };

export type SavePostDraftMutationVariables = Exact<{
  input: SavePostTranslationDraftInput;
}>;


export type SavePostDraftMutation = { readonly savePostTranslationDraft:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostDraftRejected', readonly code: PostDraftRejectionCode }
    | { readonly __typename: 'PostDraftSaved', readonly revisionId: string, readonly postId: string, readonly locale: Locale }
   };

export type AdminPostsQueryVariables = Exact<{
  filter: AdminPostFilter;
  first: number;
  after?: string | null | undefined;
}>;


export type AdminPostsQuery = { readonly adminPosts: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly id: string, readonly title: string, readonly slug: string, readonly updatedAt: string, readonly kind: PostKind, readonly published: boolean }> } | null };

export type PublishPostDraftMutationVariables = Exact<{
  input: PublishPostInput;
}>;


export type PublishPostDraftMutation = { readonly publishPost:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostPublishRejected', readonly code: PostPublishRejectionCode }
    | { readonly __typename: 'PostPublished', readonly postId: string, readonly locale: Locale, readonly sharedRevisionId: string, readonly localeRevisionId: string, readonly firstPublishedAt: string }
   };

export type WithdrawPostLocaleMutationVariables = Exact<{
  input: UnpublishPostInput;
}>;


export type WithdrawPostLocaleMutation = { readonly unpublishPost:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostUnpublishRejected', readonly code: PostUnpublishRejectionCode }
    | { readonly __typename: 'PostUnpublished', readonly postId: string, readonly locale: Locale, readonly sharedRevisionId: string, readonly localeRevisionId: string, readonly firstPublishedAt: string }
   };

export type AdminWholePostPublicationQueryVariables = Exact<{
  selector: AdminPostPublicationSelector;
}>;


export type AdminWholePostPublicationQuery = { readonly adminPostPublication: { readonly postId: string, readonly sharedRevisionId: string, readonly locales: ReadonlyArray<{ readonly locale: Locale, readonly localeRevisionId: string, readonly enabled: boolean }> } | null };

export type WithdrawAllPostLocalesMutationVariables = Exact<{
  input: UnpublishAllPostLocalesInput;
}>;


export type WithdrawAllPostLocalesMutation = { readonly unpublishAllPostLocales:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostUnpublishRejected', readonly code: PostUnpublishRejectionCode }
    | { readonly __typename: 'PostWideUnpublished', readonly postId: string, readonly sharedRevisionId: string, readonly firstPublishedAt: string, readonly locales: ReadonlyArray<{ readonly locale: Locale, readonly localeRevisionId: string }> }
   };

export type AuthorChoicesQueryVariables = Exact<{
  locale: Locale;
  after?: string | null | undefined;
}>;


export type AuthorChoicesQuery = { readonly adminAuthors: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly id: string, readonly name: string | null, readonly slug: string, readonly retired: boolean }> } | null };

export type TagChoicesQueryVariables = Exact<{
  locale: Locale;
  after?: string | null | undefined;
}>;


export type TagChoicesQuery = { readonly adminTags: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly id: string, readonly title: string | null, readonly identifier: string, readonly retired: boolean }> } | null };

export type SaveSharedDraftMutationVariables = Exact<{
  input: SavePostSharedDraftInput;
}>;


export type SaveSharedDraftMutation = { readonly savePostSharedDraft:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'PostDraftRejected', readonly code: PostDraftRejectionCode }
    | { readonly __typename: 'PostSharedDraftSaved', readonly postId: string, readonly revisionId: string }
   };

export type CreateExternalLinkMutationVariables = Exact<{
  input: CreateExternalLinkInput;
}>;


export type CreateExternalLinkMutation = { readonly createExternalLink:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'ExternalLinkCreated', readonly externalLinkId: string, readonly globalRevisionId: string, readonly localeRevisionId: string }
    | { readonly __typename: 'ExternalLinkCreationInvalidInput', readonly field: ExternalLinkCreationInputField }
    | { readonly __typename: 'ExternalLinkCreationRejected', readonly code: ExternalLinkCreationRejectionCode }
   };

export type AdminExternalLinkDetailQueryVariables = Exact<{
  selector: AdminExternalLinkSelector;
}>;


export type AdminExternalLinkDetailQuery = { readonly adminExternalLink: { readonly id: string, readonly targetUrl: string, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string }, readonly translation: { readonly locale: Locale, readonly title: string, readonly head: { readonly revisionId: string, readonly version: string } } | null } | null };

export type AdminExternalLinkIndexQueryVariables = Exact<{
  locale: Locale;
  after?: string | null | undefined;
}>;


export type AdminExternalLinkIndexQuery = { readonly adminExternalLinks: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly id: string, readonly targetUrl: string, readonly title: string | null, readonly retired: boolean }> } };

export type LinkHistoryQueryVariables = Exact<{
  scope: ExternalLinkHistoryScope;
  after?: string | null | undefined;
}>;


export type LinkHistoryQuery = { readonly adminExternalLinkHistory: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly action: MetadataAction, readonly createdAt: string, readonly head: { readonly revisionId: string, readonly version: string } }> } | null };

export type LinkRevisionQueryVariables = Exact<{
  selector: ExternalLinkRevisionSelector;
}>;


export type LinkRevisionQuery = { readonly adminExternalLinkRevision: { readonly summary: { readonly action: MetadataAction, readonly createdAt: string, readonly head: { readonly revisionId: string, readonly version: string } }, readonly restoredFrom: { readonly revisionId: string, readonly version: string } | null, readonly shared: { readonly targetUrl: string, readonly retired: boolean } | null, readonly translation: { readonly locale: Locale, readonly title: string } | null } | null };

export type PublicLocaleRegistryQueryVariables = Exact<{ [key: string]: never; }>;


export type PublicLocaleRegistryQuery = { readonly publicLocales: ReadonlyArray<{ readonly code: Locale, readonly displayName: string, readonly isDefault: boolean }> };

export type RestoreLinkRevisionMutationVariables = Exact<{
  input: RestoreExternalLinkInput;
}>;


export type RestoreLinkRevisionMutation = { readonly restoreExternalLink:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'ExternalLinkRestoreInvalidInput' }
    | { readonly __typename: 'ExternalLinkRestoreRejected' }
    | { readonly __typename: 'ExternalLinkRestoreStale', readonly current: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'ExternalLinkRestored', readonly linkId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
   };

export type RetireEditorialLinkMutationVariables = Exact<{
  input: RetireExternalLinkInput;
}>;


export type RetireEditorialLinkMutation = { readonly retireExternalLink:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'ExternalLinkWriteInvalidInput' }
    | { readonly __typename: 'ExternalLinkWriteRejected', readonly code: ExternalLinkWriteRejectionCode }
    | { readonly __typename: 'ExternalLinkWriteStale' }
    | { readonly __typename: 'ExternalLinkWritten', readonly linkId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
   };

export type EditLinkTitleMutationVariables = Exact<{
  input: EditExternalLinkTitleInput;
}>;


export type EditLinkTitleMutation = { readonly editExternalLinkTitle:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'ExternalLinkWriteInvalidInput', readonly field: ExternalLinkWriteInputField }
    | { readonly __typename: 'ExternalLinkWriteRejected', readonly code: ExternalLinkWriteRejectionCode }
    | { readonly __typename: 'ExternalLinkWriteStale', readonly current: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'ExternalLinkWritten', readonly linkId: string, readonly locale: Locale | null, readonly head: { readonly revisionId: string, readonly version: string } }
   };

export type EditLinkTargetMutationVariables = Exact<{
  input: EditExternalLinkTargetInput;
}>;


export type EditLinkTargetMutation = { readonly editExternalLinkTarget:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'ExternalLinkWriteInvalidInput' }
    | { readonly __typename: 'ExternalLinkWriteRejected' }
    | { readonly __typename: 'ExternalLinkWriteStale', readonly current: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'ExternalLinkWritten', readonly linkId: string, readonly locale: Locale | null, readonly head: { readonly revisionId: string, readonly version: string } }
   };

export type AddLinkLocaleMutationVariables = Exact<{
  input: AddExternalLinkLocaleInput;
}>;


export type AddLinkLocaleMutation = { readonly addExternalLinkLocale:
    | { readonly __typename: 'CommandConflict' }
    | { readonly __typename: 'ExternalLinkWriteInvalidInput' }
    | { readonly __typename: 'ExternalLinkWriteRejected' }
    | { readonly __typename: 'ExternalLinkWriteStale', readonly current: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'ExternalLinkWritten', readonly linkId: string, readonly locale: Locale | null, readonly head: { readonly revisionId: string, readonly version: string } }
   };

export type SelectedAdminMediaFileQueryVariables = Exact<{
  selector: AdminMediaFileSelector;
}>;


export type SelectedAdminMediaFileQuery = { readonly adminMediaFile: { readonly id: string, readonly filename: string, readonly alt: string | null, readonly contentType: string, readonly byteLength: string, readonly width: number, readonly height: number } | null };

export type MediaTextHistoryQueryVariables = Exact<{
  scope: MediaTextScope;
  after?: string | null | undefined;
}>;


export type MediaTextHistoryQuery = { readonly adminMediaHistory: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly action: MetadataAction, readonly createdAt: string, readonly head: { readonly revisionId: string, readonly version: string } }> } | null };

export type MediaTextRevisionQueryVariables = Exact<{
  selector: MediaRevisionSelector;
}>;


export type MediaTextRevisionQuery = { readonly adminMediaRevision: { readonly alt: string, readonly description: string | null, readonly caption: string | null, readonly summary: { readonly action: MetadataAction, readonly createdAt: string, readonly head: { readonly revisionId: string, readonly version: string } }, readonly restoredFrom: { readonly revisionId: string, readonly version: string } | null } | null };

export type AdminMediaIndexQueryVariables = Exact<{
  locale: Locale;
  after?: string | null | undefined;
}>;


export type AdminMediaIndexQuery = { readonly adminMedia: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly id: string, readonly filename: string, readonly alt: string | null, readonly contentType: string, readonly byteLength: string, readonly width: number, readonly height: number }> } | null };

export type ReadAdminMediaTextQueryVariables = Exact<{
  scope: MediaTextScope;
}>;


export type ReadAdminMediaTextQuery = { readonly adminMediaText: { readonly alt: string, readonly description: string | null, readonly caption: string | null, readonly head: { readonly revisionId: string, readonly version: string } } | null };

export type MediaPreviewDownloadQueryVariables = Exact<{
  selector: MediaDownloadSelector;
}>;


export type MediaPreviewDownloadQuery = { readonly mediaDownload: { readonly url: string, readonly expiresAt: string } | null };

export type RemoveAdminMediaMutationVariables = Exact<{
  input: DeleteMediaInput;
}>;


export type RemoveAdminMediaMutation = { readonly deleteMedia:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'MediaDeleteRejected', readonly code: MediaDeleteRejectionCode }
    | { readonly __typename: 'MediaDeleted', readonly mediaId: string, readonly deletedAt: string }
   };

export type DeclareAdminMediaUploadMutationVariables = Exact<{
  input: CreateMediaUploadInput;
}>;


export type DeclareAdminMediaUploadMutation = { readonly createMediaUpload:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'MediaUploadCreated', readonly uploadId: string, readonly putUrl: string, readonly contentType: string, readonly checksumSha256: string | null, readonly expiresAt: string }
    | { readonly __typename: 'MediaUploadRejected', readonly code: MediaUploadRejectionCode }
   };

export type FinalizeAdminMediaUploadMutationVariables = Exact<{
  input: FinalizeMediaUploadInput;
}>;


export type FinalizeAdminMediaUploadMutation = { readonly finalizeMediaUpload:
    | { readonly __typename: 'MediaUploadFinalized', readonly uploadId: string, readonly jobId: string }
    | { readonly __typename: 'MediaUploadRejected', readonly code: MediaUploadRejectionCode }
   };

export type ObserveAdminMediaUploadQueryVariables = Exact<{
  uploadId: string;
}>;


export type ObserveAdminMediaUploadQuery = { readonly mediaUploadStatus: { readonly uploadId: string, readonly state: MediaUploadPhase, readonly expiresAt: string, readonly jobId: string | null, readonly mediaId: string | null } | null };

export type EditAdminMediaTextMutationVariables = Exact<{
  input: EditMediaTranslationInput;
}>;


export type EditAdminMediaTextMutation = { readonly editMediaTranslation:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'MediaTranslationAccepted', readonly mediaId: string, readonly locale: Locale, readonly unchanged: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'MediaTranslationInvalid', readonly invalidCode: MediaTranslationInvalidCode }
    | { readonly __typename: 'MediaTranslationRejected', readonly code: MediaTranslationRejectionCode }
   };

export type AddAdminMediaLocaleMutationVariables = Exact<{
  input: AddMediaLocaleInput;
}>;


export type AddAdminMediaLocaleMutation = { readonly addMediaLocale:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'MediaTranslationAccepted', readonly mediaId: string, readonly locale: Locale, readonly unchanged: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'MediaTranslationInvalid', readonly invalidCode: MediaTranslationInvalidCode }
    | { readonly __typename: 'MediaTranslationRejected', readonly code: MediaTranslationRejectionCode }
   };

export type RestoreAdminMediaTextMutationVariables = Exact<{
  input: RestoreMediaTranslationInput;
}>;


export type RestoreAdminMediaTextMutation = { readonly restoreMediaTranslation:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'MediaTranslationAccepted', readonly mediaId: string, readonly locale: Locale, readonly unchanged: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'MediaTranslationInvalid', readonly invalidCode: MediaTranslationInvalidCode }
    | { readonly __typename: 'MediaTranslationRejected', readonly code: MediaTranslationRejectionCode }
   };

export type CreateTagMutationVariables = Exact<{
  input: CreateTagInput;
}>;


export type CreateTagMutation = { readonly createTag:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagCreated', readonly tagId: string, readonly globalRevisionId: string, readonly localeRevisionId: string }
    | { readonly __typename: 'TagCreationInvalidInput', readonly field: TagCreationInputField }
    | { readonly __typename: 'TagCreationRejected', readonly code: TagCreationRejectionCode }
   };

export type AdminTagDetailQueryVariables = Exact<{
  selector: AdminTagSelector;
}>;


export type AdminTagDetailQuery = { readonly adminTag: { readonly id: string, readonly identifier: string, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string }, readonly translation: { readonly locale: Locale, readonly title: string, readonly head: { readonly revisionId: string, readonly version: string } } | null } | null };

export type TagHistoryQueryVariables = Exact<{
  scope: TagHistoryScope;
  after?: string | null | undefined;
}>;


export type TagHistoryQuery = { readonly adminTagHistory: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly action: MetadataAction, readonly createdAt: string, readonly head: { readonly revisionId: string, readonly version: string } }> } | null };

export type TagRevisionQueryVariables = Exact<{
  selector: TagRevisionSelector;
}>;


export type TagRevisionQuery = { readonly adminTagRevision: { readonly summary: { readonly action: MetadataAction, readonly createdAt: string, readonly head: { readonly revisionId: string, readonly version: string } }, readonly restoredFrom: { readonly revisionId: string, readonly version: string } | null, readonly shared: { readonly identifier: string, readonly retired: boolean } | null, readonly translation: { readonly locale: Locale, readonly title: string } | null } | null };

export type AdminTagIndexQueryVariables = Exact<{
  locale: Locale;
  after?: string | null | undefined;
}>;


export type AdminTagIndexQuery = { readonly adminTags: { readonly endCursor: string | null, readonly hasNextPage: boolean, readonly entries: ReadonlyArray<{ readonly id: string, readonly identifier: string, readonly title: string | null, readonly retired: boolean }> } | null };

type TagWriteOutcome_CommandConflict_Fragment = { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode };

type TagWriteOutcome_TagWriteAccepted_Fragment = { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } };

type TagWriteOutcome_TagWriteInvalidInput_Fragment = { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField };

type TagWriteOutcome_TagWriteRejected_Fragment = { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode };

type TagWriteOutcome_TagWriteStale_Fragment = { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } };

export type TagWriteOutcomeFragment =
  | TagWriteOutcome_CommandConflict_Fragment
  | TagWriteOutcome_TagWriteAccepted_Fragment
  | TagWriteOutcome_TagWriteInvalidInput_Fragment
  | TagWriteOutcome_TagWriteRejected_Fragment
  | TagWriteOutcome_TagWriteStale_Fragment
;

export type EditTagIdentifierMutationVariables = Exact<{
  input: EditTagIdentifierInput;
}>;


export type EditTagIdentifierMutation = { readonly editTagIdentifier:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField }
    | { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode }
    | { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } }
   };

export type EditTagTitleMutationVariables = Exact<{
  input: EditTagTitleInput;
}>;


export type EditTagTitleMutation = { readonly editTagTitle:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField }
    | { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode }
    | { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } }
   };

export type AddTagLocaleMutationVariables = Exact<{
  input: AddTagLocaleInput;
}>;


export type AddTagLocaleMutation = { readonly addTagLocale:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField }
    | { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode }
    | { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } }
   };

export type RestoreTagSharedMutationVariables = Exact<{
  input: RestoreTagSharedInput;
}>;


export type RestoreTagSharedMutation = { readonly restoreTagShared:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField }
    | { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode }
    | { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } }
   };

export type RestoreTagTranslationMutationVariables = Exact<{
  input: RestoreTagTranslationInput;
}>;


export type RestoreTagTranslationMutation = { readonly restoreTagTranslation:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField }
    | { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode }
    | { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } }
   };

export type RetireTagMutationVariables = Exact<{
  input: RetireTagInput;
}>;


export type RetireTagMutation = { readonly retireTag:
    | { readonly __typename: 'CommandConflict', readonly conflictCode: CommandConflictCode }
    | { readonly __typename: 'TagWriteAccepted', readonly tagId: string, readonly locale: Locale | null, readonly retired: boolean, readonly head: { readonly revisionId: string, readonly version: string } }
    | { readonly __typename: 'TagWriteInvalidInput', readonly field: TagWriteInputField }
    | { readonly __typename: 'TagWriteRejected', readonly code: TagWriteRejectionCode }
    | { readonly __typename: 'TagWriteStale', readonly retired: boolean, readonly current: { readonly revisionId: string, readonly version: string } }
   };
