package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"metarang/sitemap-generator-service/internal/repository"
)

func TestListCanonicalVideosJoinsAndSanitizesSlugs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	r := repository.NewSitemapRepository(db)
	mock.ExpectQuery("INNER JOIN video_sub_categories vsc ON vsc.id = v.video_sub_category_id").
		WithArgs(uint64(0), 50).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "slug", "category_slug", "sub_category_slug", "updated_at"}).
				AddRow(uint64(11), "intro-video\r\n", "metaverse\n", "basics ", now),
		)

	videos, err := r.ListCanonicalVideos(context.Background(), 0, 50)
	if err != nil {
		t.Fatalf("ListCanonicalVideos error: %v", err)
	}
	if len(videos) != 1 {
		t.Fatalf("got %d videos, want 1", len(videos))
	}
	if videos[0].Slug != "intro-video" || videos[0].CategorySlug != "metaverse" || videos[0].SubCategorySlug != "basics" {
		t.Fatalf("unexpected sanitized video row: %+v", videos[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
