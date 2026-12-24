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
			return fmt.Sprintf("\nЗапись в таблице %s по ключу уже существует. \nКод сработавшего ограничения - %s", pgErr.TableName, pgErr.ConstraintName)
		case "23503":
			return fmt.Sprintf("\nНарушение внешнего ключа в таблице %s. \nКод сработавшего ограничения - %s", pgErr.TableName, pgErr.ConstraintName)
		case "23514":
			return fmt.Sprintf("\nНарушение CHECK-ограничения в таблице %s. \nКод сработавшего ограничения - %s", pgErr.TableName, pgErr.ConstraintName)
		default:
			return fmt.Sprintf("Ошибка базы данных, вывод поля Message:\n %s", pgErr.Message)
		}
	}

	return err.Error()
}
