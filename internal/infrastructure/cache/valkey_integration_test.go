package cache

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/testcontainers/testcontainers-go/modules/valkey"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func startValkey(t *testing.T) string {
	t.Helper()

	ctx := t.Context()

	container, err := valkey.Run(ctx, "valkey/valkey:9.1-alpine")
	if err != nil {
		t.Skipf("valkey container unavailable (docker missing?): %v", err)
	}

	t.Cleanup(func() {
		if terminateErr := container.Terminate(context.Background()); terminateErr != nil {
			t.Logf("warn: terminate valkey container: %v", terminateErr)
		}
	})

	addr, err := container.Endpoint(ctx, "")
	if err != nil {
		t.Fatalf("get valkey endpoint: %v", err)
	}

	return addr
}
func newCache(t *testing.T, addr string, ttl time.Duration) *ValkeyLinksCache {
	t.Helper()

	c, err := NewValkeyLinksCache(
		fmt.Sprintf("test:%s:%d", t.Name(), time.Now().UnixNano()),
		ttl,
		addr,
	)
	if err != nil {
		t.Fatalf("new valkey cache: %v", err)
	}

	t.Cleanup(c.Close)

	return c
}

func newCSC(t *testing.T, addr string, ttl time.Duration) *ValkeyLinksCSC {
	t.Helper()

	c, err := NewValkeyLinksCSC(
		fmt.Sprintf("test:csc:%s:%d", t.Name(), time.Now().UnixNano()),
		ttl,
		addr,
	)
	if err != nil {
		t.Fatalf("new valkey csc: %v", err)
	}

	t.Cleanup(c.Close)

	return c
}

func mustParseURL(t *testing.T, raw string) url.URL {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url %q: %v", raw, err)
	}

	return *u
}

func githubLink(t *testing.T) domain.Link {
	t.Helper()
	return domain.Link{ID: 1, URL: mustParseURL(t, "https://github.com/test/repo")}
}

func soLink(t *testing.T) domain.Link {
	t.Helper()
	return domain.Link{ID: 2, URL: mustParseURL(t, "https://stackoverflow.com/questions/42")}
}

func TestValkeyLinksCache(t *testing.T) {
	addr := startValkey(t)

	Convey("ValkeyLinksCache", t, func() {
		c := newCache(t, addr, 5*time.Second)
		ctx := t.Context()

		Convey("GetLinks на несуществующий ключ возвращает ErrCacheMiss", func() {
			links, err := c.GetLinks(ctx, 999)

			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
			So(links, ShouldBeNil)
		})

		Convey("SetLinks + GetLinks возвращают сохранённые данные", func() {
			want := []domain.Link{githubLink(t)}

			So(c.SetLinks(ctx, 1, want), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)
			So(got[0].URL.String(), ShouldEqual, "https://github.com/test/repo")
		})

		Convey("SetLinks перезаписывает предыдущее значение", func() {
			first := []domain.Link{githubLink(t)}
			second := []domain.Link{githubLink(t), soLink(t)}

			So(c.SetLinks(ctx, 1, first), ShouldBeNil)
			So(c.SetLinks(ctx, 1, second), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 2)
		})

		Convey("SetLinks с пустым слайсом сохраняет пустой список", func() {
			So(c.SetLinks(ctx, 1, []domain.Link{}), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldBeEmpty)
		})

		Convey("InvalidateLinks удаляет запись - последующий Get возвращает ErrCacheMiss", func() {
			So(c.SetLinks(ctx, 2, []domain.Link{githubLink(t)}), ShouldBeNil)
			So(c.InvalidateLinks(ctx, 2), ShouldBeNil)

			_, err := c.GetLinks(ctx, 2)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
		})

		Convey("InvalidateLinks на несуществующий ключ не возвращает ошибку", func() {
			So(c.InvalidateLinks(ctx, 404), ShouldBeNil)
		})

		Convey("разные chatID хранятся независимо", func() {
			linksA := []domain.Link{githubLink(t)}
			linksB := []domain.Link{soLink(t)}

			So(c.SetLinks(ctx, 10, linksA), ShouldBeNil)
			So(c.SetLinks(ctx, 20, linksB), ShouldBeNil)

			So(c.InvalidateLinks(ctx, 10), ShouldBeNil)

			_, err := c.GetLinks(ctx, 10)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)

			got, err := c.GetLinks(ctx, 20)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)
			So(got[0].URL.String(), ShouldEqual, "https://stackoverflow.com/questions/42")
		})

		Convey("TTL: запись исчезает по истечении времени жизни", func() {
			shortCache := newCache(t, addr, 1*time.Second)

			So(shortCache.SetLinks(ctx, 1, []domain.Link{githubLink(t)}), ShouldBeNil)

			got, err := shortCache.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)

			time.Sleep(2 * time.Second)

			_, err = shortCache.GetLinks(ctx, 1)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
		})

		Convey("множество ссылок сериализуются и десериализуются корректно", func() {
			want := make([]domain.Link, 20)
			for i := range 20 {
				want[i] = domain.Link{
					ID:  int64(i + 1),
					URL: mustParseURL(t, fmt.Sprintf("https://github.com/user/repo-%d", i)),
				}
			}

			So(c.SetLinks(ctx, 1, want), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 20)

			for i := range 20 {
				So(got[i].ID, ShouldEqual, want[i].ID)
				So(got[i].URL.String(), ShouldEqual, want[i].URL.String())
			}
		})
	})
}

