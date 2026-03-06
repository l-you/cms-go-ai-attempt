package micro_posts

import "context"

type memoryRepository struct {
	byLocaleAndSlug map[string]MicroPost
}

func NewMemoryRepository(itemsByLocale map[string][]MicroPost) Repository {
	return memoryRepository{
		byLocaleAndSlug: indexByLocaleAndSlug(itemsByLocale),
	}
}

func (m memoryRepository) GetBySlug(_ context.Context, locale string, slug string) (*MicroPost, error) {
	item, found := m.byLocaleAndSlug[localeSlugKey(locale, slug)]
	if !found {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

func (m memoryRepository) Publish(_ context.Context, _ string) error {
	return nil
}

func indexByLocaleAndSlug(itemsByLocale map[string][]MicroPost) map[string]MicroPost {
	index := make(map[string]MicroPost)
	for locale, items := range itemsByLocale {
		for _, item := range items {
			index[localeSlugKey(locale, item.Slug)] = item
		}
	}
	return index
}

func localeSlugKey(locale string, slug string) string {
	return locale + "::" + slug
}
