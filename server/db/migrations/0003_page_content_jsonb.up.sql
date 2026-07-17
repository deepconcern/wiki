-- Page content is a TipTap/ProseMirror JSON document, not free text. JSONB
-- (not TEXT, not the JSON type) so Postgres validates it's well-formed JSON
-- on write and stores it in the more efficient binary form for reads.
--
-- USING to_jsonb(content) rather than content::jsonb so this can't fail on
-- existing rows regardless of what they currently hold — there's no shipped
-- page-editing feature yet, so no real content exists to preserve.
ALTER TABLE pages
    ALTER COLUMN content TYPE JSONB USING to_jsonb(content);
