package textutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEventSlug(t *testing.T) {
	almaty, _ := time.LoadLocation("Asia/Almaty")
	// 20:00 UTC 13 сентября - это уже 14 сентября в Алматы.
	starts := time.Date(2026, 9, 13, 20, 0, 0, 0, time.UTC)

	assert.Equal(t, "kok-zhaylyau-2026-09-14", EventSlug("Кок-Жайляу", starts, almaty))
	assert.Equal(t, "hike-2026-09-14", EventSlug("!!!", starts, almaty))
}

func TestSlugifyTrimsLength(t *testing.T) {
	assert.Equal(t, "abc", Slugify("abc-def", 4))
	assert.Equal(t, "tau-trek", Slugify("  Tau Trek  ", 40))
}
