package storage_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	neturl "net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	mclient "github.com/moby/moby/client"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/whicu-modules/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
	"go.uber.org/fx"
)

func TestDockerAvailable(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker unavailable: %v", r)
		}
	}()

	ctx := t.Context()

	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		t.Skipf("docker provider: %v", err)
	}
	defer provider.Close()

	client := provider.Client()
	info, err := client.Info(ctx, mclient.InfoOptions{})
	if err != nil {
		t.Fatalf("docker info: %v", err)
	}
	host, err := provider.DaemonHost(ctx)
	if err != nil {
		t.Fatalf("daemon host: %v", err)
	}

	t.Logf("Docker host: %s", host)
	t.Logf("Docker version: %s", info.Info.ServerVersion)
	t.Logf("OS: %s / %s", info.Info.OSType, info.Info.Architecture)
}
func TestSQLStorageContract(t *testing.T) {
	runStorageContract(t, storage.AccessTypeSQL)
}

func TestORMStorageContract(t *testing.T) {
	runStorageContract(t, storage.AccessTypeORM)
}

func runStorageContract(t *testing.T, accessType string) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker unavailable: %v", r)
		}
	}()
	ctx := t.Context()
	env, ok := setupPostgres(t)
	if !ok {
		return
	}
	defer env.cleanup()

	Convey(fmt.Sprintf("Storage contract [%s]", accessType), t, func() {

		// =======================
		// MIGRATIONS
		// =======================

		Convey("migrations should create required indexes", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()
			So(backend, ShouldNotBeNil)

			for _, idx := range []string{
				"chats_active_idx",
				"chat_links_chat_id_idx",
				"chat_links_link_id_idx",
				"links_last_checked_at_idx",
			} {
				So(hasIndex(env.db, idx), ShouldBeTrue)
			}
		})

		// =======================
		// CHAT CRUD
		// =======================

		Convey("chat CRUD should work", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 100), ShouldBeNil)
			exists, err := backend.ChatExists(ctx, 100)
			So(err, ShouldBeNil)
			So(exists, ShouldBeTrue)

			So(backend.AddChat(ctx, 100), ShouldEqual, srgerror.ErrChatAlreadyExists)

			So(backend.RemoveChat(ctx, 100), ShouldBeNil)
			exists, err = backend.ChatExists(ctx, 100)
			So(err, ShouldBeNil)
			So(exists, ShouldBeFalse)

			So(backend.RemoveChat(ctx, 100), ShouldEqual, srgerror.ErrChatNotFound)
		})

		Convey("adding link to non-existent chat should return ErrChatNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			u := mustURL(t, "https://github.com/org/repo")
			result, err := backend.AddLink(ctx, 999, domain.Link{URL: u})
			So(errors.Is(err, srgerror.ErrChatNotFound), ShouldBeTrue)
			So(result, ShouldBeNil)
		})

		Convey("getting links for non-existent chat should return ErrChatNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			links, err := backend.GetLinks(ctx, 999)
			So(err, ShouldEqual, srgerror.ErrChatNotFound)
			So(links, ShouldBeNil)
		})

		Convey("getting links from empty chat should return empty slice", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 100), ShouldBeNil)
			links, err := backend.GetLinks(ctx, 100)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 0)
		})

		Convey("getting multiple links should return all of them", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 100), ShouldBeNil)
			u1 := mustURL(t, "https://github.com/user/repo1")
			u2 := mustURL(t, "https://github.com/user/repo2")
			_, err := backend.AddLink(ctx, 100, domain.Link{URL: u1})
			So(err, ShouldBeNil)
			_, err = backend.AddLink(ctx, 100, domain.Link{URL: u2})
			So(err, ShouldBeNil)

			links, err := backend.GetLinks(ctx, 100)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 2)
		})

		Convey("GetLinksToCheck should call fn for each page separately", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 500), ShouldBeNil)

			for _, raw := range []string{
				"https://github.com/org/p1",
				"https://github.com/org/p2",
				"https://github.com/org/p3",
				"https://github.com/org/p4",
			} {
				_, err := backend.AddLink(ctx, 500, domain.Link{URL: mustURL(t, raw)})
				So(err, ShouldBeNil)
			}

			callCount := 0
			err := backend.GetLinksToCheck(ctx, 2, func(batch map[int64][]domain.Link) error {
				callCount++
				So(batch, ShouldHaveLength, 1)
				So(batch, ShouldContainKey, int64(500))
				So(batch[500], ShouldHaveLength, 2)
				switch callCount {
				case 1:
					urls := []string{batch[500][0].URL.String(), batch[500][1].URL.String()}
					So(urls, ShouldEqual, []string{"https://github.com/org/p1", "https://github.com/org/p2"})
				case 2:
					urls := []string{batch[500][0].URL.String(), batch[500][1].URL.String()}
					So(urls, ShouldEqual, []string{"https://github.com/org/p3", "https://github.com/org/p4"})
				}
				return nil
			})
			So(err, ShouldBeNil)
			So(callCount, ShouldEqual, 2)
		})

		// =======================
		// SOFT DELETE
		// =======================

		Convey("soft delete should keep row and mark deleted_at", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 102), ShouldBeNil)
			So(backend.RemoveChat(ctx, 102), ShouldBeNil)

			var deletedAt sql.NullTime
			err := env.db.QueryRowContext(ctx,
				"SELECT deleted_at FROM chats WHERE id = $1", int64(102),
			).Scan(&deletedAt)
			So(err, ShouldBeNil)
			So(deletedAt.Valid, ShouldBeTrue)
		})

		Convey("soft deleted chat should not appear in GetLinksToCheck", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 103), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/deleted-chat-repo")
			_, err := backend.AddLink(ctx, 103, domain.Link{URL: u})
			So(err, ShouldBeNil)

			So(backend.RemoveChat(ctx, 103), ShouldBeNil)

			allLinks, err := collectLinksToCheck(ctx, backend, 100)
			So(err, ShouldBeNil)
			So(allLinks[103], ShouldBeEmpty)
		})

		Convey("re-adding soft deleted chat should reactivate chat and allow link operations", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			// Для проверки, что все остальные удалённые чаты останутся удалёнными
			So(backend.AddChat(ctx, 102), ShouldBeNil)
			So(backend.RemoveChat(ctx, 102), ShouldBeNil)

			exists, err := backend.ChatExists(ctx, 102)
			So(err, ShouldBeNil)
			So(exists, ShouldBeFalse)

			So(backend.AddChat(ctx, 104), ShouldBeNil)
			So(backend.RemoveChat(ctx, 104), ShouldBeNil)
			So(backend.AddChat(ctx, 104), ShouldBeNil)

			exists, err = backend.ChatExists(ctx, 104)
			So(err, ShouldBeNil)
			So(exists, ShouldBeTrue)

			exists, err = backend.ChatExists(ctx, 102)
			So(err, ShouldBeNil)
			So(exists, ShouldBeFalse)

			u := mustURL(t, "https://github.com/org/recreated-chat")
			added, err := backend.AddLink(ctx, 104, domain.Link{URL: u})
			So(err, ShouldBeNil)
			So(added, ShouldNotBeNil)

			added, err = backend.AddLink(ctx, 104, domain.Link{URL: u})
			So(err, ShouldNotBeNil)
			So(added, ShouldBeNil)

			links, err := backend.GetLinks(ctx, 104)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 1)
			So(links[0].URL.String(), ShouldEqual, u.String())

			links, err = backend.GetLinks(ctx, 102)
			So(err, ShouldNotBeNil)
			So(links, ShouldBeEmpty)
		})

		// =======================
		// LINK CRUD
		// =======================

		Convey("link CRUD should work", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 101), ShouldBeNil)

			u := mustURL(t, "https://github.com/org/repo")

			added, err := backend.AddLink(ctx, 101, domain.Link{
				URL:           u,
				Tags:          []string{"dev", "go"},
				Filters:       []string{"lang:go"},
				LastCheckedAt: time.Now().Add(-time.Hour),
			})
			So(err, ShouldBeNil)
			So(added, ShouldNotBeNil)
			So(added.ID, ShouldBeGreaterThan, int64(0))
			So(added.Tags, ShouldResemble, []string{"dev", "go"})

			dup, err := backend.AddLink(ctx, 101, domain.Link{URL: u})
			So(errors.Is(err, srgerror.ErrLinkAlreadyExists), ShouldBeTrue)
			So(dup, ShouldBeNil)

			links, err := backend.GetLinks(ctx, 101)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 1)
			So(links[0].Tags, ShouldResemble, []string{"dev", "go"})
			So(links[0].Filters, ShouldResemble, []string{"lang:go"})

			removed, err := backend.RemoveLink(ctx, 101, u)
			So(err, ShouldBeNil)
			So(removed, ShouldNotBeNil)

			links, err = backend.GetLinks(ctx, 101)
			So(err, ShouldBeNil)
			So(links, ShouldBeEmpty)
		})

		Convey("AddLinkTag and RemoveLinkTag should update link tags", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 108), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/taggable")
			_, err := backend.AddLink(ctx, 108, domain.Link{URL: u})
			So(err, ShouldBeNil)

			So(backend.AddLinkTag(ctx, 108, u, "backend"), ShouldBeNil)
			So(backend.AddLinkTag(ctx, 108, u, "golang"), ShouldBeNil)

			links, err := backend.GetLinks(ctx, 108)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 1)
			So(links[0].Tags, ShouldHaveLength, 2)
			So(links[0].Tags, ShouldContain, "backend")
			So(links[0].Tags, ShouldContain, "golang")

			So(backend.RemoveLinkTag(ctx, 108, u, "backend"), ShouldBeNil)

			links, err = backend.GetLinks(ctx, 108)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 1)
			So(links[0].Tags, ShouldHaveLength, 1)
			So(links[0].Tags, ShouldNotContain, "backend")
			So(links[0].Tags, ShouldContain, "golang")
		})

		Convey("AddLinkTag should return ErrTagAlreadyExists for duplicate tag", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 109), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/dup-tag")
			_, err := backend.AddLink(ctx, 109, domain.Link{URL: u, Tags: []string{"go"}})
			So(err, ShouldBeNil)

			err = backend.AddLinkTag(ctx, 109, u, "go")
			So(errors.Is(err, srgerror.ErrTagAlreadyExists), ShouldBeTrue)
		})

		Convey("RemoveLinkTag should return ErrTagNotFound for missing tag", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 110), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/missing-tag")
			_, err := backend.AddLink(ctx, 110, domain.Link{URL: u, Tags: []string{"ops"}})
			So(err, ShouldBeNil)

			err = backend.RemoveLinkTag(ctx, 110, u, "dev")
			So(errors.Is(err, srgerror.ErrTagNotFound), ShouldBeTrue)
		})

		Convey("tag operations on untracked link should return ErrLinkNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 111), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/not-tracked")

			err := backend.AddLinkTag(ctx, 111, u, "tag")
			So(errors.Is(err, srgerror.ErrLinkNotFound), ShouldBeTrue)

			err = backend.RemoveLinkTag(ctx, 111, u, "tag")
			So(errors.Is(err, srgerror.ErrLinkNotFound), ShouldBeTrue)
		})

		Convey("removing non-existent link should return ErrLinkNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 105), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/missing")
			_, err := backend.RemoveLink(ctx, 105, u)
			So(errors.Is(err, srgerror.ErrLinkNotFound), ShouldBeTrue)
		})

		Convey("removing link from non-existent chat should return ErrLinkNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			u := mustURL(t, "https://github.com/org/repo")
			_, err := backend.RemoveLink(ctx, 999, u)
			So(errors.Is(err, srgerror.ErrLinkNotFound), ShouldBeTrue)
		})

		Convey("same link can be tracked by multiple chats independently", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 106), ShouldBeNil)
			So(backend.AddChat(ctx, 107), ShouldBeNil)

			u := mustURL(t, "https://github.com/shared/repo")

			_, err := backend.AddLink(ctx, 106, domain.Link{
				URL:  u,
				Tags: []string{"chat106"},
			})
			So(err, ShouldBeNil)

			_, err = backend.AddLink(ctx, 107, domain.Link{
				URL:  u,
				Tags: []string{"chat107"},
			})
			So(err, ShouldBeNil)

			links106, err := backend.GetLinks(ctx, 106)
			So(err, ShouldBeNil)
			So(links106[0].Tags, ShouldResemble, []string{"chat106"})

			links107, err := backend.GetLinks(ctx, 107)
			So(err, ShouldBeNil)
			So(links107[0].Tags, ShouldResemble, []string{"chat107"})

			_, err = backend.RemoveLink(ctx, 106, u)
			So(err, ShouldBeNil)

			links107after, err := backend.GetLinks(ctx, 107)
			So(err, ShouldBeNil)
			So(links107after, ShouldHaveLength, 1)
		})

		// =======================
		// GET ALL CHAT LINKS
		// =======================

		Convey("GetLinksToCheck should return links of all chats", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 100), ShouldBeNil)
			So(backend.AddChat(ctx, 200), ShouldBeNil)

			u1 := mustURL(t, "https://github.com/user/repo1")
			u2 := mustURL(t, "https://github.com/user/repo2")
			_, err := backend.AddLink(ctx, 100, domain.Link{URL: u1})
			So(err, ShouldBeNil)
			_, err = backend.AddLink(ctx, 200, domain.Link{URL: u2})
			So(err, ShouldBeNil)

			allLinks, err := collectLinksToCheck(ctx, backend, 100)
			So(err, ShouldBeNil)
			So(allLinks, ShouldHaveLength, 2)
			So(allLinks[100], ShouldHaveLength, 1)
			So(allLinks[200], ShouldHaveLength, 1)
		})

		// =======================
		// TRANSACTIONS
		// =======================

		Convey("AddLink rollback: no partial data on failure", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 200), ShouldBeNil)

			u := mustURL(t, "https://github.com/org/tx-test")
			_, err := backend.AddLink(ctx, 200, domain.Link{URL: u, Tags: []string{"a"}})
			So(err, ShouldBeNil)

			_, err = backend.AddLink(ctx, 200, domain.Link{URL: u, Tags: []string{"b"}})
			So(errors.Is(err, srgerror.ErrLinkAlreadyExists), ShouldBeTrue)

			links, err := backend.GetLinks(ctx, 200)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 1)
			So(links[0].Tags, ShouldResemble, []string{"a"})

			var tagCount int
			err = env.db.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM link_tags WHERE tag = $1`, "b",
			).Scan(&tagCount)
			So(err, ShouldBeNil)
			So(tagCount, ShouldEqual, 0)
		})

		Convey("RemoveLink rollback: all related data removed atomically", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 201), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/remove-tx")

			_, err := backend.AddLink(ctx, 201, domain.Link{
				URL:     u,
				Tags:    []string{"t1", "t2"},
				Filters: []string{"f1"},
			})
			So(err, ShouldBeNil)

			_, err = backend.RemoveLink(ctx, 201, u)
			So(err, ShouldBeNil)

			var clCount int
			err = env.db.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM chat_links WHERE chat_id = $1`, int64(201),
			).Scan(&clCount)
			So(err, ShouldBeNil)
			So(clCount, ShouldEqual, 0)

			var ltCount int
			err = env.db.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM link_tags WHERE chat_id = $1`, int64(201),
			).Scan(&ltCount)
			So(err, ShouldBeNil)
			So(ltCount, ShouldEqual, 0)

			var lfCount int
			err = env.db.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM link_filters WHERE chat_id = $1`, int64(201),
			).Scan(&lfCount)
			So(err, ShouldBeNil)
			So(lfCount, ShouldEqual, 0)
		})

		// =======================
		// UPDATE
		// =======================

		Convey("UpdateLinkLastChecked should update timestamp", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 300), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/update-test")

			_, err := backend.AddLink(ctx, 300, domain.Link{
				URL:           u,
				LastCheckedAt: time.Now().Add(-time.Hour),
			})
			So(err, ShouldBeNil)

			So(backend.UpdateLinkLastChecked(ctx, u), ShouldBeNil)

			links, err := backend.GetLinks(ctx, 300)
			So(err, ShouldBeNil)
			So(links, ShouldHaveLength, 1)
			So(links[0].LastCheckedAt.After(time.Now().Add(-5*time.Second)), ShouldBeTrue)
		})

		Convey("UpdateLinkLastChecked on removed link should return ErrLinkNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 301), ShouldBeNil)
			u := mustURL(t, "https://github.com/org/update-missing")

			_, err := backend.AddLink(ctx, 301, domain.Link{URL: u})
			So(err, ShouldBeNil)

			_, err = backend.RemoveLink(ctx, 301, u)
			So(err, ShouldBeNil)

			err = backend.UpdateLinkLastChecked(ctx, u)
			So(err, ShouldEqual, srgerror.ErrLinkNotFound)
		})

		Convey("UpdateLinkLastChecked on non-existent chat should return ErrLinkNotFound", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			u := mustURL(t, "https://github.com/org/repo")
			err := backend.UpdateLinkLastChecked(ctx, u)
			So(err, ShouldEqual, srgerror.ErrLinkNotFound)
		})

		// =======================
		// PAGINATION
		// =======================

		Convey("GetLinksToCheck should paginate and return all links", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 401), ShouldBeNil)
			So(backend.AddChat(ctx, 402), ShouldBeNil)

			for _, raw := range []string{
				"https://github.com/org/r1",
				"https://github.com/org/r2",
				"https://github.com/org/r3",
			} {
				_, err := backend.AddLink(ctx, 401, domain.Link{URL: mustURL(t, raw)})
				So(err, ShouldBeNil)
			}

			_, err := backend.AddLink(ctx, 402, domain.Link{
				URL: mustURL(t, "https://stackoverflow.com/questions/1"),
			})

			So(err, ShouldBeNil)

			allLinks, err := collectLinksToCheck(ctx, backend, 2)
			So(err, ShouldBeNil)
			So(allLinks, ShouldHaveLength, 2)
			So(allLinks[401], ShouldHaveLength, 3)
			So(allLinks[402], ShouldHaveLength, 1)
		})

		Convey("GetLinksToCheck should not return links of soft-deleted chats", func() {
			backend, dispose := newBackendWithCleanState(t, env.cfg, accessType, env.db)
			defer dispose()

			So(backend.AddChat(ctx, 403), ShouldBeNil)
			So(backend.AddChat(ctx, 404), ShouldBeNil)

			_, err := backend.AddLink(ctx, 403, domain.Link{
				URL: mustURL(t, "https://github.com/org/active"),
			})
			So(err, ShouldBeNil)

			_, err = backend.AddLink(ctx, 404, domain.Link{
				URL: mustURL(t, "https://github.com/org/deleted"),
			})
			So(err, ShouldBeNil)

			So(backend.RemoveChat(ctx, 404), ShouldBeNil)

			allLinks, err := collectLinksToCheck(ctx, backend, 100)
			So(err, ShouldBeNil)
			So(allLinks[403], ShouldHaveLength, 1)
			So(allLinks[404], ShouldBeEmpty)
		})
	})
}

