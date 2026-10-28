-- name: ListLocales :many
SELECT code, enabled, is_default, display_name, display_order, search_config::text AS search_config
FROM public.locales
ORDER BY display_order;
