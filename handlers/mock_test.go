package handlers_test

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"app/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const DomainURL = "http://localhost:8080"

type FakeDatabase struct {
	storage map[int64]database.Link
	lastID  int64
}

func NewFakeDatabase() *FakeDatabase {
	return &FakeDatabase{
		storage: map[int64]database.Link{},
		lastID:  int64(1),
	}
}

func (db *FakeDatabase) SetupStorage() {
	ctx := context.Background()
	// добавить цикл, для заполнения storage

	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://ya.ru",
		ShortName:   "ya",
		ShortUrl:    "http://localhost:8080/ya",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://youtube.com",
		ShortName:   "yotube",
		ShortUrl:    "http://localhost:8080/yt",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://yahoo.com",
		ShortName:   "yahoo",
		ShortUrl:    "http://localhost:8080/yahoo",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://duckduckgo.com/",
		ShortName:   "duck",
		ShortUrl:    "http://localhost:8080/duck",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://ru.hexlet.io/",
		ShortName:   "hxl",
		ShortUrl:    "http://localhost:8080/hxl",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://ya.ru",
		ShortName:   "ya1",
		ShortUrl:    "http://localhost:8080/ya",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://youtube.com",
		ShortName:   "yotube1",
		ShortUrl:    "http://localhost:8080/yt",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://yahoo.com",
		ShortName:   "yahoo1",
		ShortUrl:    "http://localhost:8080/yahoo",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://duckduckgo.com/",
		ShortName:   "duck1",
		ShortUrl:    "http://localhost:8080/duck",
	})
	db.CreateLink(ctx, database.CreateLinkParams{
		OriginalUrl: "https://ru.hexlet.io/",
		ShortName:   "hxl1",
		ShortUrl:    "http://localhost:8080/hxl",
	})
}

func (db *FakeDatabase) JSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err == nil {
		return string(b), nil
	}
	return "", err
}

func (db *FakeDatabase) GetLink(_ context.Context, id int64) (database.Link, error) {
	link, ok := db.storage[id]
	if ok {
		return link, nil
	}
	return database.Link{}, pgx.ErrNoRows
}

func (db *FakeDatabase) GetLinks(_ context.Context) ([]database.Link, error) {
	links := []database.Link{}
	for _, v := range db.storage {
		links = append(links, v)
	}

	slices.SortFunc(links, func(a, b database.Link) int {
		if a.ID < b.ID {
			return -1
		}

		if a.ID > b.ID {
			return 1
		}

		return 0
	})

	return links, nil
}

func (db *FakeDatabase) GetLinksPage(ctx context.Context, arg database.GetLinksPageParams) ([]database.Link, error) {
	offset := int(arg.Offset)
	limit := int(arg.Limit)

	if offset >= len(db.storage) {
		return []database.Link{}, nil
	}

	end := min(limit+offset, len(db.storage))

	links, _ := db.GetLinks(ctx)
	return links[offset:end], nil
}

func (db *FakeDatabase) GetLinksByName(_ context.Context, shortName string) (database.Link, error) {
	for _, v := range db.storage {
		if v.ShortName == shortName {
			return v, nil
		}
	}

	return database.Link{}, pgx.ErrNoRows
}

func (db *FakeDatabase) CreateLink(ctx context.Context, arg database.CreateLinkParams) (database.Link, error) {
	if _, err := db.GetLinksByName(ctx, arg.ShortName); err == nil {
		uniqErr := &pgconn.PgError{
			Code: "23505",
		}
		return database.Link{}, uniqErr
	}

	link := database.Link{
		ID: db.lastID,
		CreatedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
		OriginalUrl: arg.OriginalUrl,
		ShortName:   arg.ShortName,
		ShortUrl:    arg.ShortUrl,
	}

	db.storage[db.lastID] = link
	db.lastID++
	return link, nil
}

func (db *FakeDatabase) UpdateLink(ctx context.Context, arg database.UpdateLinkParams) (database.Link, error) {
	link, ok := db.storage[arg.ID]
	if !ok {
		return database.Link{}, pgx.ErrNoRows
	}

	if arg.ShortName != link.ShortName {
		_, err := db.GetLinksByName(ctx, arg.ShortName)
		if err == nil {
			uniqErr := &pgconn.PgError{
				Code: "23505",
			}
			return database.Link{}, uniqErr
		}
	}

	link.OriginalUrl = arg.OriginalUrl
	link.ShortName = arg.ShortName
	link.ShortUrl = arg.ShortUrl

	db.storage[arg.ID] = link

	return link, nil
}

func (db *FakeDatabase) DeleteLink(_ context.Context, id int64) (int64, error) {
	if _, ok := db.storage[id]; !ok {
		return 0, nil
	}

	delete(db.storage, id)

	return int64(1), nil
}
