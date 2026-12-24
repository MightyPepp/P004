package middleware

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

func HumanizeDBError(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return fmt.Sprintf("Запись в таблице %s по PRIMARY KEY уже существует", pgErr.TableName)
		default:
			return fmt.Sprintf("Ошибка базы данных, вывод поля Message:\n %s", pgErr.Message)
		}
	}

	return err.Error()
}
