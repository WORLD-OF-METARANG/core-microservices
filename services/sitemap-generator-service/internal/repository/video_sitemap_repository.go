package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"metarang/sitemap-generator-service/internal/models"
)

// ListCanonicalVideos returns videos with id > afterID joined with their
// parent category and sub-category slugs for canonical 4-segment education URLs.
func (r *SitemapRepository) ListCanonicalVideos(ctx context.Context, afterID uint64, limit int) ([]models.VideoRow, error) {
	if limit <= 0 {
		limit = DefaultPageSize
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT v.id, v.slug, vc.slug AS category_slug, vsc.slug AS sub_category_slug, v.updated_at
		FROM videos v
		INNER JOIN video_sub_categories vsc ON vsc.id = v.video_sub_category_id
		INNER JOIN video_categories vc ON vc.id = vsc.video_category_id
		WHERE v.id > ?
		  AND v.slug IS NOT NULL AND v.slug != ''
		  AND vsc.slug IS NOT NULL AND vsc.slug != ''
		  AND vc.slug IS NOT NULL AND vc.slug != ''
		ORDER BY v.id ASC
		LIMIT ?
	`, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("list canonical videos: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []models.VideoRow
	for rows.Next() {
		var v models.VideoRow
		var updatedAt sql.NullTime
		if err := rows.Scan(&v.ID, &v.Slug, &v.CategorySlug, &v.SubCategorySlug, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan canonical video: %w", err)
		}
		v.Slug = sanitizeSlug(v.Slug)
		v.CategorySlug = sanitizeSlug(v.CategorySlug)
		v.SubCategorySlug = sanitizeSlug(v.SubCategorySlug)
		if updatedAt.Valid {
			v.UpdatedAt = updatedAt.Time
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func sanitizeSlug(raw string) string {
	cleaned := strings.NewReplacer("\r", "", "\n", "").Replace(raw)
	return strings.TrimSpace(cleaned)
}