// =======================
// HELPERS
// =======================

type postgresEnv struct {
	cfg     config.StorageConfig
	db      *sql.DB
	cleanup func()
}

type testLifecycle struct {
	hooks []fx.Hook
}

func (l *testLifecycle) Append(h fx.Hook) {
	l.hooks = append(l.hooks, h)
}

func (l *testLifecycle) start(ctx context.Context) error {
	for _, h := range l.hooks {
		if h.OnStart != nil {
			if err := h.OnStart(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *testLifecycle) stop(ctx context.Context) {
	for i := len(l.hooks) - 1; i >= 0; i-- {
		if l.hooks[i].OnStop != nil {
			_ = l.hooks[i].OnStop(ctx)
		}
	}
}

func setupPostgres(t *testing.T) (postgresEnv, bool) {
	t.Helper()
	ctx := t.Context()

	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip storage integration tests: docker unavailable: %v", r)
		}
	}()

	pgContainer, err := postgres.Run(ctx, "postgres:18-alpine",
		postgres.WithDatabase("link_tracker_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForExec([]string{"pg_isready", "-U", "postgres", "-d", "link_tracker_test"}).
				WithStartupTimeout(30*time.Second).
				WithPollInterval(200*time.Millisecond),
		),
	)
	if err != nil {
		t.Skipf("skip storage integration tests: cannot start postgres: %v", err)
		return postgresEnv{}, false
	}

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		t.Fatalf("connection string: %v", err)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		t.Fatalf("open db: %v", err)
	}

	if err = waitForDBReady(ctx, db, 20*time.Second); err != nil {
		_ = db.Close()
		_ = pgContainer.Terminate(ctx)
		t.Fatalf("wait db ready: %v", err)
	}

	cfg := parseStorageConfig(t, dsn)
	cfg.MigrationsDir = resolveMigrationsDir(t)
	cfg.Insecure = true
	return postgresEnv{
		cfg: cfg,
		db:  db,
		cleanup: func() {
			_ = db.Close()
			_ = pgContainer.Terminate(ctx)
		},
	}, true
}

