-- 962_kitty_announcement_categories_pins.sql
-- 为公告表增加分类（system/pricing/model）、全局置顶（is_pinned）与板块置顶（is_category_pinned）字段。

ALTER TABLE announcements
    ADD COLUMN IF NOT EXISTS category VARCHAR(20) NOT NULL DEFAULT 'system',
    ADD COLUMN IF NOT EXISTS is_pinned BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_category_pinned BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_announcements_category
    ON announcements (category);

CREATE INDEX IF NOT EXISTS idx_announcements_pin_order
    ON announcements (is_pinned DESC, is_category_pinned DESC, id DESC);