func TestValkeyLinksCSC(t *testing.T) {
	addr := startValkey(t)

	Convey("ValkeyLinksCSC", t, func() {
		c := newCSC(t, addr, 5*time.Second)
		ctx := t.Context()

		Convey("GetLinks на несуществующий ключ возвращает ErrCacheMiss", func() {
			links, err := c.GetLinks(ctx, 999)

			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
			So(links, ShouldBeNil)
		})

		Convey("SetLinks + GetLinks возвращают сохранённые данные", func() {
			want := []domain.Link{githubLink(t)}

			So(c.SetLinks(ctx, 1, want), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)
			So(got[0].URL.String(), ShouldEqual, "https://github.com/test/repo")
		})

		Convey("SetLinks перезаписывает предыдущее значение", func() {
			first := []domain.Link{githubLink(t)}
			second := []domain.Link{githubLink(t), soLink(t)}

			So(c.SetLinks(ctx, 1, first), ShouldBeNil)
			So(c.SetLinks(ctx, 1, second), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 2)
		})

		Convey("SetLinks с пустым слайсом сохраняет пустой список", func() {
			So(c.SetLinks(ctx, 1, []domain.Link{}), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldBeEmpty)
		})

		Convey("InvalidateLinks удаляет запись - последующий Get возвращает ErrCacheMiss", func() {
			So(c.SetLinks(ctx, 2, []domain.Link{githubLink(t)}), ShouldBeNil)
			So(c.InvalidateLinks(ctx, 2), ShouldBeNil)

			_, err := c.GetLinks(ctx, 2)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
		})

		Convey("InvalidateLinks на несуществующий ключ не возвращает ошибку", func() {
			So(c.InvalidateLinks(ctx, 404), ShouldBeNil)
		})

		Convey("разные chatID хранятся независимо", func() {
			linksA := []domain.Link{githubLink(t)}
			linksB := []domain.Link{soLink(t)}

			So(c.SetLinks(ctx, 10, linksA), ShouldBeNil)
			So(c.SetLinks(ctx, 20, linksB), ShouldBeNil)

			So(c.InvalidateLinks(ctx, 10), ShouldBeNil)

			_, err := c.GetLinks(ctx, 10)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)

			got, err := c.GetLinks(ctx, 20)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)
			So(got[0].URL.String(), ShouldEqual, "https://stackoverflow.com/questions/42")
		})

		Convey("TTL: запись исчезает по истечении времени жизни", func() {
			shortCSC := newCSC(t, addr, 1*time.Second)

			So(shortCSC.SetLinks(ctx, 1, []domain.Link{githubLink(t)}), ShouldBeNil)

			got, err := shortCSC.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)

			time.Sleep(2 * time.Second)

			_, err = shortCSC.GetLinks(ctx, 1)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
		})

		Convey("множество ссылок сериализуются и десериализуются корректно", func() {
			want := make([]domain.Link, 20)
			for i := range 20 {
				want[i] = domain.Link{
					ID:  int64(i + 1),
					URL: mustParseURL(t, fmt.Sprintf("https://github.com/user/repo-%d", i)),
				}
			}

			So(c.SetLinks(ctx, 1, want), ShouldBeNil)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 20)

			for i := range 20 {
				So(got[i].ID, ShouldEqual, want[i].ID)
				So(got[i].URL.String(), ShouldEqual, want[i].URL.String())
			}
		})

		Convey("первый GetLinks не является cache hit - ответ пришёл с сервера", func() {
			So(c.SetLinks(ctx, 1, []domain.Link{githubLink(t)}), ShouldBeNil)

			_, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(c.IsCacheHit(), ShouldBeFalse)
		})

		Convey("повторный GetLinks является cache hit - ответ из локальной памяти", func() {
			So(c.SetLinks(ctx, 1, []domain.Link{githubLink(t)}), ShouldBeNil)

			_, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(c.IsCacheHit(), ShouldBeFalse)

			got, err := c.GetLinks(ctx, 1)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 1)
			So(c.IsCacheHit(), ShouldBeTrue)
		})

		Convey("после InvalidateLinks следующий GetLinks снова идёт на сервер", func() {
			So(c.SetLinks(ctx, 3, []domain.Link{githubLink(t)}), ShouldBeNil)

			_, err := c.GetLinks(ctx, 3)
			So(err, ShouldBeNil)

			_, err = c.GetLinks(ctx, 3)
			So(err, ShouldBeNil)
			So(c.IsCacheHit(), ShouldBeTrue)

			So(c.InvalidateLinks(ctx, 3), ShouldBeNil)

			_, err = c.GetLinks(ctx, 3)
			So(errors.Is(err, ErrCacheMiss), ShouldBeTrue)
		})

		Convey("после SetLinks с новыми данными следующий GetLinks не является hit", func() {
			So(c.SetLinks(ctx, 4, []domain.Link{githubLink(t)}), ShouldBeNil)

			_, err := c.GetLinks(ctx, 4)
			So(err, ShouldBeNil)

			_, err = c.GetLinks(ctx, 4)
			So(err, ShouldBeNil)
			So(c.IsCacheHit(), ShouldBeTrue)

			So(c.SetLinks(ctx, 4, []domain.Link{githubLink(t), soLink(t)}), ShouldBeNil)

			got, err := c.GetLinks(ctx, 4)
			So(err, ShouldBeNil)
			So(got, ShouldHaveLength, 2)
			So(c.IsCacheHit(), ShouldBeFalse)
		})
	})
}
