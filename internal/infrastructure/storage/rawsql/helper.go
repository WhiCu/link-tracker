package rawsql

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgconn"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func parseURL(raw string) (url.URL, error) {
	parsedURL, err := url.Parse(raw)
	if err != nil {
		return url.URL{}, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return *parsedURL, nil
}