func collectLinksToCheck(ctx context.Context, backend storage.Backend, pageSize int) (map[int64][]domain.Link, error) {
	allLinks := make(map[int64][]domain.Link)
	err := backend.GetLinksToCheck(ctx, pageSize, func(chatLinks map[int64][]domain.Link) error {
		for chatID, links := range chatLinks {
			allLinks[chatID] = append(allLinks[chatID], links...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return allLinks, nil
}

func newBackend(t *testing.T, cfg config.StorageConfig, accessType string) (storage.Backend, func()) {
	t.Helper()
	lc := &testLifecycle{}
	cfg.AccessType = accessType

	backend, err := storage.NewStorage(cfg, logger.NewNOPSlog(), lc)
	if err != nil {
		t.Fatalf("new storage %s: %v", accessType, err)
	}

	if err = lc.start(t.Context()); err != nil {
		t.Fatalf("start lifecycle %s: %v", accessType, err)
	}

	return backend, func() { lc.stop(t.Context()) }
}

// newBackendWithCleanState создаёт backend (применяя миграции) и сбрасывает таблицы.
func newBackendWithCleanState(t *testing.T, cfg config.StorageConfig, accessType string, db *sql.DB) (storage.Backend, func()) {
	t.Helper()
	backend, dispose := newBackend(t, cfg, accessType)
	resetTables(t, db)
	return backend, dispose
}

func resetTables(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec(
		`TRUNCATE TABLE link_filters, link_tags, chat_links, links, chats RESTART IDENTITY CASCADE`,
	)
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

func waitForDBReady(ctx context.Context, db *sql.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		if err := db.PingContext(ctx); err == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func hasIndex(db *sql.DB, name string) bool {
	var exists bool
	_ = db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM pg_indexes WHERE indexname = $1
		)`, name).Scan(&exists)
	return exists
}

func parseStorageConfig(t *testing.T, dsn string) config.StorageConfig {
	t.Helper()
	u, err := neturl.Parse(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}

	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}

	pass, _ := u.User.Password()

	return config.StorageConfig{
		Host:            host,
		Port:            port,
		User:            u.User.Username(),
		Pass:            pass,
		Name:            strings.TrimPrefix(u.Path, "/"),
		Insecure:        true,
		ReadTimeout:     10 * time.Second,
		WriteTimeout:    10 * time.Second,
		MaxOpenConns:    8,
		MaxIdleConns:    8,
		ConnMaxLifetime: time.Minute,
		ConnMaxIdleTime: time.Minute,
	}
}

func resolveMigrationsDir(t *testing.T) string {
	t.Helper()

	candidates := []string{
		"migrations",
		filepath.Join("..", "..", "..", "migrations"),
	}

	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if st, statErr := os.Stat(abs); statErr == nil && st.IsDir() {
			return abs
		}
	}

	t.Fatal("cannot resolve migrations directory")
	return ""
}

func mustURL(t *testing.T, raw string) neturl.URL {
	t.Helper()
	u, err := neturl.Parse(raw)
	if err != nil {
		t.Fatalf("parse url %s: %v", raw, err)
	}
	return *u
}
